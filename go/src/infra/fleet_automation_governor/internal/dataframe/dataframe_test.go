// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package dataframe

import (
	"sort"
	"testing"

	"github.com/google/go-cmp/cmp"
)

// mockRow is a mock implementation of the Row interface for testing.
type mockRow struct{}

func (m *mockRow) GetColumns() []string {
	return []string{"col1"}
}

func (m *mockRow) DeleteColumn(col string) {}

func (m *mockRow) GetValue(columnName string) (any, error) {
	return "mockValue", nil
}

func TestNewFlatTable(t *testing.T) {
	t.Parallel()
	columns := []string{"col1", "col2"}
	table := NewFlatTable(columns)

	if diff := cmp.Diff(table.GetColumns(), columns); diff != "" {
		t.Errorf("NewFlatTable: Columns not initialized correctly. Expected %v, got %v, diff (-want +got):\n%s", columns, table.GetColumns(), diff)
	}

	if len(table.GetRows()) != 0 {
		t.Errorf("NewFlatTable: Rows not initialized correctly. Expected empty slice, got %v", table.GetRows())
	}
}

func TestFlatTable_AddRow(t *testing.T) {
	t.Parallel()
	table := NewFlatTable([]string{"col1", "col2"})
	row := NewRowFromMap(map[string]any{"col1": 1, "col2": "a"})

	err := table.AddRow(row)
	if err != nil {
		t.Errorf("AddRow: Error adding row: %v", err)
	}

	if len(table.GetRows()) != 1 {
		t.Errorf("AddRow: Row not added. Expected 1 row, got %d", len(table.GetRows()))
	}

	addedRow, _ := table.GetRow(0)
	val1, _ := addedRow.GetValue("col1")
	val2, _ := addedRow.GetValue("col2")
	if val1 != 1 || val2 != "a" {
		t.Errorf("AddRow: Row content incorrect.")
	}
}

func TestFlatTable_AddRow_InvalidRowType(t *testing.T) {
	t.Parallel()
	table := NewFlatTable([]string{"col1"})
	row := &mockRow{}

	err := table.AddRow(row)
	if err == nil {
		t.Errorf("AddRow: Expected error when adding invalid row type, got nil")
	}
}

func TestFlatTable_GetRow(t *testing.T) {
	t.Parallel()
	table := NewFlatTable([]string{"col1", "col2"})
	row1 := NewRowFromMap(map[string]any{"col1": 1, "col2": "a"})
	row2 := NewRowFromMap(map[string]any{"col1": 2, "col2": "b"})
	table.AddRow(row1)
	table.AddRow(row2)

	row, err := table.GetRow(1)
	if err != nil {
		t.Errorf("GetRow: Error getting row: %v", err)
	}

	val1, _ := row.GetValue("col1")
	val2, _ := row.GetValue("col2")
	if val1 != 2 || val2 != "b" {
		t.Errorf("GetRow: Incorrect row returned.")
	}

	// Test out of range index
	_, err = table.GetRow(2)
	if err == nil {
		t.Errorf("GetRow: Expected error for out of range index, got nil")
	}

	_, err = table.GetRow(-1)
	if err == nil {
		t.Errorf("GetRow: Expected error for negative index, got nil")
	}
}

func TestFlatTable_GetValue(t *testing.T) {
	t.Parallel()
	table := NewFlatTable([]string{"col1", "col2", "col3", "col4"})
	row := NewRowFromMap(map[string]any{"col1": 1, "col2": "a", "col3": 1.23, "col4": true})
	table.AddRow(row)

	// Test int
	value, err := table.GetValue(0, "col1")
	if err != nil {
		t.Errorf("GetValue: Error getting value: %v", err)
	}
	if value != 1 {
		t.Errorf("GetValue: Incorrect value returned. Expected 1 (type %T), got %v (type %T)", 1, value, value)
	}

	// Test string
	value, err = table.GetValue(0, "col2")
	if err != nil {
		t.Errorf("GetValue: Error getting value: %v", err)
	}
	if value != "a" {
		t.Errorf("GetValue: Incorrect value returned. Expected 'a', got %v", value)
	}

	// Test float
	value, err = table.GetValue(0, "col3")
	if err != nil {
		t.Errorf("GetValue: Error getting value: %v", err)
	}
	if value != 1.23 {
		t.Errorf("GetValue: Incorrect value returned. Expected 1.23, got %v", value)
	}

	// Test bool
	value, err = table.GetValue(0, "col4")
	if err != nil {
		t.Errorf("GetValue: Error getting value: %v", err)
	}
	if value != true {
		t.Errorf("GetValue: Incorrect value returned. Expected true, got %v", value)
	}

	// Test invalid row index
	_, err = table.GetValue(1, "col1")
	if err == nil {
		t.Errorf("GetValue: Expected error for invalid row index, got nil")
	}

	// Test invalid column name
	_, err = table.GetValue(0, "col5")
	if err == nil {
		t.Errorf("GetValue: Expected error for invalid column name, got nil")
	}
}

func TestFlatTable_IterateRows(t *testing.T) {
	t.Parallel()
	table := NewFlatTable([]string{"col1", "col2"})
	row1 := NewRowFromMap(map[string]any{"col1": 1, "col2": "a"})
	row2 := NewRowFromMap(map[string]any{"col1": 2, "col2": "b"})
	table.AddRow(row1)
	table.AddRow(row2)

	var iteratedRows []Row
	callback := func(row Row) {
		iteratedRows = append(iteratedRows, row)
	}

	table.IterateRows(callback)

	if len(iteratedRows) != 2 {
		t.Errorf("IterateRows: Incorrect number of rows iterated. Expected 2, got %d", len(iteratedRows))
	}

	val1, _ := iteratedRows[0].GetValue("col1")
	val2, _ := iteratedRows[0].GetValue("col2")
	if val1 != 1 || val2 != "a" {
		t.Errorf("IterateRows: Incorrect row iterated.")
	}

	val1, _ = iteratedRows[1].GetValue("col1")
	val2, _ = iteratedRows[1].GetValue("col2")
	if val1 != 2 || val2 != "b" {
		t.Errorf("IterateRows: Incorrect row iterated.")
	}
}

func TestFlatTable_DropColumn(t *testing.T) {
	t.Parallel()
	table := NewFlatTable([]string{"col1", "col2", "col3"})
	row1 := NewRowFromMap(map[string]any{"col1": 1, "col2": "a", "col3": true})
	row2 := NewRowFromMap(map[string]any{"col1": 2, "col2": "b", "col3": false})
	table.AddRow(row1)
	table.AddRow(row2)

	cases := []struct {
		droppingCol     string
		expectedColumns []string
	}{
		{"col2", []string{"col1", "col3"}},
		{"col3", []string{"col1"}},
	}
	for _, tc := range cases {

		table.DropColumn(tc.droppingCol)

		if diff := cmp.Diff(table.GetColumns(), tc.expectedColumns); diff != "" {
			t.Errorf("DropColumn: Columns not updated correctly. Expected %v, got %v, diff (-want +got):\n%s", tc.expectedColumns, table.GetColumns(), diff)
		}

		for _, row := range table.GetRows() {
			_, err := row.GetValue(tc.droppingCol)
			if err == nil {
				t.Errorf("DropColumn: Column %q should be removed from rows", tc.droppingCol)
			}
		}
	}

	// Test dropping a non-existent column
	originalColumns := table.GetColumns()
	table.DropColumn("col4")
	if diff := cmp.Diff(table.GetColumns(), originalColumns); diff != "" {
		t.Errorf("DropColumn: Dropping non-existent column should not change Columns, diff (-want +got):\n%s", diff)
	}
}

func TestFlatTable_RowOperations(t *testing.T) {
	t.Parallel()

	t.Run("GetColumns", func(t *testing.T) {
		t.Parallel()
		table := NewFlatTable([]string{"col1", "col2"})
		row := NewRowFromMap(map[string]any{"col1": 1, "col2": "a"})
		table.AddRow(row)

		row, _ = table.GetRow(0)
		cols := row.GetColumns()
		sort.Strings(cols)
		expectedCols := []string{"col1", "col2"}
		sort.Strings(expectedCols)
		if diff := cmp.Diff(cols, expectedCols); diff != "" {
			t.Errorf("GetColumns: Incorrect columns returned. Expected %v, got %v, diff (-want +got):\n%s", expectedCols, cols, diff)
		}
	})

	t.Run("DeleteColumn", func(t *testing.T) {
		t.Parallel()
		table := NewFlatTable([]string{"col1", "col2"})
		row := NewRowFromMap(map[string]any{"col1": 1, "col2": "a"})
		table.AddRow(row)

		row, _ = table.GetRow(0)
		row.DeleteColumn("col1")

		_, err := row.GetValue("col1")
		if err == nil {
			t.Errorf("DeleteColumn: Expected error when getting value from deleted column, got nil")
		}

		// Verify that the original DataFrame is not modified
		val, err := table.GetValue(0, "col1")
		if err != nil {
			t.Errorf("DeleteColumn: Original DataFrame should not be modified")
		}
		if val != 1 {
			t.Errorf("DeleteColumn: Original DataFrame value incorrect. Expected 1, got %v", val)
		}
	})
}
