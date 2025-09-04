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

func mockUser(ctx context.Context, user string) context.Context {
	return auth.WithState(ctx, &authtest.FakeState{
		Identity: identity.Identity(fmt.Sprintf("user:%s", user)),
	})
}

func mockGroupMembership(ctx context.Context, group string) context.Context {
	state := auth.GetState(ctx).(*authtest.FakeState)
	state.IdentityGroups = append(state.IdentityGroups, group)
	return ctx
}

func TestCheckAccess(t *testing.T) {
	t.Parallel()
	ctx := context.Background()

	ftt.Run("Check Access", t, func(t *ftt.Test) {
		t.Run("allow - user in group", func(t *ftt.Test) {
			user := "test@google.com"
			group := []string{"testers"}
			membership := []string{"testers"}
			state := &authtest.FakeState{
				Identity: identity.Identity(fmt.Sprintf("user:%s", user)),
			}
			c := auth.WithState(ctx, state)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			err := checkAccess(c, "SomeRPC", group)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - user not in group", func(t *ftt.Test) {
			user := "test@google.com"
			group := []string{"testers"}
			membership := []string{}
			state := &authtest.FakeState{
				Identity: identity.Identity(fmt.Sprintf("user:%s", user)),
			}
			c := auth.WithState(ctx, state)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			err := checkAccess(c, "SomeRPC", group)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})

		t.Run("allow - CheckFleetTestsPolicy", func(t *ftt.Test) {
			user := "test@google.com"
			group := []string{"testers"}
			membership := []string{}
			state := &authtest.FakeState{
				Identity: identity.Identity(fmt.Sprintf("user:%s", user)),
			}
			c := auth.WithState(ctx, state)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			err := checkAccess(c, "CheckFleetTestsPolicy", group)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("internal error", func(t *ftt.Test) {
			user := "test@google.com"
			group := []string{"testers"}
			membership := []string{}
			state := &authtest.FakeState{
				Identity: identity.Identity(fmt.Sprintf("user:%s", user)),
				Error:    fmt.Errorf("internal error"),
			}
			c := auth.WithState(ctx, state)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			err := checkAccess(c, "SomeRPC", group)
			assert.That(t, status.Code(err), should.Equal(codes.Internal))
		})
	})
}

func TestCheckCronAccessInterceptor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	info := &grpc.UnaryServerInfo{FullMethod: "/ufs.api.v1.cron.Cron/SomeCron"}

	ftt.Run("Check Cron Access", t, func(t *ftt.Test) {
		t.Run("allow - fleet software team", func(t *ftt.Test) {
			user := "test@google.com"
			membership := []string{"mdb/chrome-fleet-software-team"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			_, err := CheckCronAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("allow - distributed fleet platform", func(t *ftt.Test) {
			user := "test@google.com"
			membership := []string{"mdb/chromeos-distributed-fleet-platform"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			_, err := CheckCronAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - not in cron group", func(t *ftt.Test) {
			user := "test@google.com"
			membership := []string{"other-group"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			_, err := CheckCronAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})
	})
}

func TestCheckAccessInterceptor(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	// This RPC is not in the ACL map, so it will default to admin-only.
	info := &grpc.UnaryServerInfo{FullMethod: "/ufs.api.v1.service.UFS/SomeAdminRPC"}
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
			user := "test@google.com"
			membership := []string{"administrators"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			_, err := CheckAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - not admin", func(t *ftt.Test) {
			user := "test@google.com"
			membership := []string{"other-group"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			_, err := CheckAccessInterceptor(c, nil, info, nilHandler)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})
	})
}

func TestCheckAccessWithPath(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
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
			user := "test@google.com"
			membership := []string{"administrators"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			err := CheckAccessWithPath(c, rpcName)
			assert.That(t, status.Code(err), should.Equal(codes.OK))
		})

		t.Run("deny - not admin", func(t *ftt.Test) {
			user := "test@google.com"
			membership := []string{"other-group"}
			c := mockUser(ctx, user)
			for _, m := range membership {
				c = mockGroupMembership(c, m)
			}
			err := CheckAccessWithPath(c, rpcName)
			assert.That(t, status.Code(err), should.Equal(codes.PermissionDenied))
		})
	})
}
