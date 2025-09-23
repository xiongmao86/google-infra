// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package finders contains the implementations of the abstract finder interface.
package finders

import (
	"context"
	"fmt"
	"log"

	"cloud.google.com/go/storage"
	"google.golang.org/api/option"

	"go.chromium.org/chromiumos/config/go/test/api"

	"go.chromium.org/infra/cros/cmd/cft/common/finder"
	commonlib "go.chromium.org/infra/cros/cmd/common_lib/common"
	"go.chromium.org/infra/cros/cmd/ctpv2-filters/test-finder/common"
)

var G3MoblyFinderType = common.FinderHarness("G3Mobly")

type G3MoblyFinder struct {
	*common.AbstractFinder
}

func matchTestsforG3Mobly(testSuites []*api.TestSuite, log *log.Logger, commonParams *commonlib.CommonFilterParams) ([]*api.TestCaseMetadata, error) {
	tokenSource := commonParams.AuthHelper.GetTokenSource([]string{}, commonlib.AllPurposeCloudScope)
	src, err := GetSourceData(context.Background(), log, "mobly_priv_artifacts/out", option.WithTokenSource(tokenSource))
	if err != nil {
		log.Println("Unable to fetch data from GCS: ", err)
	}
	// The source data will not have direct access to the actual proto bindings; thus is in a loose json format
	// we will translate this into the strict proto format here.
<<<<<<< PATCH SET (0522a3174c772f3756d8c9ac38ef156089620eae Add error handle to G3ToMetadata converter and update logs)
	metadata, err := TranslateG3SrcToMetadata(src)
	if err != nil {
		log.Println("Unable to translate metadata  from GCS: ", err)
	}
||||||| BASE      (dbea0f653d5456fea1f65d042b24a5bd4455c72b Roll chromiumos/config from 64237a9b986f to 43adc27dde06 (1 )
	metadata := TranslateG3SrcToMetadata(src)
=======
	metadata := TranslateG3SrcToMetadata(src)
	log.Println("Looking for test cases in: ", metadata)
>>>>>>> BASE      (2e7ee48e20e45c2f3bc124b07c8e1559409a5799 Roll luci-go from e56bcdf68b64 to 51c0c862b885 (1 revision))

	return finder.MatchedTestsForSuites(log, metadata, testSuites)
}

func (ex *G3MoblyFinder) FindTestsAB(commonParams *commonlib.CommonFilterParams) (*api.InternalTestplan, error) {
	suites, err := TPtoSuite(ex.Testplan)
	if err != nil {
		ex.Logger.Println("unable to convert testplan to suite: ", err)
		return nil, err
	}
	matchingTests, err := matchTestsforG3Mobly(suites, ex.Logger, commonParams)
	if err != nil {
		ex.Logger.Println("unable to match test:", err)
	}
	ex.Logger.Printf("found matching tests: %v", matchingTests)

	// Translate the TC metadata schema into CTP testplan schema.
	ctpTestCases := common.TranslateTCMtoCTPTC(matchingTests)
	ex.Testplan.TestCases = append(ex.Testplan.TestCases, ctpTestCases...)
	common.AddFlexibleTFFlag(ex.Testplan)
	return ex.Testplan, nil
}

func NewG3MoblyFinder(ctx context.Context, req *api.InternalTestplan, log *log.Logger) *G3MoblyFinder {
	absExec := common.NewAbstractFinder(ctx, req, G3MoblyFinderType, log)
	return &G3MoblyFinder{AbstractFinder: absExec}
}

func GetSourceData(ctx context.Context, log *log.Logger, gcsBasePath string, clientOpts ...option.ClientOption) ([][]byte, error) {
	client, err := storage.NewClient(ctx, clientOpts...)
	if err != nil {
		return nil, fmt.Errorf("storage.NewClient: %w", err)
	}
	defer client.Close()

	bucketName, pf, err := common.ExtractBucketAndPrefixFromPath(gcsBasePath)
	if err != nil {
		return nil, err
	}

	bucket := client.Bucket(bucketName)

	// Currently G3Mobly content is fetched off the latest.
	// TODO, we probably should expose a way to pass in a desired path to allow repeatability on tests here.
	newestDir, err := common.FindNewestDirInGcsBucket(ctx, gcsBasePath, bucket, pf)
	log.Printf("Pulling test metadata from %s/%s", bucketName, newestDir)
	if err != nil {
		return nil, err
	}
	log.Println("Using GCS dir: ", newestDir)
	data, err := common.PullAllFilesFromGcsDir(ctx, bucket, newestDir, ".json")
	if err != nil {
		return nil, err
	}
	return data, nil
}

func TPtoSuite(req *api.InternalTestplan) ([]*api.TestSuite, error) {
	testSuites, err := common.TestSuiteFromTestplan(req)
	if err != nil {
		return nil, err
	}
	return testSuites, nil
}
