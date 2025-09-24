// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package frontend

import (
	"context"
	"fmt"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufspb_lab "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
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

	ftt.Run("dynamic ATE host DUT", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			&ufsapi.ListMachineLSEsResponse{
				MachineLSEs: []*ufspb.MachineLSE{
					{
						Name: "dut-dynamic",
						Lse: &ufspb.MachineLSE_ChromeosMachineLse{
							ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
								ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
									DeviceLse: &ufspb.ChromeOSDeviceLSE{
										Device: &ufspb.ChromeOSDeviceLSE_Dut{
											Dut: &ufspb_lab.DeviceUnderTest{
												AteHost: "DYNAMIC_ATE_HOST",
											},
										},
									},
								},
							},
						},
					},
				},
			},
			nil,
		)

		submitCalled := false
		submitMobileHarnessJobFunc = func(ctx context.Context, dutName, ateHost string) error {
			submitCalled = true
			assert.Loosely(t, dutName, should.Equal("dut-dynamic"))
			assert.Loosely(t, ateHost, should.Equal("DYNAMIC_ATE_HOST"))
			return nil
		}
		defer func() { submitMobileHarnessJobFunc = submitMobileHarnessJob }()

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
		assert.Loosely(t, submitCalled, should.BeTrue)
	})

	ftt.Run("non-dynamic ATE host DUT", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			&ufsapi.ListMachineLSEsResponse{
				MachineLSEs: []*ufspb.MachineLSE{
					{
						Name: "dut-static",
						Lse: &ufspb.MachineLSE_ChromeosMachineLse{
							ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
								ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
									DeviceLse: &ufspb.ChromeOSDeviceLSE{
										Device: &ufspb.ChromeOSDeviceLSE_Dut{
											Dut: &ufspb_lab.DeviceUnderTest{
												AteHost: "some-host",
											},
										},
									},
								},
							},
						},
					},
				},
			},
			nil,
		)

		submitCalled := false
		submitMobileHarnessJobFunc = func(ctx context.Context, dutName, ateHost string) error {
			submitCalled = true
			return nil
		}
		defer func() { submitMobileHarnessJobFunc = submitMobileHarnessJob }()

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
		assert.Loosely(t, submitCalled, should.BeFalse)
	})

	ftt.Run("mixed ATE host DUTs", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			&ufsapi.ListMachineLSEsResponse{
				MachineLSEs: []*ufspb.MachineLSE{
					{
						Name: "dut-dynamic",
						Lse: &ufspb.MachineLSE_ChromeosMachineLse{
							ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
								ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
									DeviceLse: &ufspb.ChromeOSDeviceLSE{
										Device: &ufspb.ChromeOSDeviceLSE_Dut{
											Dut: &ufspb_lab.DeviceUnderTest{
												AteHost: "DYNAMIC_ATE_HOST",
											},
										},
									},
								},
							},
						},
					},
					{
						Name: "dut-static",
						Lse: &ufspb.MachineLSE_ChromeosMachineLse{
							ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
								ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
									DeviceLse: &ufspb.ChromeOSDeviceLSE{
										Device: &ufspb.ChromeOSDeviceLSE_Dut{
											Dut: &ufspb_lab.DeviceUnderTest{
												AteHost: "some-host",
											},
										},
									},
								},
							},
						},
					},
				},
			},
			nil,
		)

		submitCount := 0
		submitMobileHarnessJobFunc = func(ctx context.Context, dutName, ateHost string) error {
			submitCount++
			assert.Loosely(t, dutName, should.Equal("dut-dynamic"))
			return nil
		}
		defer func() { submitMobileHarnessJobFunc = submitMobileHarnessJob }()

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
		assert.Loosely(t, submitCount, should.Equal(1))
	})

	ftt.Run("UFS pagination", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		gomock.InOrder(
			tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), &ufsapi.ListMachineLSEsRequest{Filter: "hive=ATE_HOSTS_HIVE_NOT_APPLICABLE & state=needs_repair", PageToken: ""}).Return(
				&ufsapi.ListMachineLSEsResponse{
					MachineLSEs:   []*ufspb.MachineLSE{{Name: "dut-1"}},
					NextPageToken: "next",
				},
				nil,
			),
			tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), &ufsapi.ListMachineLSEsRequest{Filter: "hive=ATE_HOSTS_HIVE_NOT_APPLICABLE & state=needs_repair", PageToken: "next"}).Return(
				&ufsapi.ListMachineLSEsResponse{
					MachineLSEs: []*ufspb.MachineLSE{{Name: "dut-2"}},
				},
				nil,
			),
		)

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
	})

	ftt.Run("submit job fails", t, func(t *ftt.Test) {
		tf, validate := newTestFixture(t)
		defer validate()

		tf.MockUFS.EXPECT().ListMachineLSEs(gomock.Any(), gomock.Any()).Return(
			&ufsapi.ListMachineLSEsResponse{
				MachineLSEs: []*ufspb.MachineLSE{
					{
						Name: "dut-dynamic",
						Lse: &ufspb.MachineLSE_ChromeosMachineLse{
							ChromeosMachineLse: &ufspb.ChromeOSMachineLSE{
								ChromeosLse: &ufspb.ChromeOSMachineLSE_DeviceLse{
									DeviceLse: &ufspb.ChromeOSDeviceLSE{
										Device: &ufspb.ChromeOSDeviceLSE_Dut{
											Dut: &ufspb_lab.DeviceUnderTest{
												AteHost: "DYNAMIC_ATE_HOST",
											},
										},
									},
								},
							},
						},
					},
				},
			},
			nil,
		)

		submitMobileHarnessJobFunc = func(ctx context.Context, dutName, ateHost string) error {
			return fmt.Errorf("submit failed")
		}
		defer func() { submitMobileHarnessJobFunc = submitMobileHarnessJob }()

		pusher := &ateRepairJobPusher{ufsClient: tf.MockUFS}
		// The overall cron should succeed even if one job submission fails.
		err := pusher.submitATERepairJobsImpl(tf.C, httptest.NewRecorder())
		assert.Loosely(t, err, should.BeNil)
	})

}
