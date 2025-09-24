// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dataframe

import (
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
)

func TestNewFlatTable(t *testing.T) {
	t.Parallel()
	schema := Schema{"colA": String, "colB": Integer}
	table := NewFlatTable(schema)

	if table.Nrow() != 0 {
		t.Errorf("NewFlatTable: Expected 0 rows, got %d", table.Nrow())
	}

	// Check schema and columns
	if diff := cmp.Diff(table.Schema(), schema); diff != "" {
		t.Errorf("NewFlatTable: Schema not initialized correctly (-want +got):\n%s", diff)
	}

	// Check columns (order is not guaranteed by map, so we sort)
	cols := table.GetColumns()
	sort.Strings(cols)
	expectedCols := []string{"colA", "colB"}
	if diff := cmp.Diff(cols, expectedCols); diff != "" {
		t.Errorf("NewFlatTable: Columns not initialized correctly (-want +got):\n%s", diff)
	}
}

func TestAddRow_Success(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer, "name": String, "value": Float, "active": Boolean}
	table := NewFlatTable(schema)

	row := NewRowFromMap(map[string]any{
		"id":     1,
		"name":   "test",
		"value":  123.45,
		"active": true,
	})

	err := table.AddRow(row)
	if err != nil {
		t.Fatalf("AddRow: unexpected error: %v", err)
	}

	if table.Nrow() != 1 {
		t.Errorf("AddRow: Expected 1 row, got %d", table.Nrow())
	}

	// Verify values
	valID, _ := table.GetValue(0, "id")
	if valID != 1 {
		t.Errorf("GetValue: for 'id' expected 1, got %v", valID)
	}
	valName, _ := table.GetValue(0, "name")
	if valName != "test" {
		t.Errorf("GetValue: for 'name' expected 'test', got %v", valName)
	}
}

func TestAddRow_TypeMismatch(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer}
	table := NewFlatTable(schema)

	// 'id' is a string, but schema expects an integer.
	row := NewRowFromMap(map[string]any{"id": "not-an-integer"})

	err := table.AddRow(row)
	if err == nil {
		t.Fatal("AddRow: expected a type mismatch error, but got nil")
	}
}

func TestAddRow_MissingColumn(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer, "name": String}
	table := NewFlatTable(schema)

	// Row is missing the 'name' column.
	row := NewRowFromMap(map[string]any{"id": 1})

	err := table.AddRow(row)
	if err != nil {
		t.Fatalf("AddRow: unexpected error when adding row with missing column: %v", err)
	}

	if table.Nrow() != 1 {
		t.Errorf("AddRow: Expected 1 row, got %d", table.Nrow())
	}

	// Check that the missing value is represented as the string "NaN".
	// This is a specific behavior of the underlying gota library.
	valName, err := table.GetValue(0, "name")
	if err != nil {
		t.Fatalf("GetValue for name failed unexpectedly: %v", err)
	}
	s, ok := valName.(string)
	if !ok || s != "NaN" {
		t.Errorf("GetValue: Expected string \"NaN\" for missing string value, got %T %v", valName, valName)
	}

	// Check that the provided value is present.
	valID, err := table.GetValue(0, "id")
	if err != nil {
		t.Fatalf("GetValue for id failed unexpectedly: %v", err)
	}
	if valID != 1 {
		t.Errorf("GetValue: Expected 1 for id value, got %v", valID)
	}
}

func TestGetRows(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer, "name": String}
	table := NewFlatTable(schema)
	table.AddRow(NewRowFromMap(map[string]any{"id": 1, "name": "A"}))
	table.AddRow(NewRowFromMap(map[string]any{"id": 2, "name": "B"}))

	rows := table.GetRows()
	if len(rows) != 2 {
		t.Fatalf("GetRows: expected 2 rows, got %d", len(rows))
	}
	// Check data from the second row
	val, _ := rows[1].GetValue("name")
	if val != "B" {
		t.Errorf("GetRows: expected value 'B' in row 1, got %v", val)
	}
}

func TestGetRowAndIterateRows(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer, "name": String}
	table := NewFlatTable(schema)
	table.AddRow(NewRowFromMap(map[string]any{"id": 1, "name": "A"}))
	table.AddRow(NewRowFromMap(map[string]any{"id": 2, "name": "B"}))

	// Test GetRow
	row, err := table.GetRow(1)
	if err != nil {
		t.Fatalf("GetRow: unexpected error: %v", err)
	}
	val, _ := row.GetValue("name")
	if val != "B" {
		t.Errorf("GetRow: expected value 'B', got %v", val)
	}

	// Test GetRow out of bounds
	_, err = table.GetRow(2)
	if err == nil {
		t.Error("GetRow: expected error for out-of-bounds index, got nil")
	}
	_, err = table.GetRow(-1)
	if err == nil {
		t.Error("GetRow: expected error for negative index, got nil")
	}

	// Test IterateRows
	var results []string
	table.IterateRows(func(r Row) {
		name, _ := r.GetValue("name")
		results = append(results, name.(string))
	})

	expected := []string{"A", "B"}
	if diff := cmp.Diff(expected, results); diff != "" {
		t.Errorf("IterateRows: iterated results mismatch (-want +got):\n%s", diff)
	}
}

func TestGetValue_ErrorPaths(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer}
	table := NewFlatTable(schema)
	table.AddRow(NewRowFromMap(map[string]any{"id": 1}))

	// Test GetValue with out-of-bounds row index
	_, err := table.GetValue(1, "id")
	if err == nil {
		t.Error("GetValue: expected error for out-of-bounds index, got nil")
	}

	// Test GetValue with non-existent column
	_, err = table.GetValue(0, "non_existent")
	if err == nil {
		t.Error("GetValue: expected error for non-existent column, got nil")
	}
}

func TestDropColumn(t *testing.T) {
	t.Parallel()
	schema := Schema{"id": Integer, "name": String, "extra": Boolean}
	table := NewFlatTable(schema)

	table.DropColumn("extra")

	// Check columns
	cols := table.GetColumns()
	sort.Strings(cols)
	expectedCols := []string{"id", "name"}
	if diff := cmp.Diff(expectedCols, cols); diff != "" {
		t.Errorf("DropColumn: columns mismatch (-want +got):\n%s", diff)
	}

	// Check schema
	expectedSchema := Schema{"id": Integer, "name": String}
	if diff := cmp.Diff(expectedSchema, table.Schema()); diff != "" {
		t.Errorf("DropColumn: schema mismatch (-want +got):\n%s", diff)
	}

	// Dropping a non-existent column should not change anything.
	table.DropColumn("non_existent")
	cols = table.GetColumns()
	sort.Strings(cols)
	if diff := cmp.Diff(expectedCols, cols); diff != "" {
		t.Errorf("DropColumn: dropping non-existent column changed columns (-want +got):\n%s", diff)
	}
}

func TestRow_Methods(t *testing.T) {
	t.Parallel()
	row := NewRowFromMap(map[string]any{"id": 1, "name": "A"})

	// Test GetValue
	val, err := row.GetValue("name")
	if err != nil {
		t.Fatalf("GetValue: unexpected error: %v", err)
	}
	if val != "A" {
		t.Errorf("GetValue: expected 'A', got %v", val)
	}

	// Test GetValue for non-existent column
	_, err = row.GetValue("non_existent")
	if err == nil {
		t.Error("GetValue: expected error for non-existent column, got nil")
	}

	// Test GetColumns
	cols := row.GetColumns()
	sort.Strings(cols)
	expected := []string{"id", "name"}
	if diff := cmp.Diff(expected, cols); diff != "" {
		t.Errorf("GetColumns: mismatch (-want +got):\n%s", diff)
	}
}
