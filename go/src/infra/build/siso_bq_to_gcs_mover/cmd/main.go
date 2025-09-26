// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"flag"
	"fmt"
	"log"
	"reflect"
	"sort"
	"strings"
	"time"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/bigqueryio"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/io/filesystem"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/x/beamx"
)

var (
	projects      = flag.String("projects", "rbe-chrome-trusted, rbe-chrome-untrusted, rbe-chromium-trusted, rbe-chromium-untrusted", "Comma separated list of projects to extract data from.")
	tablePostfix  = flag.String("tablePostfix", "cloudlogging._Default", "Table postfix to extract data from in form <dataset_id>.<table_id>.")
	outputGcsPath = flag.String("outputGcsPath", "gs://chrome-siso-logs/siso-step-logs", "Output GCS path to write data to.")
)

type bqReadRow struct {
	Timestamp      int64   `bigquery:"ts"`
	BuildID        string  `bigquery:"build_id"`
	StepID         string  `bigquery:"step_id"`
	Output         string  `bigquery:"output"`
	PreviousStepID string  `bigquery:"previous_step_id"`
	RunSecs        float64 `bigquery:"run_secs"`
}

func init() {
	beam.RegisterType(reflect.TypeOf(bqReadRow{}))
	beam.RegisterType(reflect.TypeOf(GCSFile{}))
	beam.RegisterFunction(formatBigQueryRow)
	beam.RegisterType(reflect.TypeOf((*prepareGCSFileFn)(nil)).Elem())
}

// BigQueryRow corresponds to the BigQueryRow data class in the Kotlin code.
type BigQueryRow struct {
	Timestamp      int64
	RunSecs        string
	StepID         string
	PreviousStepID string
	Output         string
}

// GCSFile corresponds to the GCSFile data class in the Kotlin code.
type GCSFile struct {
	Filename string
	Rows     []BigQueryRow
}

func main() {
	flag.Parse()
	beam.Init()

	p, s := beam.NewPipelineWithRoot()

	projectList := strings.Split(*projects, ",")
	for i := range projectList {
		projectList[i] = strings.TrimSpace(projectList[i])
	}

	runPipeline(s, projectList, *tablePostfix, *outputGcsPath)

	if err := beamx.Run(context.Background(), p); err != nil {
		log.Fatalf("Failed to execute job: %v", err)
	}
}

func runPipeline(s beam.Scope, projects []string, tablePostfix, outputGcsPath string) {
	var pcolls []beam.PCollection
	for _, project := range projects {
		inputTable := fmt.Sprintf("%s.%s", project, tablePostfix)
		pcolls = append(pcolls, readFromBigQuery(s, project, inputTable))
	}

	s = s.Scope("Join all the queries results")
	rows := beam.Flatten(s, pcolls...)
	s = s.Scope("Group results by build ID")
	grouped := beam.GroupByKey(s, rows)
	exportToGCS(s, grouped, outputGcsPath)
}

type prepareGCSFileFn struct {
	GcsPrefix string
}

func (fn *prepareGCSFileFn) ProcessElement(buildID string, rowsIter func(*BigQueryRow) bool) GCSFile {
	var rows []BigQueryRow
	var row BigQueryRow
	for rowsIter(&row) {
		rows = append(rows, row)
	}

	sort.Slice(rows, func(i, j int) bool {
		return rows[i].Timestamp < rows[j].Timestamp
	})

	if len(rows) == 0 {
		return GCSFile{} // Should not happen with GroupByKey
	}

	// Format timestamp to yyyy/MM/dd/HH
	startTime := time.UnixMicro(rows[0].Timestamp).UTC()
	filename := fmt.Sprintf("%s/%s/%s/logs.csv", fn.GcsPrefix, startTime.Format("2006/01/02/15"), buildID)

	return GCSFile{Filename: filename, Rows: rows}
}

func buildGCSFileContent(file GCSFile) string {
	var contentBuilder strings.Builder
	for _, r := range file.Rows {
		contentBuilder.WriteString(fmt.Sprintf("%d,%s,%s,%s,%s\n", r.Timestamp, r.RunSecs, r.StepID, r.PreviousStepID, r.Output))
	}
	return contentBuilder.String()
}

func exportToGCS(s beam.Scope, builds beam.PCollection, gcsPrefix string) {
	s = s.Scope("Prepare data for export")
	preparedFiles := beam.ParDo(s, &prepareGCSFileFn{GcsPrefix: gcsPrefix}, builds)
	s = s.Scope("Write data to GCS")
	writeGCSFiles(s, preparedFiles)
}

func writeGCSFiles(s beam.Scope, files beam.PCollection) {
	beam.ParDo0(s, func(ctx context.Context, file GCSFile) error {
		if file.Filename == "" {
			return nil
		}

		content := buildGCSFileContent(file)

		fs, err := filesystem.New(ctx, file.Filename)
		if err != nil {
			log.Printf("Failed to create filesystem for %s: %v", file.Filename, err)
			return err
		}
		defer fs.Close()

		if err := filesystem.Write(ctx, fs, file.Filename, []byte(content)); err != nil {
			log.Printf("Failed to write to file %s: %v", file.Filename, err)
			return err
		}

		return nil
	}, files)
}

func formatBigQueryRow(row bqReadRow) (string, BigQueryRow) {
	return row.BuildID, BigQueryRow{
		Timestamp:      row.Timestamp,
		RunSecs:        fmt.Sprintf("%f", row.RunSecs),
		StepID:         row.StepID,
		PreviousStepID: row.PreviousStepID,
		Output:         row.Output,
	}
}

func readFromBigQuery(s beam.Scope, project, inputTable string) beam.PCollection {
	s = s.Scope(fmt.Sprintf("Read Build Info From %s", inputTable))
	query := buildQuery(inputTable)

	rows := bigqueryio.Query(s, project, query, reflect.TypeOf(bqReadRow{}), bigqueryio.UseStandardSQL())

	s = s.Scope(fmt.Sprintf("Process results of %s", inputTable))
	return beam.ParDo(s, formatBigQueryRow, rows)
}

func buildQuery(table string) string {
	return fmt.Sprintf(`
		WITH ids_to_fetch AS (
			SELECT DISTINCT(id) AS ids
			FROM cr-buildbucket.raw.completed_builds,
      			UNNEST(tags) AS tag
			WHERE tag.key = "ninja_invocation_id"
				AND DATETIME(create_time) >= TIMESTAMP_TRUNC(DATE_SUB(CURRENT_DATE(), INTERVAL 1 DAY), DAY)
				AND DATETIME(end_time) < TIMESTAMP_TRUNC(CURRENT_DATE(), DAY)
		)
		SELECT
			UNIX_MICROS(timestamp) AS ts,
			LAX_STRING(resource.labels.task_id) AS build_id,
			LAX_STRING(labels.id) AS step_id,
			LAX_STRING(labels.output) AS output,
			LAX_STRING(labels.prev) AS previous_step_id,
			LAX_FLOAT64(labels.run_secs) AS run_secs
		FROM %s
		WHERE LAX_STRING(resource.labels.task_id) IN (SELECT ids FROM ids_to_fetch)
		AND DATETIME(timestamp) >= TIMESTAMP_TRUNC(DATE_SUB(CURRENT_DATE(), INTERVAL 1 DAY), DAY)
  		AND DATETIME(timestamp) < TIMESTAMP_TRUNC(CURRENT_DATE(), DAY)
	`, table)
}
