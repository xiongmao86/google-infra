// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package queryutils

import "strings"

func ToPostgresArrayString(values []string) string {
	return "{" + strings.Join(values, ", ") + "}"
}
