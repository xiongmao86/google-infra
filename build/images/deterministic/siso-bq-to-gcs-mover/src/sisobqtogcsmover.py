# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import logging
from typing import Any, Dict, Iterable

import apache_beam as beam
from apache_beam.options.pipeline_options import (
    GoogleCloudOptions,
    PipelineOptions,
    SetupOptions,
)
from apache_beam.runners.runner import PipelineResult


class PrepareForExport(beam.DoFn):
  """
  Formats the grouped data for GCS export.
  Generates a filename from buildID and date, and formats the content.
  """

  def process(self, element: Dict[str, Any]) -> Iterable[tuple[str, str]]:
    from datetime import datetime, timezone

    build_id = element["build_id"]
    rows = element["logs"]

    logging.info(f"Processing build ID: {build_id} with {len(rows)} rows")

    if not rows:
      logging.info(f"No rows found for build ID: {build_id}")
      return

    first_timestamp_micros = rows[0]["ts"]
    first_timestamp_secs = first_timestamp_micros / 1_000_000

    dt_object = datetime.fromtimestamp(first_timestamp_secs, tz=timezone.utc)

    time_path = dt_object.strftime("%Y/%m/%d/%H")

    filename = f"{time_path}/{build_id}/logs"

    content = "\n".join(
        f"{r['ts']},{r['run_secs']},{r['step_id']},{r['previous_step_id']},{r['output']}"
        for r in rows)

    yield (filename, content)


class WriteToGCS(beam.DoFn):
  """
  Writes the formatted content to a file in GCS.
  """

  def __init__(self, gcs_prefix: str):
    self.gcs_prefix = gcs_prefix

  def process(self, element: tuple[str, str]) -> None:
    from apache_beam.io.gcp import gcsio

    filename, content = element
    full_path = f"{self.gcs_prefix}/{filename}.csv"
    logging.info(f"Writing to GCS: {full_path}")

    gcs = gcsio.GcsIO()
    with gcs.open(full_path, "w") as f:
      f.write(content.encode("utf-8"))


def run(argv=None) -> PipelineResult:
  """
  The main entrypoint for the Dataflow pipeline.
  """
  parser = argparse.ArgumentParser()
  parser.add_argument(
      "--dataProjects",
      dest="data_projects",
      required=False,
      default="rbe-chrome-trusted, rbe-chrome-untrusted, rbe-chromium-trusted, rbe-chromium-untrusted",
      help="Comma separated list of projects to extract data from.",
  )
  parser.add_argument(
      "--tablePostfix",
      dest="table_postfix",
      required=False,
      default="cloudlogging._Default",
      help="Table postfix to extract data from in form <dataset_id>.<table_id>.",
  )
  parser.add_argument(
      "--outputGcsPath",
      dest="output_gcs_path",
      required=False,
      default="gs://chrome-siso-logs/siso-step-logs",
      help="Output GCS path to write data to.",
  )
  known_args, pipeline_args = parser.parse_known_args(argv)

  pipeline_options = PipelineOptions(pipeline_args)
  pipeline_options.view_as(
      GoogleCloudOptions).temp_location = f"{known_args.output_gcs_path}/tmp"
  pipeline_options.view_as(SetupOptions).save_main_session = True

  with beam.Pipeline(options=pipeline_options) as pipeline:
    project_list = [p.strip() for p in known_args.data_projects.split(",")]
    table_postfix = known_args.table_postfix.strip()

    project_pcollections = []

    for project in project_list:
      query = f"""
      WITH ids_to_fetch AS (
        SELECT
          DISTINCT LAX_STRING(resource.labels.task_id) AS ids
        FROM `{project}.{table_postfix}`
        WHERE log_name LIKE '%/logs/siso.step'
        AND DATETIME(timestamp) >= TIMESTAMP_TRUNC(DATE_SUB(CURRENT_DATE(), INTERVAL 1 DAY), DAY)
        AND DATETIME(timestamp) < TIMESTAMP_TRUNC(CURRENT_DATE(), DAY)
      ),
      logs AS (
        SELECT
          LAX_STRING(resource.labels.task_id) AS build_id,
          UNIX_MICROS(timestamp) AS ts,
          LAX_STRING(labels.id) AS step_id,
          LAX_STRING(labels.output) AS output,
          LAX_STRING(labels.prev) AS previous_step_id,
          LAX_FLOAT64(labels.run_secs) AS run_secs
        FROM `{project}.{table_postfix}`
        WHERE log_name LIKE '%/logs/siso.step'
        AND LAX_STRING(resource.labels.task_id) IN (SELECT ids FROM ids_to_fetch)
        AND DATETIME(timestamp) >= TIMESTAMP_TRUNC(DATE_SUB(CURRENT_DATE(), INTERVAL 1 DAY), DAY)
        AND DATETIME(timestamp) < TIMESTAMP_TRUNC(CURRENT_DATE(), DAY)
        AND TIMESTAMP_DIFF(CURRENT_TIMESTAMP(), timestamp, DAY) < 3
      )
      SELECT
        build_id,
        ARRAY_AGG(
          STRUCT(
            ts,
            step_id,
            output,
            previous_step_id,
            run_secs
          )
          ORDER BY ts
        ) AS logs
      FROM logs
      GROUP BY build_id
      """
      pcoll = (
          pipeline
          | f"Read from Big Query for project {project}" >>
          beam.io.ReadFromBigQuery(
              query=query,
              use_standard_sql=True,
          ))
      project_pcollections.append(pcoll)

    (tuple(project_pcollections)
     | "Flatten results" >> beam.Flatten()
     | "Prepare files for export" >> beam.ParDo(PrepareForExport())
     | "Write to GCS" >> beam.ParDo(WriteToGCS(known_args.output_gcs_path))
    )  # type: ignore

    result = pipeline.run()
    result.wait_until_finish()
    return result


if __name__ == "__main__":
  logging.getLogger().setLevel(logging.INFO)
  run()
