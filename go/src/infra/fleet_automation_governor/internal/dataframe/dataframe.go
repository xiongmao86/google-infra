// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dataframe provides a data structure and methods for representing
// and manipulating tabular data.
package dataframe

import (
	"fmt"
	"strconv"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// DataFrame represents a table with arbitrary columns.
// It allows for storing and retrieving rows of data with
// arbitrary columns. It's designed to be used as an internal data
// representation within a larger data processing system.
type DataFrame interface {
	// AddRow adds a Row to the data frame.
	AddRow(Row) error
	// GetRows returns all the rows of the data frame.
	GetRows() []Row
	// GetRow retrieves a row from the DataFrame by its index.
	GetRow(index int) (Row, error)
	// IterateRows iterates over each row in the DataFrame, applying the provided
	// callback function.
	IterateRows(callback func(row Row))
	// GetColumns returns the column names.
	GetColumns() []string
	// DropColumn removes a column from the DataFrame.
	DropColumn(columnName string)
	// GetValue retrieves a value from a specific cell in the DataFrame.
	GetValue(rowIndex int, columnName string) (any, error)
}

type Row interface {
	// GetColumns returns the column names of the Row.
	GetColumns() []string
	// DeleteColumn deletes a column from the Row.
	DeleteColumn(col string)
	// GetValue gets the value associated with the given column name.
	GetValue(columnName string) (any, error)
}

// gotaDataFrame is a DataFrame implementation backed by a gota.DataFrame.
type gotaDataFrame struct {
	df *dataframe.DataFrame
}

// NewFlatTable creates a new flat tble with specified column names.
func NewFlatTable(columns []string) DataFrame {
	s := make([]series.Series, len(columns))
	for i, col := range columns {
		s[i] = series.New([]string{}, series.String, col)
	}
	df := dataframe.New(s...)
	return &gotaDataFrame{
		df: &df,
	}
}

// AddRow adds a new row to the DataFrame.
func (g *gotaDataFrame) AddRow(row Row) error {
	r, ok := row.(*gotaRow)
	if !ok {
		return fmt.Errorf("row is not a gotaRow")
	}
	newDf := g.df.RBind(r.s)
	g.df = &newDf
	return nil
}

// GetRows returns all the rows of the data frame.
func (g *gotaDataFrame) GetRows() []Row {
	rows := make([]Row, g.df.Nrow())
	for i := range g.df.Nrow() {
		rows[i], _ = g.GetRow(i)
	}
	return rows
}

// GetRow retrieves a row by index.
func (g *gotaDataFrame) GetRow(index int) (Row, error) {
	if index < 0 || index >= g.df.Nrow() {
		return nil, fmt.Errorf("index out of range")
	}
	return &gotaRow{s: g.df.Subset([]int{index})}, nil
}

// GetColumns returns the column names.
func (g *gotaDataFrame) GetColumns() []string {
	return g.df.Names()
}

// GetValue retrieves a value from a row and column.
func (g *gotaDataFrame) GetValue(rowIndex int, columnName string) (any, error) {
	if rowIndex < 0 || rowIndex >= g.df.Nrow() {
		return nil, fmt.Errorf("row index out of range")
	}
	colIdx := -1
	for i, name := range g.df.Names() {
		if name == columnName {
			colIdx = i
			break
		}
	}
	if colIdx == -1 {
		return nil, fmt.Errorf("column %q not found", columnName)
	}
	elem := g.df.Elem(rowIndex, colIdx)
	strVal := elem.String()
	if intVal, err := strconv.Atoi(strVal); err == nil {
		return intVal, nil
	}
	if floatVal, err := strconv.ParseFloat(strVal, 64); err == nil {
		return floatVal, nil
	}
	if boolVal, err := strconv.ParseBool(strVal); err == nil {
		return boolVal, nil
	}
	return strVal, nil
}

// IterateRows iterates over all rows in the DataFrame.
func (g *gotaDataFrame) IterateRows(callback func(row Row)) {
	for i := range g.df.Nrow() {
		row, _ := g.GetRow(i)
		callback(row)
	}
}

// DropColumn removes a specified column from the gotaDataFrame.
func (g *gotaDataFrame) DropColumn(columnName string) {
	// Check if the column exists
	exists := false
	for _, name := range g.df.Names() {
		if name == columnName {
			exists = true
			break
		}
	}
	if !exists {
		return
	}
	newDf := g.df.Drop(columnName)
	g.df = &newDf
}

// gotaRow represents a single row in a table
type gotaRow struct {
	s dataframe.DataFrame
}

// NewRowFromMap creates a Row from a map.
// The key of the map is the column name.
func NewRowFromMap(r map[string]any) Row {
	var s []series.Series
	for k, v := range r {
		s = append(s, series.New([]string{fmt.Sprintf("%v", v)}, series.String, k))
	}
	return &gotaRow{s: dataframe.New(s...)}
}

// GetColumns returns the column names of the gotaRow.
func (row *gotaRow) GetColumns() []string {
	return row.s.Names()
}

// GetValue retrieves a value from a Row by column name.
func (row *gotaRow) GetValue(columnName string) (any, error) {
	colIdx := -1
	for i, name := range row.s.Names() {
		if name == columnName {
			colIdx = i
			break
		}
	}
	if colIdx == -1 {
		return nil, fmt.Errorf("column '%s' not found in row", columnName)
	}
	elem := row.s.Elem(0, colIdx)
	strVal := elem.String()
	if intVal, err := strconv.Atoi(strVal); err == nil {
		return intVal, nil
	}
	if floatVal, err := strconv.ParseFloat(strVal, 64); err == nil {
		return floatVal, nil
	}
	if boolVal, err := strconv.ParseBool(strVal); err == nil {
		return boolVal, nil
	}
	return strVal, nil
}

// DeleteColumn deletes a column from the gotaRow.
func (row *gotaRow) DeleteColumn(col string) {
	newDf := row.s.Drop(col)
	row.s = newDf
}
