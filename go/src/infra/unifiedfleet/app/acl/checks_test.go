// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package acl

import (
	"context"
	"fmt"
	"testing"

	"google.golang.org/grpc"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/auth/identity"
	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/server/auth"
	"go.chromium.org/luci/server/auth/authtest"

	"go.chromium.org/infra/unifiedfleet/app/config"
)

var nilHandler = func(ctx context.Context, req any) (any, error) {
	return nil, nil
}

// testContextWithFakeAuthState creates a context for testing with a fake user and group memberships.
func testContextWithFakeAuthState(user string, userGroups []string, err error) context.Context {
	state := &authtest.FakeState{
		Identity:       identity.Identity("user:" + user),
		IdentityGroups: userGroups,
		Error:          err,
	}
	return auth.WithState(context.Background(), state)
}

func TestCheckAccess(t *testing.T) {
	t.Parallel()
	user := "test@google.com"
	requiredGroups := []string{"testers"}
	ftt.Run("Check Access", t, func(t *ftt.Test) {
		t.Run("allow - user in group", func(t *ftt.Test) {
			c := testContextWithFakeAuthState(user, []string{"testers"}, nil)
			err := checkAccess(c, "SomeRPC", requiredGroups)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - user not in group", func(t *ftt.Test) {
			c := testContextWithFakeAuthState(user, []string{}, nil)
			err := checkAccess(c, "SomeRPC", requiredGroups)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})

		t.Run("allow - CheckFleetTestsPolicy", func(t *ftt.Test) {
			c := testContextWithFakeAuthState(user, []string{}, nil)
			err := checkAccess(c, "CheckFleetTestsPolicy", requiredGroups)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("internal error", func(t *ftt.Test) {
			c := testContextWithFakeAuthState(user, []string{}, fmt.Errorf("internal error"))
			err := checkAccess(c, "SomeRPC", requiredGroups)
			assert.That(t, status.Code(err), should.Equal(codes.Internal))
		})
	})
}

func TestCheckCronAccessInterceptor(t *testing.T) {
	t.Parallel()
	info := &grpc.UnaryServerInfo{FullMethod: "/unifiedfleet.api.v1.cron.Cron/SomeCron"}

	ftt.Run("Check Cron Access", t, func(t *ftt.Test) {
		t.Run("allow - fleet software team", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"mdb/chrome-fleet-software-team"}, nil)
			_, err := CheckCronAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("allow - distributed fleet platform", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"mdb/chromeos-distributed-fleet-platform"}, nil)
			_, err := CheckCronAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - not in cron group", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"other-group"}, nil)
			_, err := CheckCronAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})
	})
}

func TestCheckAccessInterceptor(t *testing.T) {
	// Do not run in parallel as this test modifies global state via Register.
	// This RPC is not in the ACL map, so it will default to admin-only.
	info := &grpc.UnaryServerInfo{FullMethod: "/unifiedfleet.api.v1.rpc.Fleet/SomeAdminRPC"}
	Register(&config.Config{
		Acls: []*config.ACL{
			{
				Match:  "SomeAdminRPC",
				Groups: []string{"administrators"},
			},
		},
	})

	ftt.Run("Check Access Interceptor", t, func(t *ftt.Test) {
		t.Run("allow - admin", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"administrators"}, nil)
			_, err := CheckAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - not admin", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"other-group"}, nil)
			_, err := CheckAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})
	})
}

func TestCheckAccessWithPath(t *testing.T) {
	// Do not run in parallel as this test modifies global state via Register.
	// This RPC is not in the ACL map, so it will default to admin-only.
	rpcName := "SomeAdminRPC"
	Register(&config.Config{
		Acls: []*config.ACL{
			{
				Match:  "SomeAdminRPC",
				Groups: []string{"administrators"},
			},
		},
	})

	ftt.Run("Check Access with Path", t, func(t *ftt.Test) {
		t.Run("allow - admin", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"administrators"}, nil)
			err := CheckAccessWithPath(c, rpcName)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - not admin", func(t *ftt.Test) {
			c := testContextWithFakeAuthState("test@google.com", []string{"other-group"}, nil)
			err := CheckAccessWithPath(c, rpcName)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})
	})
}
