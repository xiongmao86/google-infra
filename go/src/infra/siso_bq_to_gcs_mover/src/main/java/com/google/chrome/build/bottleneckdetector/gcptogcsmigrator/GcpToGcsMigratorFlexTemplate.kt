package com.google.chrome.build.bottleneckdetector.gcptogcsmigrator

import com.google.api.services.bigquery.model.TableRow
import org.apache.beam.sdk.Pipeline
import org.apache.beam.sdk.coders.DefaultCoder
import org.apache.beam.sdk.coders.SerializableCoder
import org.apache.beam.sdk.coders.StringUtf8Coder
import org.apache.beam.sdk.io.FileIO
import org.apache.beam.sdk.io.FileIO.Write.defaultNaming
import org.apache.beam.sdk.io.TextIO
import org.apache.beam.sdk.io.gcp.bigquery.BigQueryIO
import org.apache.beam.sdk.options.Default
import org.apache.beam.sdk.options.Description
import org.apache.beam.sdk.options.PipelineOptions
import org.apache.beam.sdk.options.PipelineOptionsFactory
import org.apache.beam.sdk.transforms.*
import org.apache.beam.sdk.values.KV
import org.apache.beam.sdk.values.PCollection
import org.apache.beam.sdk.values.PCollectionList
import java.io.Serializable
import java.time.Instant
import java.time.ZoneOffset
import java.time.format.DateTimeFormatter
import java.time.temporal.ChronoUnit

interface GcpToGcsMigratorOptions : PipelineOptions {

  @get:Description("Comma separated list of projects to extract data from.")
  @get:Default.String(
    "rbe-chrome-trusted, rbe-chrome-untrusted, rbe-chromium-trusted, rbe-chromium-untrusted"
  )
  var projects: String

  @get:Description("Table postfix to extract data from in form <dataset_id>.<table_id>.")
  @get:Default.String("cloudlogging._Default")
  var tablePostfix: String

  @get:Description("Output GCS path to write data to.")
  @get:Default.String("gs://chrome-siso-logs/siso-step-logs")
  var outputGcsPath: String
}

private val TIME_FORMATTER = DateTimeFormatter.ofPattern("yyyy/MM/dd/HH").withZone(ZoneOffset.UTC)

@DefaultCoder(SerializableCoder::class)
private data class BigQueryRow(
  val timestamp: Long,
  val runSecs: String,
  val stepId: String,
  val previousStepId: String,
  val output: String,
) : Serializable

private fun BigQueryRow.string() = "$timestamp,$runSecs,$stepId,$previousStepId,$output"

@DefaultCoder(SerializableCoder::class)
private data class GCSFile(val filename: String, val rows: Iterable<BigQueryRow>) : Serializable

fun main(args: Array<String>) {
  PipelineOptionsFactory.register(GcpToGcsMigratorOptions::class.java)
  val options =
    PipelineOptionsFactory.fromArgs(*args)
      .withValidation()
      .`as`(GcpToGcsMigratorOptions::class.java)
  options.tempLocation = "${options.outputGcsPath}/tmp"
  runPipeline(options)
}

fun runPipeline(options: GcpToGcsMigratorOptions) {
  val pipeline = Pipeline.create(options)
  val rowsFromBigQueryFromAllProjects =
    PCollectionList.of(
      options.projects.split(",").map { project ->
        readFromBigQuery(pipeline, "${project.trim()}.${options.tablePostfix.trim()}")
      }
    )
      .apply("Join all the queries results", Flatten.pCollections())
      .apply("Group by build ID", GroupByKey.create())
  exportToGCS(rowsFromBigQueryFromAllProjects, options.outputGcsPath)
  // When running locally, call pipeline.run().waitUntilFinish(). Templates may not be blocking.
  pipeline.run()
}

private fun readFromBigQuery(
  pipeline: Pipeline,
  inputTable: String,
): PCollection<KV<String, BigQueryRow>> {
  val rowsFromBigQuery =
    pipeline.apply(
      "Read Build Info From $inputTable",
      BigQueryIO.readTableRows()
        // Only read data from yesterday. Data IO cannot read materialized views, so querying root
        // table. Also get timestamp as a number to not deal with interpretations.
        .fromQuery(
          """
        WITH ids_to_fetch AS (
          SELECT
            DISTINCT LAX_STRING(resource.labels.task_id) AS ids
          FROM `$inputTable`
          WHERE log_name LIKE '%/logs/siso.step'
          AND DATETIME(timestamp) >= TIMESTAMP_TRUNC(DATE_SUB(CURRENT_DATE(), INTERVAL 1 DAY), DAY)
          AND DATETIME(timestamp) < TIMESTAMP_TRUNC(CURRENT_DATE(), DAY)
        )
        SELECT
          UNIX_MICROS(timestamp) AS ts,
          LAX_STRING(resource.labels.task_id) AS build_id,
          LAX_STRING(labels.id) AS step_id,
          LAX_STRING(labels.output) AS output,
          LAX_STRING(labels.prev) AS previous_step_id,
          LAX_FLOAT64(labels.run_secs) AS run_secs,
        FROM `$inputTable`
        WHERE LAX_STRING(resource.labels.task_id) IN (SELECT ids FROM ids_to_fetch)
        AND TIMESTAMP_DIFF(CURRENT_TIMESTAMP(), timestamp, DAY) < 3
        """
        )
        .withQueryLocation("US")
        .usingStandardSql(),
    )
  return rowsFromBigQuery.apply(
    "Process results of $inputTable",
    ParDo.of(
      object : DoFn<TableRow, KV<String, BigQueryRow>>() {
        @ProcessElement
        fun processElement(context: ProcessContext) {
          val row: TableRow = context.element()
          context.output(
            KV.of(
              row["build_id"].toString(),
              BigQueryRow(
                timestamp = row["ts"].toString().toLong(),
                runSecs = row["run_secs"].toString(),
                stepId = row["step_id"].toString(),
                previousStepId = row["previous_step_id"].toString(),
                output = row["output"].toString(),
              ),
            )
          )
        }
      }
    ),
  )
}

// Java runner requires a wildcard type.
private fun exportToGCS(
  builds: PCollection<KV<String, Iterable<@JvmWildcard BigQueryRow>>>,
  gcsPrefix: String,
) {
  builds
    .apply(
      "Prepare data for export",
      ParDo.of(
        object : DoFn<KV<String, Iterable<@JvmWildcard BigQueryRow>>, GCSFile>() {
          @ProcessElement
          fun processElement(context: ProcessContext) {
            val buildId = context.element().key
            // Save some processing power by not converting every timestamp to Instant and instead
            // sort the rows by their text representation.
            val rows = context.element().value.sortedBy { it.timestamp }
            val startTime = Instant.EPOCH.plus(rows.first().timestamp, ChronoUnit.MICROS)
            val filename = TIME_FORMATTER.format(startTime) + "/$buildId/logs"
            context.output(GCSFile(filename, rows))
          }
        }
      ),
    )
    .apply(
      "Write data to GCS",
      FileIO.writeDynamic<String, GCSFile>()
        .by { it.filename }
        .withDestinationCoder(StringUtf8Coder.of())
        .via(
          Contextful.fn { file: GCSFile -> file.rows.map { it.string() }.joinToString("\n") },
          TextIO.sink(),
        )
        .to(gcsPrefix)
        .withNaming(Contextful.fn { buildId: String -> defaultNaming(buildId, ".csv") })
        .withNumShards(1),
    )
}
