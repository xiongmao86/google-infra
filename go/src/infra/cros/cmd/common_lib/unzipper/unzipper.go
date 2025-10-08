// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
//
// Package unzipper provides functionality to read zip file metadata and extract
// individual files by downloading only required byte ranges of the zip archive.
// It is optimized to read the central directory in a single HTTP request
// after reading the EOCD record from the end of the file.
package unzipper

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"errors"
	"fmt"
	"io"
	"net/http"
	"sync"
)

const bufferSize = 2 * 1024 * 1024 // 2MB

// RangedDownloader defines a function that can download a byte range [start, start+numBytes-1].
// It should return an io.ReadSeeker containing the downloaded bytes.
type RangedDownloader func(url string, start int64, numBytes int) (io.ReadSeeker, error)

// HTTPDownloader provides a RangedDownloader implementation using HTTP Range requests.
type HTTPDownloader struct {
	Client *http.Client
}

func getPartialContent(url string, client *http.Client, off int64, len int, p []byte) (int, error) {
	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return 0, err
	}
	rangeHeader := fmt.Sprintf("bytes=%d-%d", off, off+int64(len)-1)
	req.Header.Set("Range", rangeHeader)
	resp, err := client.Do(req)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusPartialContent && resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	return io.ReadFull(resp.Body, p[:len])
}

// DownloadRange performs a ranged HTTP download.
func (d *HTTPDownloader) DownloadRange(url string, start int64, numBytes int) (io.ReadSeeker, error) {
	body := make([]byte, numBytes)
	_, err := getPartialContent(url, d.Client, start, numBytes, body)

	if err != nil {
		return nil, err
	}
	return bytes.NewReader(body), nil
}

// httpReaderAt implements the io.ReaderAt interface for a remote file over HTTP.
type httpReaderAt struct {
	url    string
	client *http.Client
	size   int64

	mu                         sync.Mutex
	processingCentralDirectory bool
	buffer                     []byte // Buffer for reading the file.
	start                      int64  // Start offset of buffer in remote file.
	end                        int64  // End offset of buffer in remote file.
}

func (h *httpReaderAt) getPartialContent(off int64, len int, p []byte) (int, error) {
	return getPartialContent(h.url, h.client, off, len, p)
}

// ReadAt reads len(p) bytes into p starting at offset off in the remote file.
func (h *httpReaderAt) ReadAt(p []byte, off int64) (n int, err error) {
	if !h.processingCentralDirectory {
		return h.getPartialContent(off, len(p), p)
	}

	h.mu.Lock()
	defer h.mu.Unlock()

	// If request is larger than buffer size, perform direct read.
	if len(p) > bufferSize {
		return h.getPartialContent(off, len(p), p)
	}

	// If buffer doesn't contain desired range, fetch it.
	if h.buffer == nil || off < h.start || off+int64(len(p)) > h.end {
		if h.buffer == nil {
			h.buffer = make([]byte, bufferSize)
		}
		h.start = off
		readLen := int64(bufferSize)
		if h.start+readLen > h.size {
			readLen = h.size - h.start
		}
		h.end = h.start + readLen

		_, err := h.getPartialContent(h.start, int(readLen), h.buffer)
		if err != nil {
			h.start, h.end = 0, 0 // Invalidate buffer on error
			return 0, err
		}
	}

	n = copy(p, h.buffer[off-h.start:off-h.start+int64(len(p))])
	return n, nil
}

// Unzipper allows reading zip metadata and extracting files by downloading
// only necessary byte ranges.
type Unzipper struct {
	downloader RangedDownloader
	// centralDirectories is a map of url -> map of filename -> zip.File.
	centralDirectories map[string]map[string]*zip.File
	mu                 sync.Mutex // to protect centralDirectories
}

// NewUnzipper creates a new Unzipper instance.
func NewUnzipper(downloader RangedDownloader) *Unzipper {
	return &Unzipper{
		downloader:         downloader,
		centralDirectories: make(map[string]map[string]*zip.File),
	}
}

// GetCentralDirectory reads zip metadata and returns a map of filenames to their
// central directory headers. It fetches the EOCD and central directory
// with minimal HTTP requests.
func (u *Unzipper) GetCentralDirectory(url string, size int64) (map[string]*zip.File, error) {
	if size <= 0 {
		return nil, errors.New("invalid size")
	}

	u.mu.Lock()
	cd, ok := u.centralDirectories[url]
	u.mu.Unlock()
	if ok {
		return cd, nil
	}

	readerAt := &httpReaderAt{
		url:    url,
		client: &http.Client{},
		size:   size,
	}
	readerAt.processingCentralDirectory = true
	defer func() {
		readerAt.processingCentralDirectory = false
	}()

	zipReader, err := zip.NewReader(readerAt, size)
	if err != nil {
		return nil, fmt.Errorf("failed to create zip reader: %w", err)
	}

	cd = make(map[string]*zip.File)
	for _, f := range zipReader.File {
		cd[f.Name] = f
	}

	u.mu.Lock()
	// Check if another goroutine populated the cache while we were downloading.
	if existingCd, ok := u.centralDirectories[url]; ok {
		u.mu.Unlock()
		return existingCd, nil
	}
	u.centralDirectories[url] = cd
	u.mu.Unlock()
	return cd, nil
}

// GetFile downloads and decompresses a specific file from the zip archive and writes it to dest.
func (u *Unzipper) GetFile(artifact string, dest io.Writer, zipEntry string, cd_size int64) error {
	cd, err := u.GetCentralDirectory(artifact, cd_size)
	if err != nil {
		return err
	}

	zipFile, ok := cd[zipEntry]
	if !ok {
		return fmt.Errorf("file %q not found in zip archive", zipEntry)
	}

	// Download file in 1 HTTP request.
	// Do not use zipFile.Open() because it would try to read file data by chunks and would require
	// a lot more HTTP requests.
	dataOffset, err := zipFile.DataOffset()
	if err != nil {
		return fmt.Errorf("failed to get file data offset for %q: %w", zipEntry, err)
	}

	// Download file data.
	dataReader, err := u.downloader(artifact, dataOffset, int(zipFile.CompressedSize64))
	if err != nil {
		return fmt.Errorf("failed to download file data for %q: %w", zipEntry, err)
	}

	switch zipFile.Method {
	case zip.Store:
		_, err = io.CopyN(dest, dataReader, int64(zipFile.CompressedSize64))
		return err
	case zip.Deflate:
		flateReader := flate.NewReader(dataReader)
		defer flateReader.Close()
		_, err = io.Copy(dest, flateReader)
		return err
	default:
		return fmt.Errorf("unsupported compression method: %d", zipFile.Method)
	}
}
