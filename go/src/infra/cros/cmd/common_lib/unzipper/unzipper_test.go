// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package unzipper

import (
	"archive/zip"
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"reflect"
	"testing"
	"time"
)

// createTestZip creates a zip archive in memory for testing purposes.
// It includes one uncompressed file ("file1.txt") and one compressed file ("file2.txt").
func createTestZip(t *testing.T) []byte {
	t.Helper()
	buf := new(bytes.Buffer)
	zw := zip.NewWriter(buf)

	// Uncompressed file
	f1, err := zw.Create("file1.txt")
	if err != nil {
		t.Fatalf("failed to create file1.txt in zip: %v", err)
	}
	_, err = f1.Write([]byte("this is file 1"))
	if err != nil {
		t.Fatalf("failed to write to file1.txt in zip: %v", err)
	}

	// Compressed file
	f2, err := zw.CreateHeader(&zip.FileHeader{
		Name:   "file2.txt",
		Method: zip.Deflate,
	})
	if err != nil {
		t.Fatalf("failed to create file2.txt in zip: %v", err)
	}
	_, err = f2.Write([]byte("this is file 2, which is compressed"))
	if err != nil {
		t.Fatalf("failed to write to file2.txt in zip: %v", err)
	}

	if err := zw.Close(); err != nil {
		t.Fatalf("failed to close zip writer: %v", err)
	}

	return buf.Bytes()
}

// setupTestServer creates an httptest.Server that serves the provided zip data.
// This server supports HTTP Range requests, which is crucial for testing the unzipper.
func setupTestServer(t *testing.T, zipData []byte) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		http.ServeContent(w, r, "test.zip", time.Time{}, bytes.NewReader(zipData))
	}))
}

func TestHTTPDownloader_DownloadRange(t *testing.T) {
	zipData := createTestZip(t)
	server := setupTestServer(t, zipData)
	defer server.Close()

	downloader := &HTTPDownloader{Client: server.Client()}

	start := int64(10)
	numBytes := 20
	reader, err := downloader.DownloadRange(server.URL, start, numBytes)
	if err != nil {
		t.Fatalf("DownloadRange failed: %v", err)
	}

	gotBytes, err := io.ReadAll(reader)
	if err != nil {
		t.Fatalf("failed to read downloaded content: %v", err)
	}

	if len(gotBytes) != numBytes {
		t.Errorf("expected to download %d bytes, but got %d", numBytes, len(gotBytes))
	}

	expectedBytes := zipData[start : start+int64(numBytes)]
	if !bytes.Equal(gotBytes, expectedBytes) {
		t.Error("downloaded content does not match expected content")
	}
}

func TestUnzipper_GetCentralDirectory(t *testing.T) {
	zipData := createTestZip(t)
	server := setupTestServer(t, zipData)
	defer server.Close()

	downloader := &HTTPDownloader{Client: server.Client()}
	unzipper := NewUnzipper(downloader.DownloadRange)
	size := int64(len(zipData))

	cd, err := unzipper.GetCentralDirectory(server.URL, size)
	if err != nil {
		t.Fatalf("GetCentralDirectory failed: %v", err)
	}

	if _, ok := cd["file1.txt"]; !ok {
		t.Error("expected to find 'file1.txt' in central directory")
	}
	if _, ok := cd["file2.txt"]; !ok {
		t.Error("expected to find 'file2.txt' in central directory")
	}

	// Test that the central directory is cached.
	cd2, err := unzipper.GetCentralDirectory(server.URL, size)
	if err != nil {
		t.Fatalf("second call to GetCentralDirectory failed: %v", err)
	}

	if reflect.ValueOf(cd).Pointer() != reflect.ValueOf(cd2).Pointer() {
		t.Error("expected the same map instance from cache, but got a different one")
	}
}

func TestUnzipper_GetFile(t *testing.T) {
	zipData := createTestZip(t)
	server := setupTestServer(t, zipData)
	defer server.Close()

	downloader := &HTTPDownloader{Client: server.Client()}
	unzipper := NewUnzipper(downloader.DownloadRange)
	size := int64(len(zipData))

	t.Run("uncompressed file", func(t *testing.T) {
		var dest bytes.Buffer
		err := unzipper.GetFile(server.URL, &dest, "file1.txt", size)
		if err != nil {
			t.Fatalf("GetFile failed for uncompressed file: %v", err)
		}
		expected := "this is file 1"
		if dest.String() != expected {
			t.Errorf("unexpected content for uncompressed file: got %q, want %q", dest.String(), expected)
		}
	})

	t.Run("compressed file", func(t *testing.T) {
		var dest bytes.Buffer
		err := unzipper.GetFile(server.URL, &dest, "file2.txt", size)
		if err != nil {
			t.Fatalf("GetFile failed for compressed file: %v", err)
		}
		expected := "this is file 2, which is compressed"
		if dest.String() != expected {
			t.Errorf("unexpected content for compressed file: got %q, want %q", dest.String(), expected)
		}
	})

	t.Run("non-existent file", func(t *testing.T) {
		var dest bytes.Buffer
		err := unzipper.GetFile(server.URL, &dest, "nonexistent.txt", size)
		if err == nil {
			t.Error("expected an error when getting a non-existent file, but got nil")
		}
	})
}

func TestHttpReaderAt_ReadAt(t *testing.T) {
	content := make([]byte, 5*1024*1024)
	for i := range content {
		content[i] = byte(i % 256)
	}

	server := setupTestServer(t, content)
	defer server.Close()

	readerAt := &httpReaderAt{
		url:    server.URL,
		client: server.Client(),
		size:   int64(len(content)),
	}

	t.Run("direct read", func(t *testing.T) {
		readerAt.processingCentralDirectory = false

		p := make([]byte, 100)
		n, err := readerAt.ReadAt(p, 10)
		if err != nil {
			t.Fatalf("ReadAt (direct) failed: %v", err)
		}
		if n != 100 {
			t.Errorf("ReadAt (direct): expected to read 100 bytes, got %d", n)
		}
		if !bytes.Equal(p, content[10:110]) {
			t.Error("ReadAt (direct): content mismatch")
		}
	})

	t.Run("buffered read", func(t *testing.T) {
		readerAt.processingCentralDirectory = true
		defer func() { readerAt.processingCentralDirectory = false }()

		// First read, should populate the buffer
		p1 := make([]byte, 512)
		n, err := readerAt.ReadAt(p1, 1024)
		if err != nil {
			t.Fatalf("ReadAt (buffered, 1) failed: %v", err)
		}
		if n != 512 {
			t.Errorf("ReadAt (buffered, 1): expected to read 512 bytes, got %d", n)
		}
		if !bytes.Equal(p1, content[1024:1024+512]) {
			t.Error("ReadAt (buffered, 1): content mismatch")
		}

		// Second read, should be served from the buffer
		p2 := make([]byte, 256)
		n, err = readerAt.ReadAt(p2, 1024+512)
		if err != nil {
			t.Fatalf("ReadAt (buffered, 2) failed: %v", err)
		}
		if n != 256 {
			t.Errorf("ReadAt (buffered, 2): expected to read 256 bytes, got %d", n)
		}
		if !bytes.Equal(p2, content[1024+512:1024+512+256]) {
			t.Error("ReadAt (buffered, 2): content mismatch")
		}

		// Third read, should trigger a new download
		offset := readerAt.end + 1
		p3 := make([]byte, 128)
		n, err = readerAt.ReadAt(p3, offset)
		if err != nil {
			t.Fatalf("ReadAt (buffered, 3) failed: %v", err)
		}
		if n != 128 {
			t.Errorf("ReadAt (buffered, 3): expected to read 128 bytes, got %d", n)
		}
		if !bytes.Equal(p3, content[offset:offset+128]) {
			t.Error("ReadAt (buffered, 3): content mismatch")
		}
	})
}
