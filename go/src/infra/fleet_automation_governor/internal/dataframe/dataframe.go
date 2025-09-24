// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dataframe provides the core data structure for FLAG pipelines.
//
// It defines a generic DataFrame interface and a Row interface for
// representing and manipulating tabular data. The primary implementation is a
// wrapper around the `gota` library, which provides a powerful and efficient
// engine for data manipulation. This wrapper approach creates a stable,
// project-specific API, abstracting away the underlying implementation details.
package dataframe

import (
	"fmt"
	"reflect"

	gotadf "github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// DataType is an enum representing the abstract data types for a DataFrame
// column.
type DataType string

const (
	String  DataType = "string"
	Integer DataType = "integer"
	Float   DataType = "float"
	Boolean DataType = "boolean"
)

// Schema defines the structure of a DataFrame, mapping column names to their
// data types.
type Schema map[string]DataType

// DataFrame represents a table of data.
type DataFrame interface {
	// AddRow adds a new row to the DataFrame.
	AddRow(row Row) error
	// GetRows returns all rows in the DataFrame.
	GetRows() []Row
	// GetRow returns a single row by its index.
	GetRow(index int) (Row, error)
	// IterateRows applies a callback function to each row in the DataFrame.
	IterateRows(callback func(row Row))
	// GetColumns returns the names of the columns in the DataFrame.
	GetColumns() []string
	// DropColumn removes a column from the DataFrame.
	DropColumn(columnName string)
	// GetValue returns the value of a specific cell (row index, column name).
	GetValue(rowIndex int, columnName string) (any, error)
	// Nrow returns the number of rows in the DataFrame.
	Nrow() int
	// Schema returns the schema of the DataFrame.
	Schema() Schema
}

// Row represents a single row of data.
type Row interface {
	// GetColumns returns the names of the columns in the row.
	GetColumns() []string
	// GetValue returns the value of a specific column in the row.
	GetValue(columnName string) (any, error)
}

// gotaDataFrame is the implementation of DataFrame using gota.
type gotaDataFrame struct {
	df     *gotadf.DataFrame
	schema Schema
}

// NewFlatTable creates a new flat table with a defined schema.
func NewFlatTable(schema Schema) DataFrame {
	var gotaSeries []series.Series
	for colName, dataType := range schema {
		s := series.New(nil, toGotaType(dataType), colName)
		gotaSeries = append(gotaSeries, s)
	}
	df := gotadf.New(gotaSeries...)
	// gota.New can't initialize an empty dataframe directly.
	// The workaround is to create a 1-row NA dataframe and subset it to 0 rows.
	emptyDf := df.Subset([]int{})
	return &gotaDataFrame{
		df:     &emptyDf,
		schema: schema,
	}
}

func (g *gotaDataFrame) Nrow() int {
	return g.df.Nrow()
}

func (g *gotaDataFrame) Schema() Schema {
	return g.schema
}

// typeMap maps a reflect.Kind to our DataType for efficient type validation.
// It's defined at the package level to avoid re-initializing it on every AddRow
// call.
var typeMap = map[reflect.Kind]DataType{
	reflect.Int:     Integer,
	reflect.Float32: Float,
	reflect.Float64: Float,
	reflect.Bool:    Boolean,
	reflect.String:  String,
}

// AddRow adds a new row to the DataFrame.
func (g *gotaDataFrame) AddRow(row Row) error {
	newRowData := make(map[string]any)
	for _, colName := range g.GetColumns() {
		// If the row is missing a column defined in the dataframe,
		// treat it as nil.
		val, err := row.GetValue(colName)
		if err != nil {
			val = nil
		}
		newRowData[colName] = val
	}

	var rowSeries []series.Series
	for _, colName := range g.df.Names() {
		val := newRowData[colName]

		expectedType := g.schema[colName]

		// Explicit type check to prevent gota from silently converting types.
		if val != nil {
			vType := reflect.TypeOf(val)
			if typeMap[vType.Kind()] != expectedType {
				return fmt.Errorf("type mismatch for column %q: expected %s, got %s", colName, expectedType, vType.Kind())
			}
		}

		currentType := toGotaType(expectedType)

		s := series.New(val, currentType, colName)
		if err := s.Error(); err != nil {
			return fmt.Errorf("series creation for column %q: %w", colName, err)
		}
		rowSeries = append(rowSeries, s)
	}

	rowDF := gotadf.New(rowSeries...)
	newDf := g.df.RBind(rowDF) // row bind
	if err := newDf.Error(); err != nil {
		return fmt.Errorf("row binding dataframe: %w", err)
	}

	g.df = &newDf
	return nil
}

func (g *gotaDataFrame) GetRows() []Row {
	maps := g.df.Maps()
	rows := make([]Row, len(maps))
	for i, m := range maps {
		rows[i] = simpleRow(m)
	}
	return rows
}

func (g *gotaDataFrame) GetRow(index int) (Row, error) {
	if index < 0 || index >= g.df.Nrow() {
		return nil, fmt.Errorf("index out of range")
	}
	maps := g.df.Maps()
	return simpleRow(maps[index]), nil
}

func (g *gotaDataFrame) IterateRows(callback func(row Row)) {
	for i := range g.df.Nrow() {
		row, _ := g.GetRow(i)
		callback(row)
	}
}

func (g *gotaDataFrame) GetColumns() []string {
	return g.df.Names()
}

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
	return g.df.Elem(rowIndex, colIdx).Val(), nil
}

func (g *gotaDataFrame) DropColumn(columnName string) {
	// Check for existence first, as the underlying gota.Drop panics if the
	// column does not exist. This makes our implementation safer and
	// idempotent.
	colExists := false
	for _, name := range g.df.Names() {
		if name == columnName {
			colExists = true
			break
		}
	}
	if !colExists {
		return
	}
	newDf := g.df.Drop(columnName)
	g.df = &newDf
	delete(g.schema, columnName)
}

// toGotaType converts our public DataType to the internal gota series.Type.
func toGotaType(dataType DataType) series.Type {
	switch dataType {
	case Integer:
		return series.Int
	case Float:
		return series.Float
	case Boolean:
		return series.Bool
	default:
		return series.String
	}
}

// simpleRow represents a single row in a table.
type simpleRow map[string]any

// NewRowFromMap creates a Row from a map.
// The key of the map is the column name.
func NewRowFromMap(r map[string]any) Row {
	return simpleRow(r)
}

// GetColumns returns the column names of the simpleRow.
func (row simpleRow) GetColumns() []string {
	cols := make([]string, 0, len(row))
	for col := range row {
		cols = append(cols, col)
	}
	return cols
}

// GetValue retrieves a value from a Row by column name.
func (row simpleRow) GetValue(columnName string) (any, error) {
	value, ok := row[columnName]
	if !ok {
		return nil, fmt.Errorf("column '%s' not found in row", columnName)
	}
	return value, nil
}
