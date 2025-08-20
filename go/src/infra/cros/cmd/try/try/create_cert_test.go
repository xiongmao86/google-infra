// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package try

import (
	"fmt"
	"os"
	"testing"

	"google.golang.org/protobuf/encoding/protojson"

	bapipb "go.chromium.org/chromiumos/infra/proto/go/chromite/api"

	"go.chromium.org/infra/cros/internal/assert"
	"go.chromium.org/infra/cros/internal/cmd"
	bb "go.chromium.org/infra/cros/lib/buildbucket"
)

func TestValidate_createCertRun(t *testing.T) {
	t.Parallel()

	// Test the good workflow
	cmdRunner := fakeBBBuildersRunner("chromeos/staging", []string{"staging-key-manager"})
	f := createCertRun{
		tryRunBase: tryRunBase{
			cmdRunner: cmdRunner,
			bbClient:  bb.NewClient(cmdRunner, nil, nil),
		},
		keyring: "DevPreMPKeys",
		keyName: "kernel_subkey",
		bug:     1337,
	}
	assert.NilError(t, f.validate())

	// No keyring provided.
	f.keyring = ""
	assert.NonNilError(t, f.validate())

	// No keyName provided.
	f.keyring = "DevPreMPKeys"
	f.keyName = ""
	assert.NonNilError(t, f.validate())

	// No bug provided.
	f.bug = 0
	assert.NonNilError(t, f.validate())
}

type createCertTestConfig struct {
	keyring    string
	keyName    string
	dryrun     bool
	production bool
}

func doCreateCertTest(t *testing.T, tc *createCertTestConfig) {
	t.Helper()
	propsFile, err := os.CreateTemp("", "input_props")
	defer os.Remove(propsFile.Name())
	assert.NilError(t, err)

	f := &cmd.FakeCommandRunnerMulti{
		CommandRunners: []cmd.FakeCommandRunner{
			bb.FakeWhichRunner("bb", 0),
			bb.FakeAuthInfoRunner("bb", 0),
			bb.FakeWhichRunner("led", 0),
			bb.FakeAuthInfoRunner("led", 0),
			bb.FakeAuthInfoRunnerSuccessStdout("led", "hardtmad@google.com"),
		},
	}
	expectedBucket := "chromeos/staging"
	expectedBuilder := "staging-key-manager"
	if tc.production {
		expectedBucket = "chromeos/release"
		expectedBuilder = "key-manager"
	}
	f.CommandRunners = append(
		f.CommandRunners,
		*fakeLEDGetBuilderRunner(expectedBucket, expectedBuilder, true),
	)
	expectedAddCmd := []string{"bb", "add", fmt.Sprintf("%s/%s", expectedBucket, expectedBuilder)}
	expectedAddCmd = append(expectedAddCmd, "-t", "tryjob-launcher:hardtmad@google.com")

	expectedAddCmd = append(expectedAddCmd, "-p", fmt.Sprintf("@%s", propsFile.Name()))
	if !tc.dryrun {
		f.CommandRunners = append(f.CommandRunners, bb.FakeBBAddRunner(expectedAddCmd, "12345"))
	}

	r := createCertRun{
		tryRunBase: tryRunBase{
			cmdRunner:  f,
			dryrun:     tc.dryrun,
			production: tc.production,
		},
		propsFile: propsFile,
		keyring:   tc.keyring,
		keyName:   tc.keyName,
		bug:       1337,
	}
	ret := r.Run(nil, nil, nil)
	assert.IntsEqual(t, ret, Success)

	properties, err := bb.ReadStructFromFile(propsFile.Name())
	assert.NilError(t, err)

	// Check that the requests are populated correctly.
	jsonRequest, err := properties.GetFields()["create_cert_request"].GetStructValue().MarshalJSON()
	assert.NilError(t, err)
	var createCertRequest bapipb.CreateCertRequest
	err = protojson.Unmarshal([]byte(jsonRequest), &createCertRequest)
	assert.NilError(t, err)

	assert.StringsEqual(
		t,
		createCertRequest.Keyring,
		tc.keyring,
	)

	assert.StringsEqual(
		t,
		createCertRequest.KeyName,
		tc.keyName,
	)

	bugId := properties.GetFields()["bug"].GetNumberValue()
	assert.IntsEqual(
		t,
		int(bugId),
		1337,
	)
}

func TestCreateCert_dryrun(t *testing.T) {
	t.Parallel()
	doCreateCertTest(t, &createCertTestConfig{
		keyring: "DevPreMPKeys",
		keyName: "kernel_subkey",
		dryrun:  true,
	})
}

func TestCreateCert_production_success(t *testing.T) {
	t.Parallel()
	doCreateCertTest(t, &createCertTestConfig{
		keyring:    "DevPreMPKeys",
		keyName:    "kernel_subkey",
		production: true,
	})
}

func TestCreateCert_staging_success(t *testing.T) {
	t.Parallel()
	doCreateCertTest(t, &createCertTestConfig{
		keyring: "DevPreMPKeys",
		keyName: "kernel_subkey",
	})
}
