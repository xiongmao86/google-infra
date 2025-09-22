// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queryutils

import (
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
)

func TestToPostgresArrayString(t *testing.T) {
	ftt.Run("testToPostgresArrayString", t, func(t *ftt.Test) {
		t.Run("No value", func(t *ftt.Test) {
			res := ToPostgresArrayString([]string{})
			assert.Loosely(t, res, should.Equal("{}"))
		})
		t.Run("One value", func(t *ftt.Test) {
			res := ToPostgresArrayString([]string{"acs:beto"})
			assert.Loosely(t, res, should.Equal("{\"acs:beto\"}"))
		})
		t.Run("Two values", func(t *ftt.Test) {
			res := ToPostgresArrayString([]string{"acs:beto", "second_value"})
			assert.Loosely(t, res, should.Equal("{\"acs:beto\", \"second_value\"}"))
		})
		t.Run("Value with double quote", func(t *ftt.Test) {
			res := ToPostgresArrayString([]string{"value\"with\"quote"})
			assert.Loosely(t, res, should.Equal("{\"value\\\"with\\\"quote\"}"))
		})
		t.Run("Value with comma", func(t *ftt.Test) {
			res := ToPostgresArrayString([]string{"value,with,comma"})
			assert.Loosely(t, res, should.Equal("{\"value,with,comma\"}"))
		})
	})
}
