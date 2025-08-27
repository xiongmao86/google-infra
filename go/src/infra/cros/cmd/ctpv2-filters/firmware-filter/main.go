// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io"
	"log"
	"os"
	"regexp"
	"runtime/debug"
	"strconv"
	"strings"
	"time"

	"cloud.google.com/go/bigquery"
	"cloud.google.com/go/storage"
	"google.golang.org/api/iterator"
	"google.golang.org/api/option"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/common/servertemplate"
)

func GenerateFilterExecutor() servertemplate.Filter {
	return &FirmwareSpecs{}
}

// FirmwareSpecs contains the flags necessary for the
// filter to know how to build out the provision request
// and populate the lookup table.
type FirmwareSpecs struct {
	servertemplate.FilterBase

	Ro   string
	Rw   string
	ECRO string
	ECRW string
	// FirmwareBuilds is a map of board -> latest branch build
	FirmwareBuilds map[string]FirmwareBranchBuild
	// ECMilestoneBuilds is a map of board (nissa) -> milestone (123) -> latest build
	ECMilestoneBuilds map[string]map[int]FirmwareBranchBuild
	LatestMilestone   int
	// SAFile is the path to the cloud credentials file.
	SAFile       string
	VersionCache map[string]string
	// TestArgReplacements are user requested test args that need resolved to paths.
	TestArgReplacements map[string]string
	ForceFlash          bool
}

// Specification strings for the Ro, Rw, ECRO, and ECRW specs above.
const (
	// LatestFirmwareBranch pulls the firmware from the latest successful build of the board's firmware branch.
	LatestFirmwareBranch string = "firmwareBoardBranch"
	// OSSource pulls the firmware from the firmware that was build from the ChromeOS source, aka tip-of-tree.
	OSSource string = "cros"
	// ECMilestonePrefix followed by a number, pulls the firmware from the nth newest EC milestone branch.
	ECMilestonePrefix string = "M-"
)

// FirmwareBranchBuild holds information about a specific branch build.
type FirmwareBranchBuild struct {
	Builder         string    `bigquery:"builder"`
	FirmwareByBoard string    `bigquery:"firmware_by_board"`
	ArtifactLink    string    `bigquery:"artifact_link"`
	EndTime         time.Time `bigquery:"end_time"`
}

const saProject = "chromeos-bot"

// TODO(b/434251815): If these files get deleted, then remove this workaround.
var badFirmwareImageArchiveVersions = map[string]bool{
	"11275.322.0":  true,
	"11297.475.0":  true,
	"11343.305.0":  true,
	"11827.325.0":  true,
	"12200.300.0":  true,
	"12422.267.0":  true,
	"12573.454.0":  true,
	"12573.455.0":  true,
	"12574.197.0":  true,
	"12672.605.0":  true,
	"12768.260.0":  true,
	"12930.947.0":  true,
	"13259.1389.0": true,
	"13259.1390.0": true,
	"13259.1391.0": true,
	"13259.1392.0": true,
	"13259.1393.0": true,
	"13259.1394.0": true,
	"13259.1395.0": true,
	"13324.894.0":  true,
	"13434.879.0":  true,
	"13577.1334.0": true,
	"13577.1335.0": true,
	"13577.1336.0": true,
	"13577.1337.0": true,
	"13577.1338.0": true,
	"13577.1339.0": true,
	"13577.1340.0": true,
	"13577.1341.0": true,
	"13606.653.48": true,
	"13606.653.49": true,
	"13606.653.50": true,
	"13606.653.51": true,
	"13606.653.52": true,
	"13606.653.53": true,
	"13606.653.54": true,
	"13606.653.55": true,
	"13606.654.52": true,
	"13606.669.0":  true,
	"13606.670.0":  true,
	"13606.671.0":  true,
	"13672.430.0":  true,
	"13883.200.0":  true,
	"13885.232.0":  true,
	"14454.179.0":  true,
	"14500.426.0":  true,
	"14505.782.45": true,
	"14505.782.46": true,
	"14505.782.47": true,
	"14505.782.48": true,
	"14505.782.49": true,
	"14505.782.50": true,
	"14505.782.51": true,
	"14505.782.52": true,
	"14505.813.0":  true,
	"14505.814.0":  true,
	"15194.225.43": true,
	"15194.225.44": true,
	"15194.225.45": true,
	"15194.225.46": true,
	"15194.225.47": true,
	"15194.225.48": true,
	"15194.225.49": true,
	"15194.257.0":  true,
	"15194.258.0":  true,
	"15194.259.0":  true,
	"15194.260.0":  true,
	"15217.631.42": true,
	"15217.631.43": true,
	"15217.631.44": true,
	"15217.631.45": true,
	"15217.631.46": true,
	"15217.631.47": true,
	"15217.631.48": true,
	"15217.681.0":  true,
	"15217.682.0":  true,
	"15217.683.0":  true,
	"15217.684.0":  true,
	"15217.685.0":  true,
	"15217.686.0":  true,
	"15217.687.0":  true,
	"15217.688.0":  true,
	"15217.689.0":  true,
	"15390.510.0":  true,
	"15390.511.0":  true,
	"15390.512.0":  true,
	"15390.513.0":  true,
	"15390.514.0":  true,
	"15390.515.0":  true,
	"15390.516.0":  true,
	"15390.517.0":  true,
	"15608.245.0":  true,
	"15608.246.0":  true,
	"15608.247.0":  true,
	"15608.248.0":  true,
	"15608.249.0":  true,
	"15608.250.0":  true,
	"15608.251.0":  true,
	"15608.252.0":  true,
	"15611.226.0":  true,
	"15611.227.0":  true,
	"15611.228.0":  true,
	"15611.229.0":  true,
	"15611.230.0":  true,
	"15611.231.0":  true,
	"15611.232.0":  true,
	"15709.192.0":  true,
	"15709.193.0":  true,
	"15842.79.0":   true,
	"15949.46.0":   true,
	"15949.47.0":   true,
	"15949.48.0":   true,
	"15949.49.0":   true,
	"15949.50.0":   true,
	"15949.51.0":   true,
	"15949.52.0":   true,
}

func (specs *FirmwareSpecs) Init(fs *flag.FlagSet, args []string) error {
	fs.StringVar(&specs.Ro, "ro", "", "Comma separated list of specs for firmware RO")
	fs.StringVar(&specs.Rw, "rw", "", "Comma separated list of specs for firmware RW")
	fs.StringVar(&specs.ECRO, "ec-ro", "", "Comma separated list of specs for EC firmware RO")
	fs.StringVar(&specs.ECRW, "ec-rw", "", "Comma separated list of specs for EC firmware RW")
	fs.StringVar(&specs.SAFile, "serviceAccountCred", "/creds/service_accounts/service-account-chromeos.json", "Path to service account credential json file")
	fs.BoolVar(&specs.ForceFlash, "force", false, "Force the firmware to be reinstalled, even if it is already the correct version")
	fs.Func("testarg", "key=SPEC to add to test arguments", func(s string) error {
		parts := strings.SplitN(s, "=", 2)
		if len(parts) != 2 {
			return errors.New("Invalid testarg, use -testarg key=SPEC")
		}
		key := parts[0]
		val := parts[1]
		if specs.TestArgReplacements == nil {
			specs.TestArgReplacements = make(map[string]string)
		}
		specs.TestArgReplacements[key] = val
		return nil
	})

	return fs.Parse(args)
}

func (specs *FirmwareSpecs) Executor(req *api.InternalTestplan, log *log.Logger, commonParams *common.CommonFilterParams) (ret *api.InternalTestplan, retErr error) {
	defer func() {
		if r := recover(); r != nil {
			stack := string(debug.Stack())
			log.Printf("Panic detected: %+v stack: %s", r, stack)
			retErr = fmt.Errorf("panic: %+v stack: %s", r, stack)
		}
	}()

	log.Println("Executing firmware filter")
	if req.GetSuiteInfo().GetSuiteMetadata() == nil {
		return nil, fmt.Errorf("suite_info.suite_metadata is required")
	}

	tokenSource := commonParams.AuthHelper.GetTokenSource([]string{specs.SAFile}, common.AllPurposeCloudScope)

	if specs.FirmwareBuilds == nil {
		ctx := context.Background()

		c, err := bigquery.NewClient(ctx, saProject,
			option.WithTokenSource(tokenSource))
		if err != nil {
			return nil, fmt.Errorf("unable to make bq client %w", err)
		}
		defer c.Close()

		bqQ := c.Query(`SELECT
  *
FROM
  firmware-bigquery.builds.firmware_branch_builds
WHERE
  end_time > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 180 DAY)
  AND builder NOT LIKE 'firmware-ti50-%'
  AND builder NOT LIKE 'firmware-quiche-%'
  AND builder NOT LIKE 'firmware-servo-%'
  AND builder NOT LIKE 'firmware-cr50-%'
  AND builder NOT LIKE 'firmware-hps-%'
  AND builder NOT LIKE 'firmware-android-%'
  AND NOT REGEXP_CONTAINS(builder, '^firmware-R[0-9]+-[0-9\\.]+\\.B-branch')
  AND NOT REGEXP_CONTAINS(builder, '^firmware-ec-R[0-9]+-[0-9\\.]+\\.B-branch')`)

		iter, err := bqQ.Read(ctx)
		if err != nil {
			return nil, fmt.Errorf("unable to make Bigquery call: %w", err)
		}

		boardMap := make(map[string]FirmwareBranchBuild)
		stableBranchRe := regexp.MustCompile(`-\d+\.\d+\.B-branch`)

		for {
			var r FirmwareBranchBuild
			err := iter.Next(&r)
			if errors.Is(err, iterator.Done) {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("iter.Next failed: %w", err)
			}
			tarPath := strings.SplitN(r.FirmwareByBoard, "/", 2)
			board := tarPath[0]
			// icarus is a terrible special case for 3 jacuzzi models: cozmo, pico, pico6
			if strings.HasPrefix(r.Builder, "firmware-icarus-") {
				board = "icarus"
			}
			// trulo is also a terrible special case, maybe even worse that icarus, since it is on a stabilization branch
			if strings.HasPrefix(r.Builder, "firmware-trulo-") {
				board = "trulo"
			} else if stableBranchRe.MatchString(r.Builder) {
				log.Printf("Skipping stabilization branch %q\n", r.Builder)
				continue
			}
			if existing, ok := boardMap[board]; ok {
				bestPrefix := fmt.Sprintf("firmware-%s-", board)
				// Keep the build that looks like firmware-$BOARD-*
				if strings.HasPrefix(r.Builder, bestPrefix) && !strings.HasPrefix(existing.Builder, bestPrefix) {
					boardMap[board] = r
					continue
				} else if !strings.HasPrefix(r.Builder, bestPrefix) && strings.HasPrefix(existing.Builder, bestPrefix) {
					continue
				}
				return nil, fmt.Errorf("ambiguous firmware branch build for %q: %+v != %+v", board, r.Builder, existing.Builder)
			}
			boardMap[board] = r
		}
		specs.FirmwareBuilds = boardMap
	}

	if specs.ECMilestoneBuilds == nil {
		ctx := context.Background()

		c, err := bigquery.NewClient(ctx, saProject, option.WithTokenSource(tokenSource))
		if err != nil {
			return nil, fmt.Errorf("unable to make bq client %w", err)
		}
		defer c.Close()

		bqQ := c.Query(`SELECT
  *
FROM
  firmware-bigquery.builds.firmware_branch_builds
WHERE
  end_time > TIMESTAMP_SUB(CURRENT_TIMESTAMP(), INTERVAL 180 DAY)
  AND builder LIKE 'firmware-ec-R%'
  AND firmware_by_board LIKE '%/firmware_from_source.tar.bz2'`)

		iter, err := bqQ.Read(ctx)
		if err != nil {
			return nil, fmt.Errorf("unable to make Bigquery call: %w", err)
		}

		boardToMilestone := make(map[string]map[int]FirmwareBranchBuild)
		milestoneBranchRe := regexp.MustCompile(`firmware-ec-R(\d+)-(?:\d+\.)+B-branch`)
		largest := -1

		for {
			var r FirmwareBranchBuild
			err := iter.Next(&r)
			if errors.Is(err, iterator.Done) {
				break
			}
			if err != nil {
				return nil, fmt.Errorf("iter.Next failed: %w", err)
			}
			tarPath := strings.SplitN(r.FirmwareByBoard, "/", 2)
			board := tarPath[0]
			groups := milestoneBranchRe.FindStringSubmatch(r.Builder)
			if groups == nil {
				log.Printf("Skipping unknown branch %q\n", r.Builder)
				continue
			}
			milestone, err := strconv.Atoi(groups[1])
			if err != nil {
				return nil, err
			}
			if milestone > largest {
				largest = milestone
			}
			milestoneToBuild, ok := boardToMilestone[board]
			if !ok {
				milestoneToBuild = make(map[int]FirmwareBranchBuild)
				boardToMilestone[board] = milestoneToBuild
			}
			if existing, ok := milestoneToBuild[milestone]; ok {
				return nil, fmt.Errorf("ambiguous ec milestone branch build for %q: %+v != %+v", board, r.Builder, existing.Builder)
			}
			milestoneToBuild[milestone] = r
		}
		specs.ECMilestoneBuilds = boardToMilestone
		specs.LatestMilestone = largest + 1
	}

	firmwareImageArchiveBucket := "firmware-image-archive"
	ctx := context.Background()
	// gcsMatcher is a function that searches google cloud storage for a specific version artifact. It is injected for testing purposes.
	// bucketName is the storage bucket, i.e. chromeos-image-archive
	// branchPrefix is the branch up through the major version and dot, i.e. firmware-brya-14505.
	// release is the milestone of the firmware branch with trailing hyphen like R100-
	// version is the desired version, i.e. 14505.102.0
	// suffix is the path to the file, i.e. brya/firmware_from_source.tar.bz2
	searchGCS := func(ctx context.Context, bucketName, branchPrefix, release, version, suffix, board string) (string, error) {
		client, err := storage.NewClient(ctx, option.WithTokenSource(tokenSource))
		if err != nil {
			return "", fmt.Errorf("storage.NewClient: %w", err)
		}
		defer client.Close()

		verRe, err := regexp.Compile(`/(R\d+-)?([\d\.]+)(?:-[^/]*)?/$`)
		if err != nil {
			return "", fmt.Errorf("regexp.Compile: %w", err)
		}

		// Firmware images can live in a number of different places:

		_, skipFirmwareImageArchive := badFirmwareImageArchiveVersions[version]

		if skipFirmwareImageArchive {
			log.Printf("Not checking gs://%s. Version %s is known to be bad.", firmwareImageArchiveBucket, version)
		} else {
			// 1) The branch artifacts in firmware-image-archive
			// gs://firmware-image-archive/firmware-zork-13434.B/13434.891.0/

			// Find all the branch dirs in the bucket:
			bucket := client.Bucket(firmwareImageArchiveBucket)
			log.Printf("Listing gs://%s/%s", firmwareImageArchiveBucket, branchPrefix)
			dirIter := bucket.Objects(ctx, &storage.Query{Prefix: branchPrefix, Delimiter: "/"})
			for {
				attrs, err := dirIter.Next()
				if err == iterator.Done {
					break
				}
				if err != nil {
					return "", fmt.Errorf("%s.Objects(%s): %w", firmwareImageArchiveBucket, branchPrefix, err)
				}
				log.Printf("Found directory gs://%s/%s", firmwareImageArchiveBucket, attrs.Prefix)
				// Find all the branch dirs in the bucket:
				verPrefix := attrs.Prefix + version
				log.Printf("Listing gs://%s/%s", firmwareImageArchiveBucket, verPrefix)
				verIter := bucket.Objects(ctx, &storage.Query{Prefix: verPrefix, Delimiter: "/"})
				for {
					verAttrs, err := verIter.Next()
					if err == iterator.Done {
						break
					}
					if err != nil {
						return "", fmt.Errorf("%s.Objects(%s): %w", firmwareImageArchiveBucket, verPrefix, err)
					}
					log.Printf("Found version dir gs://%s/%s", firmwareImageArchiveBucket, verAttrs.Prefix)
					matches := verRe.FindStringSubmatch(verAttrs.Prefix)
					if matches != nil && matches[2] == version {
						log.Printf("Found matching version gs://%s/%s", firmwareImageArchiveBucket, verAttrs.Prefix)
						return fmt.Sprintf("gs://%s/%s", firmwareImageArchiveBucket, verAttrs.Prefix), nil
					}
				}
			}

			// 2) The EC milestone artifacts in firmware-image-archive
			// gs://firmware-image-archive/firmware-ec-R135-16209.5.B/16209.5.25/

			bucket = client.Bucket(firmwareImageArchiveBucket)
			ecPrefix := "firmware-ec-R"
			log.Printf("Listing gs://%s/%s", firmwareImageArchiveBucket, ecPrefix)
			dirIter = bucket.Objects(ctx, &storage.Query{Prefix: ecPrefix, Delimiter: "/"})
			for {
				attrs, err := dirIter.Next()
				if err == iterator.Done {
					break
				}
				if err != nil {
					return "", fmt.Errorf("%s.Objects(%s): %w", firmwareImageArchiveBucket, ecPrefix, err)
				}
				log.Printf("Found directory gs://%s/%s", firmwareImageArchiveBucket, attrs.Prefix)
				// Find all the branch dirs in the bucket:
				verPrefix := attrs.Prefix + version
				log.Printf("Listing gs://%s/%s", firmwareImageArchiveBucket, verPrefix)
				verIter := bucket.Objects(ctx, &storage.Query{Prefix: verPrefix, Delimiter: "/"})
				for {
					verAttrs, err := verIter.Next()
					if err == iterator.Done {
						break
					}
					if err != nil {
						return "", fmt.Errorf("%s.Objects(%s): %w", firmwareImageArchiveBucket, verPrefix, err)
					}
					log.Printf("Found version dir gs://%s/%s", firmwareImageArchiveBucket, verAttrs.Prefix)
					matches := verRe.FindStringSubmatch(verAttrs.Prefix)
					if matches != nil && matches[2] == version {
						log.Printf("Found matching version gs://%s/%s", firmwareImageArchiveBucket, verAttrs.Prefix)
						return fmt.Sprintf("gs://%s/%s", firmwareImageArchiveBucket, verAttrs.Prefix), nil
					}
				}
			}
		}

		// 3) The branch artifacts in chromeos-image-archive
		// gs://chromeos-image-archive/firmware-zork-13434.B-branch/R87-13434.907.0-1-8719078507287215105/zork/firmware_from_source.tar.bz2
		// gs://chromeos-image-archive/firmware-zork-13434.B-branch-firmware/R87-13434.636.0/firmware_from_source.tar.bz2

		bucket := client.Bucket(bucketName)
		log.Printf("Listing gs://%s/%s", bucketName, branchPrefix)
		dirIter := bucket.Objects(ctx, &storage.Query{Prefix: branchPrefix, Delimiter: "/"})
		for {
			attrs, err := dirIter.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				return "", fmt.Errorf("%s.Objects(%s): %w", bucketName, branchPrefix, err)
			}
			log.Printf("Found directory gs://%s/%s", bucketName, attrs.Prefix)
			verPrefix := attrs.Prefix + release + version
			log.Printf("Listing gs://%s/%s", bucketName, verPrefix)
			verIter := bucket.Objects(ctx, &storage.Query{Prefix: verPrefix, Delimiter: "/"})
			for {
				verAttrs, err := verIter.Next()
				if err == iterator.Done {
					break
				}
				if err != nil {
					return "", fmt.Errorf("%s.Objects(%s): %w", bucketName, verPrefix, err)
				}
				log.Printf("Found version dir %s", verAttrs.Prefix)
				matches := verRe.FindStringSubmatch(verAttrs.Prefix)
				if matches != nil && matches[2] == version {
					log.Printf("Found matching version %s", verAttrs.Prefix)
					fileAttrs, err := bucket.Object(verAttrs.Prefix + suffix).Attrs(ctx)
					if err == nil {
						return fmt.Sprintf("gs://%s/%s", fileAttrs.Bucket, fileAttrs.Name), nil
					}
					if !errors.Is(err, storage.ErrObjectNotExist) {
						return "", fmt.Errorf("%s.Object(%s): %w", bucketName, verAttrs.Prefix+suffix, err)
					}
					fileAttrs, err = bucket.Object(verAttrs.Prefix + "firmware_from_source.tar.bz2").Attrs(ctx)
					if err == nil {
						return fmt.Sprintf("gs://%s/%s", fileAttrs.Bucket, fileAttrs.Name), nil
					}
					if !errors.Is(err, storage.ErrObjectNotExist) {
						return "", fmt.Errorf("%s.Object(%s): %w", bucketName, verAttrs.Prefix+"firmware_from_source.tar.bz2", err)
					}
				}
			}
		}

		// 4) Old firmware builds
		// gs://chromeos-image-archive/zork-firmware/R87-13434.283.0/firmware_from_source.tar.bz2
		bucket = client.Bucket(bucketName)
		log.Printf("Listing gs://%s/%s", bucketName, fmt.Sprintf("%s-firmware", board))
		dirIter = bucket.Objects(ctx, &storage.Query{Prefix: fmt.Sprintf("%s-firmware", board), Delimiter: "/"})
		for {
			attrs, err := dirIter.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				return "", fmt.Errorf("%s.Objects(%s): %w", bucketName, branchPrefix, err)
			}
			log.Printf("Found directory gs://%s/%s", bucketName, attrs.Prefix)
			verPrefix := attrs.Prefix + release + version
			log.Printf("Listing gs://%s/%s", bucketName, verPrefix)
			verIter := bucket.Objects(ctx, &storage.Query{Prefix: verPrefix, Delimiter: "/"})
			for {
				verAttrs, err := verIter.Next()
				if err == iterator.Done {
					break
				}
				if err != nil {
					return "", fmt.Errorf("%s.Objects(%s): %w", bucketName, verPrefix, err)
				}
				log.Printf("Found version dir gs://%s/%s", bucketName, verAttrs.Prefix)
				matches := verRe.FindStringSubmatch(verAttrs.Prefix)
				if matches != nil && matches[2] == version {
					log.Printf("Found matching version %s", verAttrs.Prefix)
					fileAttrs, err := bucket.Object(verAttrs.Prefix + suffix).Attrs(ctx)
					if err == nil {
						return fmt.Sprintf("gs://%s/%s", fileAttrs.Bucket, fileAttrs.Name), nil
					}
					if !errors.Is(err, storage.ErrObjectNotExist) {
						return "", fmt.Errorf("%s.Object(%s): %w", bucketName, verAttrs.Prefix+suffix, err)
					}
					fileAttrs, err = bucket.Object(verAttrs.Prefix + "firmware_from_source.tar.bz2").Attrs(ctx)
					if err == nil {
						return fmt.Sprintf("gs://%s/%s", fileAttrs.Bucket, fileAttrs.Name), nil
					}
					if !errors.Is(err, storage.ErrObjectNotExist) {
						return "", fmt.Errorf("%s.Object(%s): %w", bucketName, verAttrs.Prefix+"firmware_from_source.tar.bz2", err)
					}
				}
			}
		}

		// 5) ToT or release branch builds - board-release location
		// gs://chromeos-image-archive/zork-release/R104-14909.31.0/firmware_from_source.tar.bz2
		bucket = client.Bucket(bucketName)
		latestPath := fmt.Sprintf("%s-release/LATEST-%s", board, version)
		log.Printf("Reading gs://%s/%s", bucketName, latestPath)
		latest, err := bucket.Object(latestPath).NewReader(ctx)
		if err == nil {
			b, err := io.ReadAll(latest)
			if err != nil {
				return "", fmt.Errorf("io.ReadAll(gs://%s/%s): %w", bucketName, latestPath, err)
			}
			latestPath = fmt.Sprintf("%s-release/%s/", board, string(b))
			log.Printf("Found matching version gs://%s/%s", bucketName, latestPath)
			fileAttrs, err := bucket.Object(latestPath + "firmware_from_source.tar.bz2").Attrs(ctx)
			if err == nil {
				return fmt.Sprintf("gs://%s/%s", fileAttrs.Bucket, fileAttrs.Name), nil
			}
			if !errors.Is(err, storage.ErrObjectNotExist) {
				return "", fmt.Errorf("%s.Object(%s): %w", bucketName, latestPath+"firmware_from_source.tar.bz2", err)
			}
		} else if !errors.Is(err, storage.ErrObjectNotExist) {
			return "", fmt.Errorf("%s.Object(%s): %w", bucketName, latestPath, err)
		}

		// 6) ToT or release branch builds - canary-channel location
		// gs://chromeos-releases/canary-channel/zork/13433.0.0/ChromeOS-firmware-R87-13433.0.0-zork.tar.bz2
		chromeOSReleasesBucket := "chromeos-releases"
		bucket = client.Bucket(chromeOSReleasesBucket)
		firmwarePrefix := fmt.Sprintf("canary-channel/%s/%s/ChromeOS-firmware-", board, version)
		log.Printf("Listing gs://%s/%s", chromeOSReleasesBucket, firmwarePrefix)
		fileIter := bucket.Objects(ctx, &storage.Query{Prefix: firmwarePrefix, Delimiter: "/"})
		fileAttrs, err := fileIter.Next()
		if err == nil {
			return fmt.Sprintf("gs://%s/%s", fileAttrs.Bucket, fileAttrs.Name), nil
		}
		if err != iterator.Done {
			return "", fmt.Errorf("%s.Objects(%s): %w", chromeOSReleasesBucket, firmwarePrefix, err)
		}

		// 7) EC Zephyr build, doesn't contain AP images, but for boards where the firmware is disabled at ToT, this is useful.
		// gs://chromeos-image-archive/firmware-zephyr-postsubmit-firmware/R140-16367.0.0/
		bucket = client.Bucket(bucketName)
		dirName := "firmware-zephyr-postsubmit-firmware/"
		log.Printf("Listing gs://%s/%s", bucketName, dirName)
		// Find all the versions in the dir
		verIter := bucket.Objects(ctx, &storage.Query{Prefix: dirName, Delimiter: "/"})
		for {
			verAttrs, err := verIter.Next()
			if err == iterator.Done {
				break
			}
			if err != nil {
				return "", fmt.Errorf("%s.Objects(%s): %w", bucketName, dirName, err)
			}
			log.Printf("Found version dir gs://%s/%s", bucketName, verAttrs.Prefix)
			matches := verRe.FindStringSubmatch(verAttrs.Prefix)
			if matches != nil && matches[2] == version {
				log.Printf("Found matching version gs://%s/%s", bucketName, verAttrs.Prefix)
				return fmt.Sprintf("gs://%s/%s", bucketName, verAttrs.Prefix), nil
			}
		}

		// No path found.
		return "", fmt.Errorf("artifacts for version %s not found for %s", version, board)
	}

	if err := GenerateDynamicInfo(ctx, commonParams, req, specs, log, searchGCS); err != nil {
		log.Printf("Error while generating dynamic info, %s", err)
		return req, err
	}
	log.Println("Finished generating dynamic info")

	return req, nil
}

func main() {
	err := servertemplate.Server(GenerateFilterExecutor, "fw_filter")
	if err != nil {
		os.Exit(2)
	}
	os.Exit(0)
}
