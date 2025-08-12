// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"io"
	"log"
	"os"
	"path/filepath"

	"go.chromium.org/luci/common/errors"
)

// createLogFile creates a file and its parent directory for logging purpose.
func createLogFile(lodDir string) (*os.File, error) {
	// if err := os.MkdirAll(lodDir, 0755); err != nil {
	// 	return nil, errors.Fmt("failed to create directory %v: %w", lodDir, err)
	// }

	logFullPathName := filepath.Join(lodDir, "log.txt")

	// Log the full output of the command to disk.
	logFile, err := os.Create(logFullPathName)
	if err != nil {
		return nil, errors.Fmt("failed to create file %v: %w", lodDir, err)
	}
	return logFile, nil
}

// newLogger creates a logger. Using go default logger for now.
func newLogger(logFile *os.File) *log.Logger {
	mw := io.MultiWriter(logFile, os.Stderr)
	return log.New(mw, "", log.LstdFlags|log.LUTC)
}
