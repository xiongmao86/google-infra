// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package kbqpb

import (
	"testing"

	"cloud.google.com/go/bigquery"
)

// TestFailureIsValueSaver tests that a pointer to a failure implements the ValueSaver interface.
// This test is trivial at runtime but nontrivial at compile time.
func TestFailureIsValueSaver(t *testing.T) {
	t.Parallel()
	var _ bigquery.ValueSaver = &Failure{}
}

// TestFailureSave tests saving a failure. New subtests should be added here for new fields
// to make sure that they are exported correctly.
func TestFailureSave(t *testing.T) {
	t.Parallel()
	t.Run("device_model", func(t *testing.T) {
		m, _, err := (&Failure{Name: "aaaaa", DeviceModel: "hi"}).Save()
		if err != nil {
			t.Errorf("unexpected err: %s", err)
		}
		if m["device_model"] != "hi" {
			t.Errorf("unexpected model: %q", m["device_model"])
		}
	})
	t.Run("device_board", func(t *testing.T) {
		m, _, err := (&Failure{Name: "aaaaa", DeviceBoard: "hi"}).Save()
		if err != nil {
			t.Errorf("unexpected err: %s", err)
		}
		if m["device_board"] != "hi" {
			t.Errorf("unexpected board: %q", m["device_board"])
		}
	})
	t.Run("failure_type", func(t *testing.T) {
		m, _, err := (&Failure{Name: "aaaaa", FailureType: "hi"}).Save()
		if err != nil {
			t.Errorf("unexpected err: %s", err)
		}
		if m["failure_type"] != "hi" {
			t.Errorf("unexpected board: %q", m["failure_type"])
		}
	})
}
