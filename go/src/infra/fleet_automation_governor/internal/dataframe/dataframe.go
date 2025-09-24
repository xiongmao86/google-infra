// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package dataframe provides a data structure and methods for representing
// and manipulating tabular data.
package dataframe

import (
	"fmt"
	"reflect"
	"sort"

	"github.com/go-gota/gota/dataframe"
	"github.com/go-gota/gota/series"
)

// DataType is an enum representing the abstract data types for a DataFrame column.
type DataType string

const (
	String  DataType = "string"
	Integer DataType = "integer"
	Float   DataType = "float"
	Boolean DataType = "boolean"
)

// Schema defines the structure of a DataFrame, mapping column names to their data types.
type Schema map[string]DataType

// DataFrame represents a table of data.
type DataFrame interface {
	AddRow(row Row) error
	GetRows() []Row
	GetRow(index int) (Row, error)
	IterateRows(callback func(row Row))
	GetColumns() []string
	DropColumn(columnName string)
	GetValue(rowIndex int, columnName string) (any, error)
	Nrow() int
	Schema() Schema
}

// Row represents a single row of data.
type Row interface {
	GetValue(columnName string) (any, error)
	GetColumns() []string
}

// gotaDataFrame is the implementation of DataFrame using gota.
type gotaDataFrame struct {
	df     *dataframe.DataFrame
	schema Schema
}

// gotaRow is the implementation of Row.
type gotaRow struct {
	data map[string]any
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

// NewFlatTable creates a new DataFrame with a defined schema.
// Note: dataframe.New with nil series creates a 1-row NA table.
// The Subset call is a necessary step to create a truly empty DataFrame
// while preserving the schema.
func NewFlatTable(schema Schema) DataFrame {
	var gotaSeries []series.Series
	columns := make([]string, 0, len(schema))
	for colName := range schema {
		columns = append(columns, colName)
	}
	sort.Strings(columns)

	for _, colName := range columns {
		dataType := schema[colName]
		s := series.New(nil, toGotaType(dataType), colName)
		gotaSeries = append(gotaSeries, s)
	}
	df := dataframe.New(gotaSeries...)
	emptyDf := df.Subset([]int{}) // Create an empty dataframe with the same schema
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

// AddRow adds a new row to the DataFrame.
func (g *gotaDataFrame) AddRow(row Row) error {
	newRowData := make(map[string]any)
	for _, colName := range g.GetColumns() {
		// If the row is missing a column defined in the dataframe, treat it as nil.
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
			typeOK := false
			switch expectedType {
			case Integer:
				if vType.Kind() == reflect.Int {
					typeOK = true
				}
			case Float:
				if vType.Kind() == reflect.Float64 || vType.Kind() == reflect.Float32 {
					typeOK = true
				}
			case Boolean:
				if vType.Kind() == reflect.Bool {
					typeOK = true
				}
			case String:
				if vType.Kind() == reflect.String {
					typeOK = true
				}
			}
			if !typeOK {
				return fmt.Errorf("type mismatch for column %q: expected %s, got %s", colName, expectedType, vType.Kind())
			}
		}

		currentType := toGotaType(expectedType)

		s := series.New(val, currentType, colName)
		if s.Error() != nil {
			return s.Error()
		}
		rowSeries = append(rowSeries, s)
	}

	rowDF := dataframe.New(rowSeries...)
	newDf := g.df.RBind(rowDF)
	if newDf.Error() != nil {
		return newDf.Error()
	}

	g.df = &newDf
	return nil
}

func (g *gotaDataFrame) GetRows() []Row {
	maps := g.df.Maps()
	rows := make([]Row, len(maps))
	for i, m := range maps {
		rows[i] = &gotaRow{data: m}
	}
	return rows
}

func (g *gotaDataFrame) GetRow(index int) (Row, error) {
	if index < 0 || index >= g.df.Nrow() {
		return nil, fmt.Errorf("index out of range")
	}
	maps := g.df.Maps()
	return &gotaRow{data: maps[index]}, nil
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

// NewRowFromMap creates a Row from a map.
func NewRowFromMap(r map[string]any) Row {
	return &gotaRow{data: r}
}

func (r *gotaRow) GetValue(columnName string) (any, error) {
	val, ok := r.data[columnName]
	if !ok {
		return nil, fmt.Errorf("column '%s' not found in row", columnName)
	}
	return val, nil
}

func (r *gotaRow) GetColumns() []string {
	columns := make([]string, 0, len(r.data))
	for k := range r.data {
		columns = append(columns, k)
	}
	sort.Strings(columns)
	return columns
}
