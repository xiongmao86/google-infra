// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package tasks

import (
	b64 "encoding/base64"
	"encoding/json"
	"fmt"
	"log"

	"github.com/google/uuid"
	"github.com/maruel/subcommands"
	"google.golang.org/grpc/metadata"

	"go.chromium.org/luci/auth/client/authcli"
	"go.chromium.org/luci/common/cli"
	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/grpc/prpc"

	"go.chromium.org/infra/cmd/mallet/internal/site"
	"go.chromium.org/infra/cmdsupport/cmdlib"
	"go.chromium.org/infra/cros/recovery/config"
	"go.chromium.org/infra/libs/fleet/device"
	"go.chromium.org/infra/libs/fleet/scheduling/schedulers"
	"go.chromium.org/infra/libs/skylab/buildbucket"
	"go.chromium.org/infra/libs/skylab/common/heuristics"
	"go.chromium.org/infra/libs/skylab/swarming"
	ufsAPI "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

// Recovery subcommand: Recovering the devices.
var CustomProvision = &subcommands.Command{
	UsageLine: "provision DUT1 DUT2 DUT3 ...",
	ShortDesc: "Provision device(s).",
	LongDesc: `Provision device(s).
	This tool allows provide custom OS versions for a provisioning action.

	ChromeOS: os or os-path
		e.g.: provision -latest -os eve-release/R86-13380.0.0 dut1
		e.g.: provision -latest -os-path gs://chromeos-image-archive/eve-release/R86-13380.0.0 dut1
	AndroiOS: os and os-path
		e.g.: provision -android -latest -os 13334867 -os-path android-build/build_explorer/artifacts_list/13334867/brya-trunk_staging-userdebug/brya-ota-13334867.zip dut1
	`,
	CommandRun: func() subcommands.CommandRun {
		c := &customProvisionRun{}
		c.authFlags.Register(&c.Flags, site.DefaultAuthOptions)
		c.envFlags.Register(&c.Flags)
		c.Flags.StringVar(&c.osName, "os", "", "Value from the osVerion field of the stable version. See example in description.")
		c.Flags.StringVar(&c.osPath, "os-path", "", "Value from the osImagePath field of the stable version. See example in description.")
		c.Flags.StringVar(&c.adminSession, "admin-session", "", "Admin session used to group created tasks. By default generated.")
		c.Flags.BoolVar(&c.noReboot, "no-reboot", false, "Prevent reboot during the provision.")
		c.Flags.BoolVar(&c.latest, "latest", false, "Use latest version of CIPD when scheduling. By default no.")
		c.Flags.BoolVar(&c.isAndroid, "android", false, "Target is Anroid device. By default no which mean is chromeOS.")
		return c
	},
}

type customProvisionRun struct {
	subcommands.CommandRunBase
	authFlags authcli.Flags
	envFlags  site.EnvFlags

	osName       string
	osPath       string
	adminSession string
	noReboot     bool
	latest       bool
	isAndroid    bool
}

func (c *customProvisionRun) Run(a subcommands.Application, args []string, env subcommands.Env) int {
	if err := c.innerRun(a, args, env); err != nil {
		cmdlib.PrintError(a, err)
		return 1
	}
	return 0
}

func (c *customProvisionRun) validateInput(args []string) error {
	if len(args) == 0 {
		return errors.New("Validate input: No target unit(s) specified")
	}
	if c.isAndroid && c.osName == "" && c.osPath == "" {
		return errors.New("Validate input: For Android devices, you must specify os and os path.")
	}
	if !c.isAndroid && c.osName != "" && c.osPath != "" {
		return errors.New("Validate input: Both os name and os path are specified, you must specify only one of them at a time.")
	}
	return nil
}

func (c *customProvisionRun) innerRun(a subcommands.Application, args []string, env subcommands.Env) error {
	ctx := cli.GetContext(a, c, env)
	hc, err := buildbucket.NewHTTPClient(ctx, &c.authFlags)
	if err != nil {
		return errors.Fmt("custom provision run: %w", err)
	}
	bc, err := buildbucket.NewClient(ctx, hc, site.DefaultPRPCOptions)
	if err != nil {
		return errors.Fmt("custom provision run: %w", err)
	}
	uc := ufsAPI.NewFleetPRPCClient(&prpc.Client{
		C:       hc,
		Host:    c.envFlags.Env().UFSService,
		Options: site.UFSPRPCOptions,
	})
	md := metadata.Pairs(ufsUtil.Namespace, ufsUtil.OSNamespace)
	ctx = metadata.NewOutgoingContext(ctx, md)
	authOpts, err := c.authFlags.Options()
	if err != nil {
		return errors.Fmt("getting auth opts: %w", err)
	}
	if err := c.validateInput(args); err != nil {
		return errors.Fmt("custom provision run: %w", err)
	}
	// Admin session used to created common tag across created tasks.
	if c.adminSession == "" {
		c.adminSession = uuid.New().String()
	}
	sessionTag := fmt.Sprintf("admin-session:%s", c.adminSession)
	e := c.envFlags.Env()
	v := buildbucket.CIPDProd
	if c.latest {
		v = buildbucket.CIPDLatest
	}
	configuration := b64.StdEncoding.EncodeToString(c.createPlan())
	for _, unit := range args {
		unit = heuristics.NormalizeBotNameToDeviceName(unit)
		deviceInfo, err := device.GetDeviceInfo(ctx, uc, unit)
		if err != nil {
			return errors.Fmt("getting device info for hostname %s: %w", unit, err)
		}
		pools := deviceInfo.Pools
		if len(pools) == 0 {
			return fmt.Errorf("found no pool for device %s", unit)
		}
		sc, err := schedulers.NewSchedukeClientForCLI(ctx, pools[0], authOpts)
		if err != nil {
			return errors.Fmt("initializing Scheduke client: %w", err)
		}
		url, _, err := buildbucket.CreateTask(
			ctx,
			bc,
			sc,
			v,
			&buildbucket.Params{
				UnitName:         unit,
				UnitID:           deviceInfo.ID,
				TaskName:         string(buildbucket.Custom),
				AdminService:     e.AdminService,
				InventoryService: e.UFSService,
				NoMetrics:        false,
				Configuration:    configuration,
				EnableRecovery:   true,
				// We do not update as this is just manual action.
				UpdateInventory: false,
				ExtraTags: []string{
					sessionTag,
					"task:custom_provision",
					site.ClientTag,
					fmt.Sprintf("version:%s", v),
				},
			},
			"mallet",
		)
		if err != nil {
			return errors.Fmt("create provision task: %w", err)
		}
		fmt.Fprintf(a.GetOut(), "Created provision task for %s: %s\n", unit, url)
	}
	fmt.Fprintf(a.GetOut(), "Created tasks: %s\n", swarming.TaskListURLForTags(e.SwarmingService, []string{sessionTag}))
	return nil
}

func (c *customProvisionRun) createPlan() []byte {
	var provisionArgs []string
	var cfg *config.Configuration
	if c.isAndroid {
		if c.osPath != "" && c.osName != "" {
			provisionArgs = append(provisionArgs,
				fmt.Sprintf("os_image_path:%s", c.osPath),
				fmt.Sprintf("os_verion:%s", c.osName))
		}
		cfg = config.AndroidOSProvisionConfig(provisionArgs)
	} else {
		if c.osPath != "" {
			provisionArgs = append(provisionArgs, fmt.Sprintf("os_image_path:%s", c.osPath))
		} else if c.osName != "" {
			provisionArgs = append(provisionArgs, fmt.Sprintf("os_name:%s", c.osName))
		}
		if c.noReboot {
			provisionArgs = append(provisionArgs, "no_reboot")
		}
		cfg = config.ClassicProvisionConfig(provisionArgs)
	}
	if cfg == nil {
		log.Fatalf("Failed to receive configuration!")
	}
	b, err := json.Marshal(cfg)
	if err != nil {
		log.Fatalf("Failed to create JSON config: %v", err)
	}
	return b
}
