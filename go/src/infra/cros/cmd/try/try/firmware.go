// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package try

import (
	"context"
	"fmt"
	"log"
	"os"
	"strings"

	"github.com/maruel/subcommands"
	"google.golang.org/protobuf/types/known/structpb"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/internal/cmd"
	bb "go.chromium.org/infra/cros/lib/buildbucket"
)

func GetCmdFirmware(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "firmware --branch BRANCH [flags]",
		ShortDesc: "Run a firmware branch builder.",
		CommandRun: func() subcommands.CommandRun {
			c := &firmwareRun{}
			c.cmdRunner = cmd.RealCommandRunner{}
			c.tryRunBase.authOpts = authOpts
			c.addDryrunFlag()
			c.addBranchFlag("")
			c.addProductionFlag()
			c.addPatchesFlag()
			c.addPublishFlag()
			c.tryRunBase.Flags.StringVar(&c.manifestGSPath, "manifest-gs-path", "", "The manifest version to sync to, i.e. gs://chromeos-manifest-versions/buildspecs/86/13324.71.0.xml")
			c.tryRunBase.Flags.BoolVar(&c.bumpVersion, "bump-version", true, "Whether the builder should bump the version. (Only for production builds)")
			return c
		},
	}
}

// firmwareRun tracks relevant info for a given `try firmware` run.
type firmwareRun struct {
	tryRunBase
	propsFile      *os.File
	manifestGSPath string
	bumpVersion    bool
}

// Run provides the logic for a `try firmware` command run.
func (f *firmwareRun) Run(_ subcommands.Application, _ []string, _ subcommands.Env) int {
	f.stdoutLog = log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
	f.stderrLog = log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds)

	ctx := context.Background()

	// Do not create a gerritClient for test structs with a mockClient.
	if f.gerritClient == nil {
		if err := f.createGerritClient(f.authOpts); err != nil {
			f.LogErr("%s", err.Error())
			return CmdError
		}
	}

	// Need to call run first to do LUCI auth / set up other shared constructs.
	if ret, err := f.run(ctx); err != nil {
		f.LogErr("%s", err.Error())
		return ret
	}
	if err := f.validate(ctx); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}

	propsStruct, err := f.bbClient.GetBuilderInputProps(ctx, getFWBuilderFullName(f.branch, !f.production))
	if err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}

	if f.manifestGSPath != "" {
		propsStruct.Fields["$chromeos/cros_source"] = structpb.NewStructValue(&structpb.Struct{
			Fields: map[string]*structpb.Value{
				"syncToManifest": structpb.NewStructValue(&structpb.Struct{
					Fields: map[string]*structpb.Value{
						"manifestGsPath": structpb.NewStringValue(f.manifestGSPath),
					},
				}),
			},
		})
	}
	propsStruct.Fields["bump_version"] = structpb.NewBoolValue(f.bumpVersion)

	skipPublish := !f.publish
	if err := bb.SetProperty(propsStruct, "$chromeos/cros_artifacts.skip_publish", skipPublish); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}

	if len(f.patches) > 0 {
		f.bbAddArgs = append(f.bbAddArgs, patchListToBBAddArgs(f.patches)...)
	}

	var propsFile *os.File
	if f.propsFile != nil {
		propsFile = f.propsFile
	} else {
		propsFile, err = os.CreateTemp("", "input_props")
		if err != nil {
			f.LogErr("%s", err.Error())
			return CmdError
		}
	}
	if err := bb.WriteStructToFile(propsStruct, propsFile); err != nil {
		f.LogErr("%s", errors.Fmt("writing input properties to tempfile: %w", err).Error())
		return UnspecifiedError
	}
	if f.propsFile == nil {
		defer os.Remove(propsFile.Name())
	}
	if f.dryrun {
		bytes, err := os.ReadFile(propsFile.Name())
		if err != nil {
			f.LogErr("Failed to read file %q: %s", propsFile.Name(), err.Error())
			return CmdError
		}
		f.LogOut("properties file %q = %s", propsFile.Name(), string(bytes))
	}
	f.bbAddArgs = append(f.bbAddArgs, "-p", fmt.Sprintf("@%s", propsFile.Name()))

	if err := f.runFirmwareBuilder(ctx); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}
	return Success
}

// validate validates firmware-specific args for the command.
func (f *firmwareRun) validate(ctx context.Context) error {
	if f.branch == "" {
		return errors.New("must provide a firmware branch with --branch")
	}
	if !strings.HasPrefix(f.branch, "firmware-") || !strings.HasSuffix(f.branch, ".B") {
		return fmt.Errorf("provided branch does not look like a firmware branch: %s", f.branch)
	}
	if builderExists, err := f.doesFWBranchHaveBuilder(ctx, f.branch, !f.production); err != nil {
		return err
	} else if !builderExists {
		return fmt.Errorf("firmware builder does not seem to exist for branch %s", f.branch)
	}
	if err := f.tryRunBase.validate(); err != nil {
		return err
	}
	return nil
}

// doesFWBranchHaveBuilder checks whether the given branch has a firmware builder configured.
func (f *firmwareRun) doesFWBranchHaveBuilder(ctx context.Context, branch string, staging bool) (bool, error) {
	bucket := "firmware"
	if staging {
		bucket = "staging"
	}
	allFWBuilders, err := f.bbClient.BBBuilders(ctx, bucket)
	if err != nil {
		return false, errors.Fmt("querying bb for firmware builders: %w", err)
	}
	return sliceContainsStr(allFWBuilders, getFWBuilderFullName(branch, staging)), nil
}

// getFWBuilderFullName finds the full name (<project>/<bucket>/<builder>) for the given firmware branch.
func getFWBuilderFullName(branch string, staging bool) string {
	var bucket, stagingPrefix string
	if staging {
		bucket = "staging"
		stagingPrefix = "staging-"
	} else {
		bucket = "firmware"
	}
	return fmt.Sprintf("chromeos/%s/%s%s-branch", bucket, stagingPrefix, branch)
}

// runFWBuilder creates a firmware build via `bb add`, and reports it to the user.
func (f *firmwareRun) runFirmwareBuilder(ctx context.Context) error {
	builderName := getFWBuilderFullName(f.branch, !f.production)
	_, err := f.bbClient.BBAdd(ctx, f.dryrun, append([]string{builderName}, f.bbAddArgs...)...)
	return err
}
