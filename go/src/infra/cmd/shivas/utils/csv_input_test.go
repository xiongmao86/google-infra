// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"os"
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestIsCSVFile(t *testing.T) {
	t.Parallel()
	ftt.Run("TestIsCSVFile", t, func(t *ftt.Test) {
		t.Run("empty string", func(t *ftt.Test) {
			got := IsCSVFile("")
			assert.That(t, got, should.Equal(false))
		})
		t.Run("csv file", func(t *ftt.Test) {
			got := IsCSVFile("test.csv")
			assert.That(t, got, should.Equal(true))
		})
		t.Run("not csv file", func(t *ftt.Test) {
			got := IsCSVFile("test.txt")
			assert.That(t, got, should.Equal(false))
		})
	})
}

func TestParseMCSVFile(t *testing.T) {
	t.Parallel()
	ftt.Run("TestParseMCSVFile", t, func(t *ftt.Test) {
		t.Run("Valid MCSV file", func(t *ftt.Test) {
			content := []byte("header1,header2\nvalue1,value2\n")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			records, err := ParseMCSVFile(tmpfile.Name())
			assert.NoErr(t, err)
			expected := [][]string{
				{"header1", "header2"},
				{"value1", "value2"},
			}
			assert.Loosely(t, records, should.Match(expected))
		})
		t.Run("Non-existent file", func(t *ftt.Test) {
			_, err := ParseMCSVFile("non-existent-file.csv")
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Empty file", func(t *ftt.Test) {
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			err = tmpfile.Close()
			assert.NoErr(t, err)

			_, err = ParseMCSVFile(tmpfile.Name())
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("File with only header", func(t *ftt.Test) {
			content := []byte("header1,header2\n")
			tmpfile, err := os.CreateTemp("", "test*.csv")
			assert.NoErr(t, err)
			defer os.Remove(tmpfile.Name())
			_, err = tmpfile.Write(content)
			assert.NoErr(t, err)
			err = tmpfile.Close()
			assert.NoErr(t, err)

			records, err := ParseMCSVFile(tmpfile.Name())
			assert.NoErr(t, err)
			expected := [][]string{
				{"header1", "header2"},
			}
			assert.Loosely(t, records, should.Match(expected))
		})
	})
}

func TestMapHeaders(t *testing.T) {
	t.Parallel()
	ftt.Run("TestMapHeaders", t, func(t *ftt.Test) {
		t.Run("Headers match", func(t *ftt.Test) {
			expected := []string{"h1", "h2"}
			actual := []string{"h2", "h1"}
			m, err := MapHeaders(expected, actual)
			assert.NoErr(t, err)
			assert.Loosely(t, m, should.Match(map[string]int{"h1": 1, "h2": 0}))
		})
		t.Run("Unexpected header", func(t *ftt.Test) {
			expected := []string{"h1", "h2"}
			actual := []string{"h1", "h2", "h3"}
			_, err := MapHeaders(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Missing header", func(t *ftt.Test) {
			expected := []string{"h1", "h2", "h3"}
			actual := []string{"h1", "h2"}
			_, err := MapHeaders(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Headers mismatch", func(t *ftt.Test) {
			expected := []string{"h1", "h4"}
			actual := []string{"h1", "h2", "h3"}
			_, err := MapHeaders(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestValidateStringArrayIntersection(t *testing.T) {
	t.Parallel()
	ftt.Run("TestValidateStringArrayIntersection", t, func(t *ftt.Test) {
		t.Run("Slices are the same", func(t *ftt.Test) {
			expected := []string{"a", "b", "c"}
			actual := []string{"a", "b", "c"}
			err := ValidateStringArrayIntersection(expected, actual)
			assert.NoErr(t, err)
		})
		t.Run("Slices have same elements but different order", func(t *ftt.Test) {
			expected := []string{"a", "b", "c"}
			actual := []string{"c", "a", "b"}
			err := ValidateStringArrayIntersection(expected, actual)
			assert.NoErr(t, err)
		})
		t.Run("Actual slice has unexpected values", func(t *ftt.Test) {
			expected := []string{"a", "b"}
			actual := []string{"a", "b", "c"}
			err := ValidateStringArrayIntersection(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Actual slice has duplicate values", func(t *ftt.Test) {
			expected := []string{"a", "b", "c"}
			actual := []string{"a", "b", "b"}
			err := ValidateStringArrayIntersection(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Actual slice is missing values", func(t *ftt.Test) {
			expected := []string{"a", "b", "c"}
			actual := []string{"a", "b"}
			err := ValidateStringArrayIntersection(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}

func TestValidateSameStringArray(t *testing.T) {
	t.Parallel()
	ftt.Run("TestValidateSameStringArray", t, func(t *ftt.Test) {
		t.Run("Slices are the same", func(t *ftt.Test) {
			expected := []string{"a", "b", "c"}
			actual := []string{"a", "b", "c"}
			err := ValidateSameStringArray(expected, actual)
			assert.NoErr(t, err)
		})
		t.Run("Slices have different lengths", func(t *ftt.Test) {
			expected := []string{"a", "b"}
			actual := []string{"a", "b", "c"}
			err := ValidateSameStringArray(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
		t.Run("Slices have same length but different content", func(t *ftt.Test) {
			expected := []string{"a", "b", "c"}
			actual := []string{"a", "d", "c"}
			err := ValidateSameStringArray(expected, actual)
			assert.Loosely(t, err, should.NotBeNil)
		})
	})
}
