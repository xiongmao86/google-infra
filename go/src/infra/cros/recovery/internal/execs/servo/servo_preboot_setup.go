// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servo

import (
	"context"

	"go.chromium.org/luci/common/errors"

	"go.chromium.org/infra/cros/recovery/internal/execs"
)

func servoSetPrebootDefaultsExec(ctx context.Context, info *execs.ExecInfo) error {

	servod := info.NewServod()

	if err := servod.Set(ctx, "servo_pre_boot_settings", "execute_expect_reboot"); err != nil {
		return errors.Annotate(err, "set servo preboot defaults").Err()
	}
	return nil
}

func init() {
	execs.Register("servo_set_preboot_defaults", servoSetPrebootDefaultsExec)
}
