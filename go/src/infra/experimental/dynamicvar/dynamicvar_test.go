// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dynamicvar

import (
	"context"
	"testing"
)

func TestSet(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	res, err := Get(ctx, "a")
	if res != nil {
		t.Error("bad result")
	}
	if err == nil {
		t.Error("error unexpectedly nil")
	}

	ctx = Set(ctx, "a", 7)
	
	res, err = Get(ctx, "a")
	if res.(int) != 7 {
		t.Error("bad result")
	}
	if err != nil {
		t.Error("error unexpectedly nil")
	}
}
