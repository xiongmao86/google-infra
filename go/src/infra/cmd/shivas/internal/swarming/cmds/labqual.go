// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	"github.com/maruel/subcommands"

	"go.chromium.org/luci/auth/client/authcli"

	//"go.chromium.org/infra/cmd/shivas/site"
	"go.chromium.org/infra/cmd/shivas/site"
)

type LabqualRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	latestVersion bool // uses the latest version of CIPD when scheduling. By default use prod.
	image         string
	osVersion     string
	bbBuilder     string
	bbBucket      string
}

// LabqualCmd contains 'labqual' command specification
var LabqualCmd = &subcommands.Command{
	UsageLine: "labqual",
	ShortDesc: "Run Labqual on the DUT by name",
	LongDesc: `Run Labqual on the DUT by name.
	./shivas labqual <dut_name1> ...
	Schedule a swarming labqual task on the DUT to try to recover/labqual it.`,
	CommandRun: func() subcommands.CommandRun {
		c := &LabqualRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.BoolVar(&c.latestVersion, "latest", false, "Use latest version of CIPD when scheduling. By default use prod.")
		c.Flags.StringVar(&c.image, "image", "", "Image to use for qualification.")
		c.Flags.StringVar(&c.osVersion, "os-version", "", "OS version to use for qualification.")
		c.Flags.StringVar(&c.bbBuilder, "builder", "labqual", "Buildbucket builder to use.")
		c.Flags.StringVar(&c.bbBucket, "bucket", "labpack_runner", "Buildbucket bucket to use.")
		return c
	},
}

// TODO: b/433569601 - Do-nothing method. Implement after crrev.com/c/6879127 is merged
func (c *LabqualRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	//if err := c.innerRun(a, args, env); err != nil {
	//	fmt.Fprintf(a.GetErr(), "%s: %s\n", a.GetName(), err)
	//	return 1
	//}
	return 0
}

/*func (c *LabqualRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	return nil
}
*/
