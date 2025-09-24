// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package misc

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"os"
	"strconv"
	"strings"

	"google.golang.org/protobuf/encoding/prototext"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/models"
	"go.chromium.org/infra/cros/satlab/common/services/build_service"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/common/utils/parser"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
)

// StageAndWriteLocalStableVersion stages a recovery image to partner bucket and writes the associated rv metadata locally.
func StageAndWriteLocalStableVersion(
	ctx context.Context,
	service build_service.IBuildService,
	rv *models.RecoveryVersion,
	path string,
) error {
	fwImageBuildVersion, err := parser.ExtractFwImageBuildVersionFrom(rv.FwImage)
	if err != nil {
		return errors.Fmt("get firmware image build version: %w", err)
	}
	bucket := site.GetGCSImageBucket()
	if bucket == "" {
		return errors.New("GCS_IMAGE_BUCKET not found")
	}
	if rv.DeviceType == site.ChromeOSType {
		// For ChromeOS we want to stage the OS image to the bucket.
		buildVersion := strings.Split(rv.OsImage, "-")[1]
		if _, err := service.StageBuild(ctx, rv.Board, rv.Model, buildVersion, bucket, build_service.Release); err != nil {
			return errors.Fmt("stage stable version image to bucket: %w", err)
		}
	}
	buildArtifact, err := service.StageBuild(ctx, rv.Board, rv.Model, fwImageBuildVersion, bucket, build_service.Firmware)
	if err != nil {
		// Fallback to the release branch for firmware.
		buildArtifact, err = service.StageBuild(ctx, rv.Board, rv.Model, fwImageBuildVersion, bucket, build_service.Release)
		if err != nil {
			return errors.Fmt("stage stable version firmware image to bucket: %w", err)
		}
	}
	// FwImage can be in different locations, staging will return the correct place.
	rv.FwImage = buildArtifact.GetPath()
	if err := WriteLocalStableVersion(rv, path); err != nil {
		return errors.Fmt("write local stable version: %w", err)
	}
	return nil
}

// WriteLocalStableVersion saves a recovery version to the specified directory and creates the directory if necessary.
func WriteLocalStableVersion(recoveryVersion *models.RecoveryVersion, path string) error {
	// Check if recoveryVersions directory is created.
	if _, err := os.Stat(path); err != nil {
		return err
	}
	fname := fmt.Sprintf("%s%s-%s.json", path, recoveryVersion.Board, recoveryVersion.Model)
	if _, err := os.Stat(fname); err != nil {
		// Recovery version file does not exist.
		recoveryVersionList := &models.RecoveryVersionList{
			Versions: []*models.RecoveryVersion{recoveryVersion},
		}
		if err := WriteLocalStableVersionList(recoveryVersionList, fname); err != nil {
			return err
		}
		return nil
	}
	// Recovery version file exist, need to be updated.
	fdata, err := os.ReadFile(fname)
	if err != nil {
		return err
	}
	rvs := &models.RecoveryVersionList{}
	if err := json.Unmarshal([]byte(fdata), rvs); err != nil {
		return errors.Fmt("unmarshal recovery versions: %w", err)
	}
	foundRV := false
	for i, rv := range rvs.Versions {
		if rv.GetDeviceType() == recoveryVersion.DeviceType {
			rvs.Versions[i] = recoveryVersion
			foundRV = true
			break
		}
	}
	if !foundRV {
		rvs.Versions = append(rvs.Versions, recoveryVersion)
	}
	rvsData, err := json.MarshalIndent(rvs, "", " ")
	if err != nil {
		return errors.Fmt("marshal recovery versions: %w", err)
	}
	if err := os.WriteFile(fname, rvsData, 0644); err != nil {
		return errors.Fmt("write updated recovery versions: %w", err)
	}
	fmt.Println("Current Recovery Versions written locally:", string(rvsData))

	return nil
}

// WriteLocalStableVersionList saves a recovery versions list to the specified file.
func WriteLocalStableVersionList(recoveryVersionList *models.RecoveryVersionList, filePath string) error {
	if len(recoveryVersionList.Versions) == 0 {
		return errors.New("empty recovery versions list")
	}
	rvs, err := json.MarshalIndent(recoveryVersionList, "", " ")
	if err != nil {
		return errors.Fmt("marshal recovery versions list: %w", err)
	}
	if os.WriteFile(filePath, rvs, 0644) != nil {
		return errors.Fmt("write recovery versions list: %w", err)
	}
	fmt.Println("Current Recovery Versions list written locally:", string(rvs))

	return nil
}

// StableVersionFromFile reads stable version from file.
func StableVersionFromFile(board string, model string, osType string) (*models.RecoveryVersion, error) {
	fname := fmt.Sprintf("%s%s-%s.json", site.RecoveryVersionDirectory, board, model)
	fdata, err := os.ReadFile(fname)
	if err != nil {
		return &models.RecoveryVersion{}, errors.Fmt("read stable version file: %w", err)
	}
	rvs := &models.RecoveryVersionList{}
	if err := json.Unmarshal(fdata, rvs); err != nil {
		return &models.RecoveryVersion{}, errors.Fmt("unmarshal recovery version list: %w", err)
	}
	if len(rvs.Versions) > 0 {
		for _, rv := range rvs.Versions {
			if rv.GetDeviceType() == osType {
				return rv, nil
			}
		}
		return &models.RecoveryVersion{}, errors.Fmt("cannot find requested os-type %s", osType)
	}
	if osType != site.ChromeOSType {
		return &models.RecoveryVersion{}, errors.Fmt("cannot find stable version in file for os-type %s", osType)
	}
	// Fall back to the old format for classic.
	rv := &models.RecoveryVersion{}
	if err := json.Unmarshal(fdata, rv); err != nil {
		return &models.RecoveryVersion{}, errors.Fmt("unmarshal json: %w", err)
	}
	rv.DeviceType = site.ChromeOSType
	rv.OsImagePath = build_service.CrOSImagePath(board, rv.OsImage)
	return rv, nil
}

// MakeTempFile makes a temporary file.
func MakeTempFile(content string) (string, error) {
	f, err := os.CreateTemp("", "")
	if err != nil {
		return "", errors.Annotate(err, "makeTempFile").Err()
	}
	name := f.Name()
	if err := f.Close(); err != nil {
		return "", errors.Annotate(err, "makeTempFile").Err()
	}
	if err := os.WriteFile(name, []byte(content), 0o077); err != nil {
		return "", errors.Annotate(err, "makeTempFile").Err()
	}
	return name, nil
}

// TrimOutput trims trailing whitespace from command output.
func TrimOutput(output []byte) string {
	if len(output) == 0 {
		return ""
	}
	return strings.TrimRight(string(output), "\n\t")
}

// AskConfirmation asks users a question for Y/N answer.
func AskConfirmation(s string) (bool, error) {
	reader := bufio.NewReader(os.Stdin)
	for {
		fmt.Printf("%s [y/n]: ", s)
		response, err := reader.ReadString('\n')
		if err != nil {
			return false, err
		}
		response = strings.ToLower(strings.TrimSpace(response))
		if response == "y" || response == "yes" || response == "Y" {
			return true, nil
		} else if response == "n" || response == "no" || response == "N" {
			return false, nil
		}
	}
}

// GetEnv is helper to get env variables and falling back if not set.
func GetEnv(key, fallback string) string {
	if value, ok := os.LookupEnv(key); ok {
		return value
	}
	return fallback
}

// BoolVal fetches a bool val from a string. Returns false if unable to parse.
func BoolVal(val string) bool {
	b, err := strconv.ParseBool(val)
	if err != nil {
		return false
	}
	return b
}

// StrTestArgsToMap converts a TestArgs string into map[string]string.
func StrTestArgsToMap(str string) map[string]string {
	res := make(map[string]string)
	for _, s := range strings.Fields(str) {
		keyVal := strings.Split(s, "=")
		if len(keyVal) != 2 {
			fmt.Printf("Warning! Not valid testArgs format. Got %s, want key=value\n", s)
			continue
		}
		res[keyVal[0]] = keyVal[1]
	}
	return res
}

// MapTestArgsToStr converts a TestArgs map into string.
func MapTestArgsToStr(m map[string]string) string {
	res := new(bytes.Buffer)
	for key, val := range m {
		fmt.Fprintf(res, "%s=%s ", key, val)
	}
	return strings.TrimSpace(res.String())
}

// RemovePrefixFromTestArgs removes requested prefix from testArgs key.
// It also removes args without requested prefix.
func RemovePrefixFromTestArgs(m map[string]string, prefix string) map[string]string {
	res := map[string]string{}
	for key, val := range m {
		newKey, found := strings.CutPrefix(key, prefix)
		if !found {
			fmt.Printf("Warning! Not valid testArgs prefix. Got %s, want %s%[1]s\n", key, prefix)
			continue
		}
		res[newKey] = val
	}
	return res
}

func IsCustomBuild(build string) bool {
	return strings.ContainsAny(build, "-_")
}

// TopologyJsonToStr converts PASIT topology in JSON format to string formatted as textproto.
func TopologyJsonToStr(t *ufspb.Pasit) (string, error) {
	data, err := prototext.MarshalOptions{Multiline: true}.Marshal(t.ProtoReflect().Interface())
	if err != nil {
		return "", err
	}
	return string(data), nil
}
