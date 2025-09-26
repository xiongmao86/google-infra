// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package service provides the API handlers for ants publish.
package service

import (
	"context"
	"fmt"
	"io/fs"
	"log"
	"mime"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/pkg/errors"
	"golang.org/x/sync/errgroup"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/api/metadata"
	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"

	androidlib "go.chromium.org/infra/cros/cmd/common_lib/android_api"
	atp "go.chromium.org/infra/cros/cmd/common_lib/ants/androidbuildinternal/v3"
	"go.chromium.org/infra/cros/cmd/common_lib/common"
)

const (
	artifactsDir      = "/tmp/artifacts/"
	luciInvPropName   = "luci_invocation_id"
	defaultChunkSize  = 1000
	internalAccountID = "1"
	abiKey            = "abi"
	logFileSuffix     = "log.txt"
	accountIDPropName = "account_id"
)

var (
	moduleNameRe = regexp.MustCompile(`tradefed.[a-z]ts.(.*)`)
)

type InvocationSealedError struct {
	InvocationID string
	State        string
}

func (ie *InvocationSealedError) Error() string {
	return fmt.Sprintf("Invocation %s is sealed with state: %s.", ie.InvocationID, ie.State)
}

type AntsPublishService struct {
	metadata  *metadata.PublishAntsMetadata
	results   []*api.CrosTestResponse_GivenTestResult
	service   *androidlib.Service
	buildInfo *atp.BuildDescriptor
}

// NewAntsPublishService creates a new publish service to interact with Ants.
func NewAntsPublishService(ctx context.Context, req *api.PublishRequest) (*AntsPublishService, error) {
	if err := validateAntsPublishRequest(req); err != nil {
		return nil, err
	}

	m, err := unpackMetadata(req)
	if err != nil {
		return nil, err
	}

	s, err := androidService(ctx, m.GetAtpEnvironment())
	if err != nil {
		return nil, err
	}

	var buildInfo *atp.BuildDescriptor
	inv, err := s.InvocationService.Get(ctx, m.AntsInvocationId)
	if err != nil {
		log.Printf("Could not get invocation id. Skipping adding build info to results due to: %s. ", err)
	} else if common.InvocationSealed(inv) {
		log.Printf("Invocation %s is already sealed. Nothing to do. Invocation State: %s", inv.InvocationId, inv.SchedulerState)
		return nil, &InvocationSealedError{InvocationID: inv.InvocationId, State: inv.SchedulerState}
	} else {
		buildInfo = inv.PrimaryBuild
	}

	return &AntsPublishService{
		metadata:  m,
		results:   req.GetTestResponse().GetGivenTestResults(),
		service:   s,
		buildInfo: buildInfo,
	}, nil
}

func androidService(ctx context.Context, env metadata.PublishAntsMetadata_ATPEnvironment) (*androidlib.Service, error) {
	log.Printf("Getting android service for env: %s", env.String())
	switch env {
	case metadata.PublishAntsMetadata_ENV_STAGING:
		log.Printf("Getting android service for staging env.")
		return androidlib.NewAndroidBuildService(ctx, androidlib.ServiceAccount, common.Staging)
	default:
		return androidlib.NewAndroidBuildService(ctx, androidlib.ServiceAccount, common.Prod)
	}
}

func (aps *AntsPublishService) insertModuleWorkUnit(ctx context.Context, name string, wuType string, parent string) (*atp.WorkUnit, error) {
	start := time.Now()
	defer timeTrack(start, fmt.Sprintf("insert workunit with name: %s type: %s", name, wuType))

	dutProps, _, err := aps.testProperties(nil)
	if err != nil {
		return nil, err
	}

	dutProperties, err := aps.dutProperties()
	if err != nil {
		return nil, err
	}

	wu := &atp.WorkUnit{
		Name:         name,
		Type:         wuType,
		ParentId:     parent,
		InvocationId: aps.metadata.GetAntsInvocationId(),
		Properties:   dutProps,
		ModuleInfo: &atp.ModuleInfo{
			Name:             name,
			ModuleParameters: dutProperties,
		},
		// Required to indicate that child runs are present.
		RunCount: 1,
	}

	return aps.service.WorkUnitService.Insert(ctx, wu)
}

func (aps *AntsPublishService) resultEntries(ctx context.Context, moduleWorkUnit *atp.WorkUnit, token int64, results []*api.TestCaseResult, buildInfo *atp.BuildDescriptor) ([]*atp.BatchInsertEntry, int64, error) {
	tcWorkunits := make(map[string]string)
	createWUs := make(map[string]bool)
	var entries []*atp.BatchInsertEntry

	for i, result := range results {
		dutProps, moduleParameters, err := aps.testProperties(result)
		if err != nil {
			log.Printf("Cannot find dut properties due to: %q", err)
		}

		// Update the module workunit with the test module parameters.
		// Do this only once for the first test result as all the test results
		// in the batch will have the same module parameters.
		if i == 0 {
			err = aps.updateModuleWorkUnitModuleInfo(moduleWorkUnit, moduleParameters)
			if err != nil {
				log.Printf("Cannot update module work unit module info due to: %q", err)
			}
		}

		names := strings.SplitN(result.GetTestCaseId().GetValue(), "#", 2)
		var parentWUID string
		var testID *atp.TestIdentifier
		if len(names) == 2 {
			// Add test class name as parent ID for now. This will be later
			// replaced by the actual id once wu is created.
			createWUs[names[0]] = true
			parentWUID = names[0]
			testID = &atp.TestIdentifier{
				Module:           moduleWorkUnit.Name,
				ModuleParameters: moduleParameters,
				TestClass:        names[0],
				Method:           names[1],
			}
		} else if len(names) == 1 {
			testID = &atp.TestIdentifier{
				Module:           moduleWorkUnit.Name,
				ModuleParameters: moduleParameters,
				TestClass:        moduleWorkUnit.Name,
				Method:           names[0],
			}
			parentWUID = moduleWorkUnit.Id
		} else {
			return nil, token, fmt.Errorf("unexpected testcaseid: %s", result.GetTestCaseId().GetValue())
		}

		tr := aps.antsResult(result, dutProps, parentWUID, testID, buildInfo)
		entries = append(entries, &atp.BatchInsertEntry{TestResult: tr, Token: token})
		token = token + 1
	}

	log.Printf("Create %d parent test class workunits in parallel", len(createWUs))
	var mu sync.Mutex
	g, _ := errgroup.WithContext(ctx)
	for wuName := range createWUs {
		g.Go(func() error {
			// Panics go to stderr and are not captured in container logs. Catch
			// the panic and log it so that we can capture it before crash.
			defer func() {
				if x := recover(); x != nil {
					log.Printf("run time panic when creating workunit: %v", x)
				}
			}()

			parentwu, err := aps.insertModuleWorkUnit(ctx, wuName, "TF_TEST_RUN", moduleWorkUnit.Id)
			if err != nil {
				log.Printf("unable to create test run workunit for %s due to %q", wuName, err)
				return err
			}

			mu.Lock()
			tcWorkunits[wuName] = parentwu.Id
			mu.Unlock()
			return nil
		})
	}

	if err := g.Wait(); err != nil {
		return nil, token, err
	}

	log.Print("Replace parent names with workunit ids.")
	for _, entry := range entries {
		if v, ok := tcWorkunits[entry.TestResult.WorkUnitId]; ok {
			entry.TestResult.WorkUnitId = v
		}
	}

	return entries, token, nil
}

func (aps *AntsPublishService) antsResult(result *api.TestCaseResult, props []*atp.Property, parentWUID string, testID *atp.TestIdentifier, buildInfo *atp.BuildDescriptor) *atp.TestResult {
	var skipReason *atp.SkippedReason
	if result.Reason != "" {
		skipReason = &atp.SkippedReason{ReasonMessage: result.Reason}
	}

	var debugInfo *atp.DebugInfo
	if len(result.GetErrors()) > 0 {
		debugInfo = &atp.DebugInfo{
			// Use the first error as it is the primary error and
			// ants only allows one error.
			ErrorMessage: result.GetErrors()[0].GetMessage(),
			Trace:        result.GetErrors()[0].GetStackTrace(),
		}
	}

	startTime := result.GetStartTime().AsTime().UnixMilli()
	duration := result.GetDuration().AsDuration().Milliseconds()
	return &atp.TestResult{
		InvocationId:     aps.metadata.GetAntsInvocationId(),
		WorkUnitId:       parentWUID,
		PrimaryBuildInfo: buildInfo,
		TestIdentifier:   testID,
		TestStatus:       antsTestStatus(result),
		Timing: &atp.Timing{
			CreationTimestamp: startTime,
			CompleteTimestamp: startTime + duration,
		},
		Properties:    props,
		SkippedReason: skipReason,
		DebugInfo:     debugInfo,
	}
}

func (aps *AntsPublishService) uploadResults(ctx context.Context, entries []*atp.BatchInsertEntry, chunkSize int) error {
	start := time.Now()
	defer timeTrack(start, "upload test results")

	var chunks [][]*atp.BatchInsertEntry
	for i := 0; i < len(entries); i += chunkSize {
		end := i + chunkSize
		if end > len(entries) {
			end = len(entries)
		}
		chunks = append(chunks, entries[i:end])
	}

	g, ctx := errgroup.WithContext(ctx)
	for i, chunk := range chunks {
		request := &atp.TestResultBatchInsertRequest{
			TestResults:     chunk,
			InsertBatchSize: int64(len(chunk)),
		}
		if aps.metadata.GetAtpEnvironment() == metadata.PublishAntsMetadata_ENV_PROD {
			g.Go(func() error {
				log.Printf("worker %d start", i)
				resp, err := aps.service.TestResultService.BatchInsert(ctx, aps.metadata.AntsInvocationId, request)
				// Nil responses were causing panics and killing the CFT container.
				if resp == nil {
					log.Printf("response was nil")
				} else {
					log.Printf("Response code: %v \n InsertErrors: %v", resp.ServerResponse, resp.InsertErrors)
				}

				return err
			})
		} else {
			log.Printf("Non-Prod env. Making requests one by one so as to not overload the android service.")
			_, err := aps.service.TestResultService.BatchInsert(ctx, aps.metadata.AntsInvocationId, request)
			if err != nil {
				return err
			}
		}

	}

	return g.Wait()
}

// updateModuleWorkUnitModuleInfo updates the module workunit module info with the test module
// parameters that are not already present.
func (aps *AntsPublishService) updateModuleWorkUnitModuleInfo(mwu *atp.WorkUnit, testModuleParameters []*atp.Property) error {
	if mwu == nil || mwu.ModuleInfo == nil || mwu.ModuleInfo.ModuleParameters == nil {
		return nil
	}

	start := time.Now()
	defer timeTrack(start, "Module WU props update")

	// Check if the module workunit already has the test module parameters.
	// If not, add it to the list of parameters in the module workunit.
	isUpdated := false
	for _, testParam := range testModuleParameters {
		isPresent := slices.ContainsFunc(mwu.ModuleInfo.ModuleParameters, func(param *atp.Property) bool {
			return param.Name == testParam.Name
		})

		if !isPresent {
			mwu.ModuleInfo.ModuleParameters = append(mwu.ModuleInfo.ModuleParameters, testParam)
			isUpdated = true
		}
	}

	if !isUpdated {
		return nil
	}

	_, err := aps.service.WorkUnitService.Update(mwu.Id, mwu)
	return err
}

func (aps *AntsPublishService) updateParentWorkUnitProperties() error {
	start := time.Now()
	defer timeTrack(start, "Parent WU props update")
	pwu, err := aps.service.WorkUnitService.Get(aps.metadata.ParentWorkUnitId)
	if err != nil {
		return err
	}

	_, props, err := aps.testProperties(nil)
	if err != nil {
		return err
	}

	pwu.Properties = append(pwu.Properties, props...)
	_, err = aps.service.WorkUnitService.Update(pwu.Id, pwu)
	return err
}

// removeModulePrefix removes the additional prefix we add in CTP runner.
func (aps *AntsPublishService) removeModulePrefix(moduleName string) string {
	matches := moduleNameRe.FindAllStringSubmatch(moduleName, -1)
	// Return the same name if there is no known prefix to remove
	if len(matches) != 1 {
		return moduleName
	}

	// Return the same name if we dont have a match
	if len(matches[0]) != 2 {
		return moduleName
	}
	// Return the matched part after the prefix
	return matches[0][1]
}

// UploadToAnts uploads test results to Ants.
func (aps *AntsPublishService) UploadToAnts(ctx context.Context) error {
	//Skip uploading test results using ants-publish when TF plugin is enabled.
	if aps.metadata.GetIsTfPluginEnabled() {
		log.Printf("TF AnTS plugin is enabled, skip AnTS-Publish results upload")
		return nil
	}

	log.Printf("Uploading to AnTS: %+v", aps.results)

	if len(aps.results) == 0 {
		log.Println("no given test results to upload. Skipping results upload")
		return nil
	}

	log.Printf("Update parent workunit properties.")
	if err := aps.updateParentWorkUnitProperties(); err != nil {
		return err
	}

	// Track time taken to upload results
	start := time.Now()
	defer timeTrack(start, "Overall result upload")

	var entries []*atp.BatchInsertEntry
	token := int64(0)
	for _, result := range aps.results {
		log.Printf("looking at result: %+v", result)

		// Add a module workunit
		moduleName := aps.removeModulePrefix(result.GetParentTest())
		mwu, err := aps.insertModuleWorkUnit(ctx, moduleName, "TF_MODULE", aps.metadata.GetParentWorkUnitId())
		if err != nil {
			return err
		}

		var childEntries []*atp.BatchInsertEntry
		childEntries, token, err = aps.resultEntries(ctx, mwu, token, result.GetChildTestCaseResults(), aps.buildInfo)
		if err != nil {
			return err
		}
		entries = append(entries, childEntries...)
	}

	return aps.uploadResults(ctx, entries, defaultChunkSize)
}

// dutProperties returns the module parameters for the given dutInfo.
func (aps *AntsPublishService) dutProperties() ([]*atp.Property, error) {
	dutInfo := aps.metadata.GetPrimaryExecutionInfo().GetDutInfo()

	var model *labapi.DutModel
	var sku string
	switch dutInfo.GetDut().GetDutType().(type) {
	case *labapi.Dut_Android_:
		model = dutInfo.GetDut().GetAndroid().GetDutModel()
	case *labapi.Dut_Chromeos:
		model = dutInfo.GetDut().GetChromeos().GetDutModel()
		sku = dutInfo.GetDut().GetChromeos().GetSku()
	default:
		return nil, fmt.Errorf("unsupported dut type")
	}

	return []*atp.Property{
		{Name: "board", Value: model.GetBuildTarget()},
		{Name: "model", Value: model.GetModelName()},
		{Name: "sku", Value: sku},
	}, nil
}

func (aps *AntsPublishService) testProperties(result *api.TestCaseResult) ([]*atp.Property, []*atp.Property, error) {
	moduleParameters, err := aps.dutProperties()
	if err != nil {
		return nil, nil, err
	}

	// Get the account id from the metadata, if not set use the
	// default internal account id
	accountID := aps.metadata.GetAccountId()
	if accountID == "" {
		accountID = internalAccountID
	}

	props := []*atp.Property{
		{Name: luciInvPropName, Value: aps.metadata.GetLuciInvocationId()},
		{Name: accountIDPropName, Value: accountID},
	}

	dutInfo := aps.metadata.GetPrimaryExecutionInfo().GetDutInfo()
	for k, v := range dutInfo.GetTags() {
		props = append(props, &atp.Property{Name: k, Value: v})
	}

	for k, v := range aps.metadata.GetSchedulingMetadata().GetSchedulingArgs() {
		props = append(props, &atp.Property{Name: k, Value: v})
	}

	props = append(props, moduleParameters...)
	for _, tag := range result.GetTags() {
		tags := strings.SplitN(tag.GetValue(), ":", 2)
		if len(tags) == 2 {
			props = append(props, &atp.Property{Name: tags[0], Value: tags[1]})
			if tags[0] == abiKey {
				moduleParameters = append(moduleParameters, &atp.Property{Name: abiKey, Value: tags[1]})
			}
		}
	}

	return props, moduleParameters, nil
}

func (aps *AntsPublishService) UploadArtifacts(ctx context.Context) error {

	if _, err := os.Stat(artifactsDir); err != nil {
		log.Printf("%s does not exists. Skipping artifacts upload.", artifactsDir)
		return nil
	}

	log.Printf("Uploading artifacts from: %s", artifactsDir)

	// Track time taken to upload artifacts
	start := time.Now()
	defer timeTrack(start, "Overall artifacts upload")

	// Directory where Tradefed logs are generated.
	skipPathFragment := "cros-test/results/tradefed/"

	// Check if the TF plugin is enabled
	shouldSkipTradefedPaths := aps.metadata.GetIsTfPluginEnabled()
	if shouldSkipTradefedPaths {
		log.Printf("TF Plugin is enabled, will skip paths containing %s", skipPathFragment)
	}

	return filepath.Walk(artifactsDir, func(path string, info fs.FileInfo, err error) error {
		if err != nil {
			log.Printf("Error walking artifactsDir: %q", err)
			return err
		}

		// Skip uploading Tradefed logs from ants-publish, when TF plugin is enabled.
		// These logs are uploaded by the TF plugin.
		if shouldSkipTradefedPaths {
			// Normalize path to use forward slashes for consistent string matching
			normalizedPath := filepath.ToSlash(path)
			if strings.Contains(normalizedPath, skipPathFragment) {
				log.Printf("Skipping: %s", path)
				if info.IsDir() {
					// Don't descend into this directory
					return filepath.SkipDir
				} else {
					return nil
				}
			}
		}

		// Skip directories.
		if info.IsDir() {
			return nil
		}

		artifactMetadata, err := aps.uploadArtifact(path)
		if err != nil {
			log.Printf("Cannot open file: %s due to error: %q. Skipping upload", path, err)
		} else {
			log.Printf("Uploaded artifact for: %s", artifactMetadata.Name)
		}
		return nil
	})
}

func (aps *AntsPublishService) uploadArtifact(path string) (*atp.BuildArtifactMetadata, error) {
	f, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	am := aps.artifactMetadata(path)
	return aps.service.TestArtifactsService.Update(am.Name, f, am)
}

func (aps *AntsPublishService) artifactMetadata(path string) *atp.BuildArtifactMetadata {
	// Retrieve content type based on mapping in tradefed tests
	contentType := contentType(path)
	artName := strings.TrimPrefix(path, artifactsDir)

	// For logs.txt, use the full name as the display name. Context: b/398954496
	if strings.HasSuffix(artName, logFileSuffix) {
		artName = strings.ReplaceAll(artName, "/", "_")
	}

	return &atp.BuildArtifactMetadata{
		Name:         artName,
		InvocationId: aps.metadata.AntsInvocationId,
		WorkUnitId:   aps.metadata.ParentWorkUnitId,
		ContentType:  contentType,
		ArtifactType: artifactType(path),
	}
}

// contentType gets the content type for the given file
// This is as per https://source.corp.google.com/h/googleplex-android/platform/superproject/main/+/main:tools/tradefederation/core/common_util/com/android/tradefed/result/LogDataType.java
func contentType(path string) string {
	switch filepath.Ext(path) {
	case ".txt", ".ec", ".profdata", ".textproto", ".atr", ".dat", ".INFO", ".DEBUG":
		return "text/plain"
	case ".yaml":
		return "text/yaml"
	case ".json":
		return "application/json"
	case ".uix", ".xml":
		return "text/xml"
	case ".html":
		return "text/html"
	case ".png":
		return "image/png"
	case ".ppm":
		return "image/ppm"
	case ".mp4":
		return "video/mp4"
	case ".ear", ".bits", ".hprof", ".pb", ".trace", ".exec", ".cfg", ".log", ".winscope", ".perfetto-trace":
		return "application/octet-stream"
	case ".zip":
		return "application/zip"
	case ".7z":
		return "application/x-7z-compressed"
	case ".jpeg":
		return "image/jpeg"
	// Note: This includes all zip files ending with .gz including .tar.gz
	case ".gz":
		return "application/gzip"
	case ".csv":
		return "text/csv"
	case ".bmp":
		return "image/bmp"
	default:
		// Default to use mime type
		return strings.Split(mime.TypeByExtension(filepath.Ext(path)), ";")[0]
	}
}

// artifactType gets the artifact type for the given file
func artifactType(path string) string {
	filename := filepath.Base(path)
	if strings.EqualFold(filepath.Ext(filename), ".ec") {
		return "COVERAGE"
	} else if strings.EqualFold(filepath.Ext(filename), ".profdata") {
		return "CLANG_COVERAGE"
	} else if strings.Contains(filename, "device_logcat") {
		return "logcat"
	} else if strings.Contains(filename, "adb_log") {
		return "adb log"
	} else if strings.Contains(filename, "host_log") {
		return "host log"
	} else if strings.Contains(filename, "perfetto") {
		return "perfetto"
	} else if strings.Contains(filename, "xml") {
		return "xml"
	}

	return ""
}

func antsTestStatus(result *api.TestCaseResult) string {
	switch result.Verdict.(type) {
	case *api.TestCaseResult_Pass_:
		if len(result.Errors) > 0 {
			return "assumptionFailure"
		}
		return "pass"
	case *api.TestCaseResult_Fail_:
		return "fail"
	case *api.TestCaseResult_Abort_, *api.TestCaseResult_Crash_:
		return "testError"
	case *api.TestCaseResult_NotRun_:
		return "ignored"
	case *api.TestCaseResult_Skip_:
		return "testSkipped"
	default:
		return "unspecified"
	}
}

func validateAntsPublishRequest(req *api.PublishRequest) error {
	m, err := unpackMetadata(req)
	if err != nil {
		return errors.Wrap(err, "could not unpack metadata")
	}

	if m.GetAntsInvocationId() == "" {
		return fmt.Errorf("ants invocation id is required")
	} else if m.GetParentWorkUnitId() == "" {
		return fmt.Errorf("parent workunit id is required")
	}

	return nil
}

func timeTrack(start time.Time, msg string) {
	elapsed := time.Since(start)
	log.Printf("%s took: %s", msg, elapsed)
}

// unpackMetadata unpacks the Any metadata field into PublishGcsMetadata
func unpackMetadata(req *api.PublishRequest) (*metadata.PublishAntsMetadata, error) {
	var m metadata.PublishAntsMetadata
	if err := req.Metadata.UnmarshalTo(&m); err != nil {
		return &m, fmt.Errorf("improperly formatted input proto metadata: %w", err)
	}
	return &m, nil
}
