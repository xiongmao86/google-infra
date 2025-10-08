// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package androidapi

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"sync"

	"golang.org/x/oauth2/google"
	"google.golang.org/api/option"

	buildpb "go.chromium.org/infra/third_party/gapic_clients/google.golang.org/genproto/googleapis/android/ci/build/v4"
	build "go.chromium.org/infra/third_party/gapic_clients/google.golang.org/google/android/ci/build/v4"

	"go.chromium.org/infra/cros/cmd/common_lib/unzipper"
)

// ArtifactsDownloader encapsulates functions for downloading Android Mobly artifacts.
type ArtifactsDownloader struct {
	buildClient *build.BuildArtifactClient
	httpClient  *http.Client
	ctx         context.Context
}

// NewArtifactsDownloader creates a new ArtifactsDownloader.
func NewArtifactsDownloader(ctx context.Context) (*ArtifactsDownloader, error) {
	credentials, err := google.FindDefaultCredentials(ctx, build.DefaultAuthScopes()...)
	if err != nil {
		return nil, fmt.Errorf("failed to find default credentials: %w", err)
	}
	buildClient, err := build.NewBuildArtifactClient(ctx, option.WithCredentials(credentials))
	if err != nil {
		return nil, fmt.Errorf("failed to create client: %w", err)
	}
	return &ArtifactsDownloader{
		buildClient: buildClient,
		httpClient:  &http.Client{},
		ctx:         ctx,
	}, nil
}

// Close closes the downloader's resources.
func (d *ArtifactsDownloader) Close() {
	d.buildClient.Close()
}

// DownloadArtifacts downloads artifacts for a given build.
// Artifacts is a map of artifact name -> entry points.
// Entry points are used to determine which files to download from the zip.
// If the entry point is a directory, all files under that directory will be downloaded.
func (d *ArtifactsDownloader) DownloadArtifacts(buildID, target, attemptID string, artifacts map[string]map[string]struct{}, downloadDir string) error {
	for artifactName, entryPoints := range artifacts {
		err := d.getArtifactAndFetch(buildID, target, attemptID, artifactName, entryPoints, downloadDir)
		if err != nil {
			// Return first error
			return fmt.Errorf("failed for %s: %w", artifactName, err)
		}
	}
	return nil
}

func (d *ArtifactsDownloader) getArtifactAndFetch(buildID, target, attemptID, artifactName string, entryPoints map[string]struct{}, downloadDir string) error {
	metadataRequest := &buildpb.GetBuildArtifactRequest{
		BuildId:           &buildID,
		Target:            &target,
		BuildAttemptId:    &attemptID,
		BuildArtifactName: &artifactName,
	}
	fmt.Printf("Attempting to call BuildArtifactService.GetMetadata with request: : %v\n", metadataRequest)
	metadataResponse, err := d.buildClient.Get(d.ctx, metadataRequest)
	if err != nil {
		return fmt.Errorf("failed to get metadata: %w", err)
	}

	request := &buildpb.GetDownloadUrlRequest{
		BuildId:           &buildID,
		Target:            &target,
		BuildAttemptId:    &attemptID,
		BuildArtifactName: &artifactName,
	}
	response, err := d.buildClient.GetDownloadUrl(d.ctx, request)
	if err != nil {
		return fmt.Errorf("failed to get download url: %w", err)
	}

	return d.fetchArtifact(*response.SignedUrl, downloadDir, *metadataResponse.BuildArtifactMetadata.Size, entryPoints)
}

func (d *ArtifactsDownloader) fetchArtifact(url, downloadDir string, totalSize int64, entryPoints map[string]struct{}) error {
	httpDownloader := &unzipper.HTTPDownloader{Client: d.httpClient}
	uz := unzipper.NewUnzipper(httpDownloader.DownloadRange)

	zipFileMap, err := uz.GetCentralDirectory(url, totalSize)
	if err != nil {
		return fmt.Errorf("failed to get central directory: %w", err)
	}

	var includeFiles []string
	for name := range zipFileMap {
		if strings.HasSuffix(name, "/") {
			continue
		}
		for entryPoint := range entryPoints {
			if strings.HasPrefix(name, entryPoint) {
				includeFiles = append(includeFiles, name)
				break
			}
		}
	}

	var wg sync.WaitGroup
	errChan := make(chan error, len(includeFiles))

	for _, fileToExtract := range includeFiles {
		wg.Add(1)
		go func(fileToExtract string) {
			defer wg.Done()
			if err := d.extractFile(uz, url, downloadDir, fileToExtract, totalSize); err != nil {
				errChan <- err
			}
		}(fileToExtract)
	}

	wg.Wait()
	close(errChan)

	var errs []error
	for err := range errChan {
		if err != nil {
			errs = append(errs, err)
		}
	}

	return errors.Join(errs...)
}

func (d *ArtifactsDownloader) extractFile(uz *unzipper.Unzipper, url, downloadDir, fileToExtract string, totalSize int64) error {
	destPath := filepath.Join(downloadDir, fileToExtract)
	if strings.Contains(destPath, "..") {
		return fmt.Errorf("invalid file path (directory traversal): %s", fileToExtract)
	}
	if err := os.MkdirAll(filepath.Dir(destPath), os.ModePerm); err != nil {
		return fmt.Errorf("failed to create directory for %s: %w", destPath, err)
	}
	destFile, err := os.Create(destPath)
	if err != nil {
		return fmt.Errorf("failed to create destination file %s: %w", destPath, err)
	}
	defer destFile.Close()

	err = uz.GetFile(url, destFile, fileToExtract, totalSize)
	if err != nil {
		return fmt.Errorf("failed to extract file %s: %w", fileToExtract, err)
	}
	log.Printf("Successfully downloaded: %s", destPath)
	return nil
}

func (d *ArtifactsDownloader) getEntryPointFromConfigFile(configFilePath string) (string, error) {
	return filepath.Dir(configFilePath) + "/", nil
}
