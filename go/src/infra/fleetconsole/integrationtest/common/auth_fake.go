// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	ufsUtil "go.chromium.org/infra/unifiedfleet/app/util"
)

// testEnv holds the environment for a single test case ("Before Each").
type userBuilder struct {
	identity    identity.Identity
	permissions []authtest.MockedDatum
}

func NewUserBuilder(name string) *userBuilder {
	return &userBuilder{identity: identity.Identity(name)}
}

func (b *userBuilder) WithRealm(realm string) *userBuilder {
	b.permissions = append(b.permissions, authtest.MockPermission(b.identity, realm, ufsUtil.InventoriesList))
	return b
}

func (b *userBuilder) Build(env *testEnv) {
	env.Ctx = auth.WithState(env.Ctx, &authtest.FakeState{
		Identity: b.identity,
		FakeDB:   authtest.NewFakeDB(b.permissions...),
	})
}
