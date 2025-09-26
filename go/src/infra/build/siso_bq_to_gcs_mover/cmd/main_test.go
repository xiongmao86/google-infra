// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"bytes"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/apache/beam/sdks/v2/go/pkg/beam"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/testing/passert"
	"github.com/apache/beam/sdks/v2/go/pkg/beam/testing/ptest"
)

func TestBuildQuery(t *testing.T) {
	table := "test-project:test-dataset.test-table"
	expectedQuery := fmt.Sprintf(`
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

	query := buildQuery(table)
	if query != expectedQuery {
		t.Errorf("buildQuery() got = %v, want %v", query, expectedQuery)
	}
}

func TestFormatBigQueryRow(t *testing.T) {
	row := bqReadRow{
		Timestamp:      1234567890,
		BuildID:        "build-123",
		StepID:         "step-1",
		PreviousStepID: "step-0",
		Output:         "output",
		RunSecs:        1.23,
	}
	expectedBuildID := "build-123"
	expectedRow := BigQueryRow{
		Timestamp:      1234567890,
		RunSecs:        "1.230000",
		StepID:         "step-1",
		PreviousStepID: "step-0",
		Output:         "output",
	}

	buildID, bigQueryRow := formatBigQueryRow(row)

	if buildID != expectedBuildID {
		t.Errorf("formatBigQueryRow() buildID got = %v, want %v", buildID, expectedBuildID)
	}
	if !reflect.DeepEqual(bigQueryRow, expectedRow) {
		t.Errorf("formatBigQueryRow() row got = %v, want %v", bigQueryRow, expectedRow)
	}
}

type BuildAndRow struct {
	BuildID string
	Row     BigQueryRow
}

func structToKV(e BuildAndRow) (string, BigQueryRow) {
	return e.BuildID, e.Row
}

func TestReadFromBigQuery_Transform(t *testing.T) {
	p, s := beam.NewPipelineWithRoot()

	// Mock BigQuery output
	mockRows := beam.CreateList(s, []bqReadRow{
		{
			Timestamp:      1678886400000000, // March 15, 2023 00:00:00 UTC
			BuildID:        "build-1",
			StepID:         "step-a",
			Output:         "output-a",
			PreviousStepID: "",
			RunSecs:        10.5,
		},
		{
			Timestamp:      1678886460000000, // March 15, 2023 00:01:00 UTC
			BuildID:        "build-1",
			StepID:         "step-b",
			Output:         "output-b",
			PreviousStepID: "step-a",
			RunSecs:        20.0,
		},
	})

	// Simulate the transformation logic of readFromBigQuery
	transformed := beam.ParDo(s, formatBigQueryRow, mockRows)

	expectedInput := beam.CreateList(s, []BuildAndRow{
		{
			BuildID: "build-1",
			Row: BigQueryRow{
				Timestamp:      1678886400000000,
				RunSecs:        "10.500000",
				StepID:         "step-a",
				PreviousStepID: "",
				Output:         "output-a",
			},
		},
		{
			BuildID: "build-1",
			Row: BigQueryRow{
				Timestamp:      1678886460000000,
				RunSecs:        "20.000000",
				StepID:         "step-b",
				PreviousStepID: "step-a",
				Output:         "output-b",
			},
		},
	})

	expected := beam.ParDo(s, structToKV, expectedInput)

	formattedTransformed := beam.ParDo(s, formatKV, transformed)
	formattedExpected := beam.ParDo(s, formatKV, expected)

	passert.Equals(s, formattedTransformed, formattedExpected)

	if err := ptest.Run(p); err != nil {
		t.Fatalf("Pipeline failed: %v", err)
	}
}

func formatKV(buildID string, row BigQueryRow) string {
	return fmt.Sprintf("%s: %d, %s, %s, %s, %s", buildID, row.Timestamp, row.RunSecs, row.StepID, row.PreviousStepID, row.Output)
}

func TestPrepareGCSFileFn(t *testing.T) {
	p, s := beam.NewPipelineWithRoot()

	t1 := time.Date(2023, 3, 15, 12, 0, 0, 0, time.UTC).UnixMicro()
	t2 := time.Date(2023, 3, 15, 12, 1, 0, 0, time.UTC).UnixMicro()
	t3 := time.Date(2023, 3, 15, 13, 0, 0, 0, time.UTC).UnixMicro()

	input := []BuildAndRow{
		{
			BuildID: "build-1",
			Row:     BigQueryRow{Timestamp: t1, RunSecs: "10.5", StepID: "step-a"},
		},
		{
			BuildID: "build-1",
			Row:     BigQueryRow{Timestamp: t2, RunSecs: "20.0", StepID: "step-b"},
		},
		{
			BuildID: "build-2",
			Row:     BigQueryRow{Timestamp: t3, RunSecs: "5.0", StepID: "step-c"},
		},
	}
	gcsPrefix := "gs://my-bucket/logs"

	rows := beam.CreateList(s, input)
	kv := beam.ParDo(s, structToKV, rows)
	grouped := beam.GroupByKey(s, kv)
	preparedFiles := beam.ParDo(s, &prepareGCSFileFn{GcsPrefix: gcsPrefix}, grouped)

	expectedOutput := []GCSFile{
		{
			Filename: "gs://my-bucket/logs/2023/03/15/12/build-1/logs.csv",
			Rows: []BigQueryRow{
				{Timestamp: t1, RunSecs: "10.5", StepID: "step-a"},
				{Timestamp: t2, RunSecs: "20.0", StepID: "step-b"},
			},
		},
		{
			Filename: "gs://my-bucket/logs/2023/03/15/13/build-2/logs.csv",
			Rows: []BigQueryRow{
				{Timestamp: t3, RunSecs: "5.0", StepID: "step-c"},
			},
		},
	}

	expectedPColl := beam.CreateList(s, expectedOutput)

	passert.Equals(s, preparedFiles, expectedPColl)

	if err := ptest.Run(p); err != nil {
		t.Fatalf("Pipeline failed: %v", err)
	}
}

func TestExportToGCS(t *testing.T) {
	p, s := beam.NewPipelineWithRoot()

	tempDir, err := os.MkdirTemp("", "gcs-export-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	t1 := time.Date(2023, 3, 15, 12, 0, 0, 0, time.UTC).UnixMicro()
	t2 := time.Date(2023, 3, 15, 12, 1, 0, 0, time.UTC).UnixMicro()
	t3 := time.Date(2023, 3, 15, 13, 0, 0, 0, time.UTC).UnixMicro()

	input := []BuildAndRow{
		{
			BuildID: "build-1",
			Row: BigQueryRow{
				Timestamp:      t2, // 12:01
				RunSecs:        "20.0",
				StepID:         "step-b",
				PreviousStepID: "step-a",
				Output:         "output-b",
			},
		},
		{
			BuildID: "build-1",
			Row: BigQueryRow{
				Timestamp:      t1, // 12:00
				RunSecs:        "10.5",
				StepID:         "step-a",
				PreviousStepID: "",
				Output:         "output-a",
			},
		},
		{
			BuildID: "build-2",
			Row: BigQueryRow{
				Timestamp:      t3, // 13:00
				RunSecs:        "5.0",
				StepID:         "step-c",
				PreviousStepID: "",
				Output:         "output-c",
			},
		},
	}

	rows := beam.CreateList(s, input)
	kv := beam.ParDo(s, structToKV, rows)
	grouped := beam.GroupByKey(s, kv)

	exportToGCS(s, grouped, tempDir)

	if err := ptest.Run(p); err != nil {
		t.Fatalf("Pipeline failed: %v", err)
	}

	// Verify files
	file1Path := filepath.Join(tempDir, "2023/03/15/12/build-1/logs.csv")
	content1, err := os.ReadFile(file1Path)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", file1Path, err)
	}
	expectedContent1 := fmt.Sprintf("%d,10.5,step-a,,output-a\n%d,20.0,step-b,step-a,output-b\n", t1, t2)
	if string(content1) != expectedContent1 {
		t.Errorf("File content for %s is wrong. Got %q, want %q", file1Path, string(content1), expectedContent1)
	}

	file2Path := filepath.Join(tempDir, "2023/03/15/13/build-2/logs.csv")
	content2, err := os.ReadFile(file2Path)
	if err != nil {
		t.Fatalf("Failed to read file %s: %v", file2Path, err)
	}
	expectedContent2 := fmt.Sprintf("%d,5.0,step-c,,output-c\n", t3)
	if string(content2) != expectedContent2 {
		t.Errorf("File content for %s is wrong. Got %q, want %q", file2Path, string(content2), expectedContent2)
	}
}

func TestPrepareGCSFileFn_EmptyRows(t *testing.T) {
	fn := &prepareGCSFileFn{GcsPrefix: "gs://test"}

	rowsIter := func(row *BigQueryRow) bool {
		return false
	}

	gcsFile := fn.ProcessElement("build-empty", rowsIter)

	if gcsFile.Filename != "" || len(gcsFile.Rows) != 0 {
		t.Errorf("ProcessElement with empty rows should return empty GCSFile, but got %+v", gcsFile)
	}
}

func TestBuildGCSFileContent(t *testing.T) {
	file := GCSFile{
		Filename: "test.csv",
		Rows: []BigQueryRow{
			{Timestamp: 1, RunSecs: "1.1", StepID: "s1", PreviousStepID: "", Output: "o1"},
			{Timestamp: 2, RunSecs: "2.2", StepID: "s2", PreviousStepID: "s1", Output: "o2"},
		},
	}
	expected := "1,1.1,s1,,o1\n2,2.2,s2,s1,o2\n"
	content := buildGCSFileContent(file)
	if content != expected {
		t.Errorf("buildGCSFileContent() got = %q, want %q", content, expected)
	}
}

func TestWriteGCSFiles(t *testing.T) {
	// Setup for write error test case
	tempDir, err := os.MkdirTemp("", "write-error-test")
	if err != nil {
		t.Fatalf("Failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)
	dirAsFile := filepath.Join(tempDir, "dir-as-file")
	if err := os.Mkdir(dirAsFile, 0755); err != nil {
		t.Fatalf("Failed to create dir: %v", err)
	}

	testCases := []struct {
		name                string
		file                GCSFile
		expectPipelineError bool
		expectedLog         string
		unexpectedLog       string
	}{
		{
			name: "Filesystem New Error",
			file: GCSFile{
				Filename: "invalid-scheme://foo/bar",
				Rows:     []BigQueryRow{{Timestamp: 1}},
			},
			expectPipelineError: true,
			expectedLog:         "Failed to create filesystem for invalid-scheme://foo/bar",
		},
		{
			name: "Filesystem Write Error",
			file: GCSFile{
				Filename: dirAsFile,
				Rows:     []BigQueryRow{{Timestamp: 1}},
			},
			expectPipelineError: true,
			expectedLog:         fmt.Sprintf("Failed to write to file %s", dirAsFile),
		},
		{
			name: "Empty Filename",
			file: GCSFile{
				Filename: "",
				Rows:     []BigQueryRow{{Timestamp: 1}},
			},
			expectPipelineError: false,
			unexpectedLog:       "Failed",
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			log.SetOutput(&buf)
			defer func() {
				log.SetOutput(os.Stderr)
			}()

			p, s := beam.NewPipelineWithRoot()
			files := beam.CreateList(s, []GCSFile{tc.file})
			writeGCSFiles(s, files)

			err := ptest.Run(p)

			if tc.expectPipelineError && err == nil {
				t.Fatalf("Pipeline was expected to fail, but it succeeded.")
			}
			if !tc.expectPipelineError && err != nil {
				t.Fatalf("Pipeline failed unexpectedly: %v", err)
			}

			logs := buf.String()
			if tc.expectedLog != "" && !strings.Contains(logs, tc.expectedLog) {
				t.Errorf("Expected log message not found. Want: %q, Got: %q", tc.expectedLog, logs)
			}
			if tc.unexpectedLog != "" && strings.Contains(logs, tc.unexpectedLog) {
				t.Errorf("Unexpected log message found: %q", logs)
			}
		})
	}
}

func TestMain(m *testing.M) {
	ptest.MainWithDefault(m, "direct")
}
