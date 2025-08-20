// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.
package try

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"

	"github.com/maruel/subcommands"
	"google.golang.org/protobuf/encoding/protojson"

	bapipb "go.chromium.org/chromiumos/infra/proto/go/chromite/api"
	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/internal/cmd"
	bb "go.chromium.org/infra/cros/lib/buildbucket"
)

func GetCmdCreateCert(authOpts auth.Options) *subcommands.Command {
	return &subcommands.Command{
		UsageLine: "create_cert --keyring KEYRING  --key-name KEYNAME [flags]",
		ShortDesc: "Create cert for the key in the given keyring.",
		CommandRun: func() subcommands.CommandRun {
			c := &createCertRun{}
			c.cmdRunner = cmd.RealCommandRunner{}
			c.tryRunBase.authOpts = authOpts
			c.addDryrunFlag()
			c.addProductionFlag()
			c.Flags.StringVar(&c.keyring, "keyring", "", "Relevant keyring, e.g. DevPreMPKeys")
			c.Flags.StringVar(&c.keyName, "key-name", "", "Key to create cert for, e.g. kernel_subkey")
			c.Flags.IntVar(&c.bug, "bug", 0, "bug ID to associate with this cert creation, e.g. 318522770.")
			return c
		},
	}
}

type createCertRun struct {
	tryRunBase
	propsFile *os.File
	keyring   string
	keyName   string
	bug       int
}

// Run provides the logic for a `try create_cert` command run.
func (f *createCertRun) Run(_ subcommands.Application, _ []string, _ subcommands.Env) int {
	f.stdoutLog = log.New(os.Stdout, "", log.LstdFlags|log.Lmicroseconds)
	f.stderrLog = log.New(os.Stderr, "", log.LstdFlags|log.Lmicroseconds)

	ctx := context.Background()

	// Need to call run first to do LUCI auth / set up other shared constructs.
	if ret, err := f.run(ctx); err != nil {
		f.LogErr("%s", err.Error())
		return ret
	}
	if err := f.validate(); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}

	keyManagerBuilderName := getKeyManagerBuilderFullName(!f.production)
	propsStruct, err := f.bbClient.GetBuilderInputProps(ctx, keyManagerBuilderName)
	if err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}

	// Set `create_cert_requests` property.
	CreateCertRequest := protojson.Format(&bapipb.CreateCertRequest{
		Keyring: f.keyring,
		KeyName: f.keyName,
	})
	var request any
	if err := json.Unmarshal([]byte(CreateCertRequest), &request); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}
	if err := bb.SetProperty(propsStruct, "create_cert_request", request); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}
	if err := bb.SetProperty(propsStruct, "bug", f.bug); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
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
	f.bbAddArgs = append(f.bbAddArgs, "-p", fmt.Sprintf("@%s", propsFile.Name()))

	if err := f.runKeyManagerBuilder(ctx, keyManagerBuilderName); err != nil {
		f.LogErr("%s", err.Error())
		return CmdError
	}
	return Success
}

// validate validates args for the command.
func (f *createCertRun) validate() error {
	if f.keyring == "" {
		return errors.New("must provide a keyring target with --keyring")
	}
	if f.keyName == "" {
		return errors.New("must provide a key name with --key-name")
	}
	if f.bug == 0 {
		return errors.New("--bug is required.")
	}
	if err := f.tryRunBase.validate(); err != nil {
		return err
	}
	return nil
}

// runKeyManagerBuilder creates a key-manager build via `bb add`, and reports it to the user.
func (f *createCertRun) runKeyManagerBuilder(ctx context.Context, keyManagerBuilderName string) error {
	_, err := f.bbClient.BBAdd(ctx, f.dryrun, append([]string{keyManagerBuilderName}, f.bbAddArgs...)...)
	return err
}
