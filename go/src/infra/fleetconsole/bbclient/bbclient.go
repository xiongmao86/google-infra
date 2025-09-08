// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package bbclient creates a buildbucket client.
package bbclient

import (
	"context"
	"net/http"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/grpc/prpc"
	"go.chromium.org/luci/server/auth"

	"go.chromium.org/infra/libs/skylab/buildbucket"
)

// CreateBBClient creates a buildbucket client.
func CreateBBClient(ctx context.Context) (buildbucket.Client, error) {
	t, err := auth.GetRPCTransport(ctx, auth.AsCredentialsForwarder)
	if err != nil {
		return nil, errors.WrapIf(err, "getting credentials to set up buildbucket client")
	}

	httpClient := &http.Client{
		Transport: t,
	}
	prpcOpts := prpc.Options{}

	client, err := buildbucket.NewClient(ctx, httpClient, &prpcOpts)
	if err != nil {
		return nil, errors.WrapIf(err, "setting up the buildbucket client")
	}
	logging.Infof(ctx, "successfully set up buildbucket client")
	return client, nil
}
