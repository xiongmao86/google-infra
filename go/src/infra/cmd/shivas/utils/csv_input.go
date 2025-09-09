// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package utils

import (
	"encoding/csv"
	"fmt"
	"os"
	"strings"

	"go.chromium.org/luci/common/errors"
)

// IsCSVFile return true if its a csv file
func IsCSVFile(filename string) bool {
	return strings.Contains(filename, ".csv")
}

// ParseMCSVFile parse a mcsv file and return the records as 2D string slice
func ParseMCSVFile(specsFile string) ([][]string, error) {
	rawText, err := os.ReadFile(specsFile)
	if err != nil {
		return nil, err
	}
	text := string(rawText)
	if text == "" {
		return nil, errors.New("mcsv file cannot be empty")
	}
	reader := strings.NewReader(text)
	csvReader := csv.NewReader(reader)
	ret, err := csvReader.ReadAll()
	if err != nil {
		return ret, err
	}
	for i := range ret {
		for j := range ret[i] {
			ret[i][j] = strings.TrimSpace(ret[i][j])
		}
	}
	return ret, nil
}

// MapHeaders returns a map of each header to its column index in the input csv file.
// The expected and actual headers must have a 1:1 relationship
func MapHeaders(expected []string, actual []string) (map[string]int, error) {
	m := make(map[string]int)
	for _, k := range expected {
		m[k] = -1
	}
	for i, k := range actual {
		if _, ok := m[k]; !ok {
			return nil, errors.Fmt("Unexpected header %s", k)
		}
		m[k] = i
	}
	for k, v := range m {
		if v == -1 {
			return nil, errors.Fmt("Header %s was not specified", k)
		}
	}
	return m, nil
}

// ValidateStringArrayIntersection validates if 2 strings slice are same without ordering
func ValidateStringArrayIntersection(expected []string, actual []string) error {
	m := make(map[string]struct{})
	for _, v := range expected {
		m[v] = struct{}{}
	}
	for i, v := range actual {
		if _, ok := m[v]; !ok {
			return errors.Fmt("Found unexpected/duplicate value %s in position %d", v, i)
		}
		delete(m, v)
	}
	missingHeaders := make([]string, 0)
	for k := range m {
		missingHeaders = append(missingHeaders, k)
	}
	if len(missingHeaders) > 0 {
		return errors.Fmt("Missing values in input: %v", missingHeaders)
	}
	return nil
}

// ValidateSameStringArray validates if 2 strings slice are same
func ValidateSameStringArray(expected []string, actual []string) error {
	if len(expected) != len(actual) {
		return errors.New("length mismatch")
	}
	for i, e := range expected {
		a := actual[i]
		if e != a {
			return fmt.Errorf("item mismatch at position (%d) expected (%s) got (%s)", i, e, a)
		}
	}
	return nil
}
