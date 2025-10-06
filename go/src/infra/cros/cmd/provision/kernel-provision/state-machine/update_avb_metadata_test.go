// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package statemachine

import (
	"bytes"
	"os"
	"testing"

	"go.chromium.org/infra/cros/cmd/provision/kernel-provision/service"
)

func TestWriteKernelSubkeyFile(t *testing.T) {
	tempDir, err := os.MkdirTemp("", "test-")
	if err != nil {
		t.Fatalf("failed to create temp dir: %v", err)
	}
	defer os.RemoveAll(tempDir)

	s := &UpdateAVBMetadataState{
		service: &service.KernelProvisionService{
			TempDir: tempDir,
		},
	}

	f, err := s.writeKernelSubkeyFile()
	if err != nil {
		t.Fatalf("writeKernelSubkeyFile() failed: %v", err)
	}
	// The file is already closed by writeKernelSubkeyFile, but we can still use its name.
	fileName := f.Name()
	defer os.Remove(fileName)

	// Validate that the file was well-written.
	info, err := os.Stat(fileName)
	if err != nil {
		t.Fatalf("os.Stat(%q) failed: %v", fileName, err)
	}
	if info.Size() == 0 {
		t.Errorf("file size is 0, want > 0")
	}
	if int64(len(kernelSubkeyContents)) != info.Size() {
		t.Errorf("file size is %d, want %d", info.Size(), len(kernelSubkeyContents))
	}

	// Validate the file contents.
	contents, err := os.ReadFile(fileName)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) failed: %v", fileName, err)
	}
	if !bytes.Equal(contents, kernelSubkeyContents) {
		t.Errorf("file contents do not match embedded key")
	}
}
