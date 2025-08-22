// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsapi "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// TestSubmitATERepairJobsImpl tests the submitATERepairJobsImpl.
func TestSubmitATERepairJobsImpl(t *testing.T) {
	t.Parallel()

	ftt.Run("golden path", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			&ufsapi.ListMachineLSEsResponse{
				MachineLSEs: []*ufspb.MachineLSE{
					{Name: "dut-1"},
					{Name: "dut-2"},
				},
			},
			nil,
		)

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
	})

	ftt.Run("UFS call fails", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			nil,
			fmt.Errorf("UFS call failed"),
		)

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.NotBeNil)
	})

	ftt.Run("UFS returns empty DUTs", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			&ufsapi.ListMachineLSEsResponse{
				MachineLSEs: []*ufspb.MachineLSE{},
			},
			nil,
		)

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
	})
}
