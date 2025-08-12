// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package cipd

import (
	"context"
	"fmt"
	"os"
	"path/filepath"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/luci/cipd/client/cipd"
	"go.chromium.org/luci/cipd/common"
	"go.chromium.org/luci/common/errors"
)

type CIPDClient interface {
	Describe(cipdPackageProto *api.CIPDPackage, describeTags, describeRefs bool) (*cipd.InstanceDescription, error)
	FetchInstanceTo(cipdPackageProto *api.CIPDPackage, packageName, instanceId, filePath string) error
}

type CIPD struct {
	ctx       context.Context
	userAgent string
}

func NewCIPDClient(ctx context.Context) *CIPD {
	return &CIPD{
		ctx:       ctx,
		userAgent: "FleetServices: AndroidProvision",
	}
}

// Describe returns information about CIPD package instances.
func (c *CIPD) Describe(cipdPackageProto *api.CIPDPackage, describeTags, describeRefs bool) (*cipd.InstanceDescription, error) {
	clientOptions := cipd.ClientOptions{
		UserAgent: fmt.Sprintf("%s; %s", c.userAgent, cipd.UserAgent),
	}
	if cipdPackageProto.GetServiceUrl() != "" {
		clientOptions.ServiceURL = cipdPackageProto.GetServiceUrl()
	}
	client, err := cipd.NewClientFromEnv(c.ctx, clientOptions)
	if err != nil {
		return nil, errors.Fmt("describe package: %w", err)
	}
	defer client.Close(c.ctx)
	pkgVersion, err := c.getVersion(cipdPackageProto)
	if err != nil {
		return nil, errors.Fmt("describe package: %w", err)
	}
	pin, err := client.ResolveVersion(c.ctx, cipdPackageProto.GetName(), pkgVersion)
	if err != nil {
		return nil, errors.Fmt("describe package: %w", err)
	}
	d, err := client.DescribeInstance(c.ctx, pin, &cipd.DescribeInstanceOpts{DescribeTags: describeTags, DescribeRefs: describeRefs})
	if err != nil {
		return nil, errors.Fmt("describe package: %w", err)
	}
	return d, nil
}

// FetchInstanceTo downloads CIPD package to a given location.
func (c *CIPD) FetchInstanceTo(cipdPackageProto *api.CIPDPackage, packageName, instanceId, filePath string) error {
	clientOptions := cipd.ClientOptions{
		UserAgent: fmt.Sprintf("%s; %s", c.userAgent, cipd.UserAgent),
	}
	if cipdPackageProto.GetServiceUrl() != "" {
		clientOptions.ServiceURL = cipdPackageProto.GetServiceUrl()
	}
	client, err := cipd.NewClientFromEnv(c.ctx, clientOptions)
	if err != nil {
		return errors.Fmt("fetch instance to: %w", err)
	}
	defer client.Close(c.ctx)
	if err := os.MkdirAll(filepath.Dir(filePath), 0755); err != nil {
		return errors.Fmt("fetch instance to: %w", err)
	}
	out, err := os.OpenFile(filePath, os.O_CREATE|os.O_WRONLY, 0666)
	if err != nil {
		return errors.Fmt("fetch instance to: %w", err)
	}
	defer func() {
		out.Close()
	}()
	pin := common.Pin{
		PackageName: packageName,
		InstanceID:  instanceId,
	}
	return client.FetchInstanceTo(c.ctx, pin, out)
}

func (c *CIPD) getVersion(cipdPackageProto *api.CIPDPackage) (string, error) {
	if cipdPackageProto.GetVersionOneof() == nil && cipdPackageProto.GetAndroidPackage() == api.AndroidPackage_GMS_CORE {
		// GMSCore version is latest_stable by default.
		return "latest_stable", nil
	}
	switch v := cipdPackageProto.GetVersionOneof().(type) {
	case *api.CIPDPackage_Ref:
		return cipdPackageProto.GetRef(), nil
	case *api.CIPDPackage_Tag:
		return cipdPackageProto.GetTag(), nil
	case *api.CIPDPackage_InstanceId:
		return cipdPackageProto.GetInstanceId(), nil
	default:
		return "", errors.Fmt("unknown CIPD version type: %T", v)
	}
}
