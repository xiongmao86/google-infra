// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package servod

import (
	"context"
	"testing"

	"github.com/google/go-cmp/cmp"
	"google.golang.org/grpc"

	"go.chromium.org/luci/auth/client/authcli"

	"go.chromium.org/infra/cros/recovery/docker"
	"go.chromium.org/infra/cros/satlab/common/services/ufs"
	ufsModels "go.chromium.org/infra/unifiedfleet/api/v1/models"
	ufsCros "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
	ufsApi "go.chromium.org/infra/unifiedfleet/api/v1/rpc"
)

// FakeUFSClient is a mockUFS client that returns hardcoded data. It can also return bad/non-existent data
type FakeUFSClient struct {
	badData bool
}

// GetMachine returns a hardcoded machine.
// If the fake UFS client calling it was designated to have bad data, instead returns machine with all default fields.
func (f *FakeUFSClient) GetMachine(context.Context, *ufsApi.GetMachineRequest, ...grpc.CallOption) (*ufsModels.Machine, error) {
	if f.badData {
		return &ufsModels.Machine{}, nil
	}

	chromeOsMachine := ufsModels.ChromeOSMachine{
		BuildTarget: "ufsBoard",
		Model:       "ufsModel",
	}

	m := ufsModels.Machine_ChromeosMachine{ChromeosMachine: &chromeOsMachine}

	return &ufsModels.Machine{
		Device: &m,
	}, nil
}

func (c *FakeUFSClient) GetMachineLSE(ctx context.Context, req *ufsApi.GetMachineLSERequest, opts ...grpc.CallOption) (*ufsModels.MachineLSE, error) {
	if c.badData {
		return &ufsModels.MachineLSE{}, nil
	}

	servo := ufsCros.Servo{
		ServoSerial:         "ufsSerial",
		DockerContainerName: "ufsDockerContainerName",
	}

	return &ufsModels.MachineLSE{
		Machines: []string{"ufsAssetId"},
		Lse: &ufsModels.MachineLSE_ChromeosMachineLse{
			ChromeosMachineLse: &ufsModels.ChromeOSMachineLSE{
				ChromeosLse: &ufsModels.ChromeOSMachineLSE_DeviceLse{
					DeviceLse: &ufsModels.ChromeOSDeviceLSE{
						Device: &ufsModels.ChromeOSDeviceLSE_Dut{
							Dut: &ufsCros.DeviceUnderTest{
								Peripherals: &ufsCros.Peripherals{
									Servo: &servo,
								},
							},
						},
					},
				},
			},
		},
	}, nil
}
func (c *FakeUFSClient) UpdateMachineLSE(ctx context.Context, req *ufsApi.UpdateMachineLSERequest, opts ...grpc.CallOption) (*ufsModels.MachineLSE, error) {
	return nil, nil
}

func Test_Setup(t *testing.T) {
	t.Parallel()

	type test struct {
		name          string
		inputCommand  *startServodRun
		outputCommand *startServodRun
		ufsErr        bool
		err           bool
	}

	tests := []test{
		// if a user input host, and doesn't input necessary
		{
			name: "Test_OnlyHost",
			inputCommand: &startServodRun{
				host: "host",
			},
			outputCommand: &startServodRun{
				host:                "satlab-id-host",
				board:               "ufsBoard",
				model:               "ufsModel",
				servoSerial:         "ufsSerial",
				servodContainerName: "ufsDockerContainerName",
				ufsServoSetup:       ufsCros.ServoSetupType_SERVO_SETUP_REGULAR,
				subrailConfig:       "",
			},
		},
		{
			name: "Test_FetchUFSError",
			inputCommand: &startServodRun{
				host: "host",
			},
			outputCommand: &startServodRun{
				host: "satlab-id-host",
			},
			ufsErr: true,
			err:    true,
		},
		{
			name: "Test_OnlyRequiredParameters",
			inputCommand: &startServodRun{
				board:       "board",
				model:       "model",
				servoSerial: "serial",
			},
			outputCommand: &startServodRun{
				board:               "board",
				model:               "model",
				servoSerial:         "serial",
				ufsServoSetup:       ufsCros.ServoSetupType_SERVO_SETUP_REGULAR,
				subrailConfig:       "",
				servodContainerName: "board_model_serial-docker_servod",
			},
		},
		{
			name: "Test_OnlyRequiredParametersAndV4",
			inputCommand: &startServodRun{
				board:       "board",
				model:       "model",
				servoSerial: "serial",
				servoSetup:  "dual_v4",
			},
			outputCommand: &startServodRun{
				board:               "board",
				model:               "model",
				servoSerial:         "serial",
				ufsServoSetup:       ufsCros.ServoSetupType_SERVO_SETUP_DUAL_V4,
				subrailConfig:       "",
				servodContainerName: "board_model_serial-docker_servod",
			},
		},
		{
			name: "Test_OnlyHostWithSpecificContainerName",
			inputCommand: &startServodRun{
				host:                "host",
				servodContainerName: "customContainerName",
			},
			outputCommand: &startServodRun{
				host:                "satlab-id-host",
				board:               "ufsBoard",
				model:               "ufsModel",
				servoSerial:         "ufsSerial",
				servodContainerName: "customContainerName",
				ufsServoSetup:       ufsCros.ServoSetupType_SERVO_SETUP_REGULAR,
				subrailConfig:       "",
			},
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			err := tc.inputCommand.setup(context.Background(), "id", func(ctx context.Context, s string, flags *authcli.Flags) (ufs.UFSClient, error) {
				return &FakeUFSClient{badData: tc.ufsErr}, nil
			})

			if err != nil != tc.err {
				t.Errorf("Expected error: %t, got error: %t, input: %+v", tc.err, err != nil, tc)
			}

			customComparer := cmp.Comparer(func(a, b startServodRun) bool {
				return a.host == b.host &&
					a.board == b.board &&
					a.model == b.model &&
					a.servoSerial == b.servoSerial &&
					a.ufsServoSetup == b.ufsServoSetup &&
					a.subrailConfig == b.subrailConfig &&
					a.servodContainerName == b.servodContainerName &&
					a.noServodProcess == b.noServodProcess &&
					a.useRecMode == b.useRecMode &&
					a.dockerTag == b.dockerTag
			})

			if diff := cmp.Diff(tc.outputCommand, tc.inputCommand, customComparer); diff != "" {
				t.Errorf("%s is difference %s", tc.name, diff)
			}
		})
	}
}

// Test_StartServodContainer tests start a servod container.
func Test_StartServodContainer(t *testing.T) {
	t.Parallel()

	type test struct {
		inputCommand          *startServodRun
		expectedContainerName string
		expectedContainerArgs docker.ContainerArgs
		err                   bool
	}

	tests := []test{
		{
			&startServodRun{host: "eli", board: "board", model: "model", servoSerial: "serial", servodContainerName: "docker_servod", noServodProcess: false},
			"docker_servod",
			*buildServodContainerArgs(ServodContainerOptions{"docker_servod", "board", "model", "serial", true, ufsCros.ServoSetupType_SERVO_SETUP_REGULAR, "", false, ""}),
			false,
		},
		{
			&startServodRun{board: "board", model: "model", servoSerial: "serial", servodContainerName: "docker_servod", noServodProcess: false},
			"docker_servod",
			*buildServodContainerArgs(ServodContainerOptions{"docker_servod", "board", "model", "serial", true, ufsCros.ServoSetupType_SERVO_SETUP_REGULAR, "", false, ""}),
			false,
		},
		{
			&startServodRun{board: "", model: "model", servoSerial: "serial", servodContainerName: "docker_servod", noServodProcess: false},
			"",
			docker.ContainerArgs{},
			true,
		},
		{
			&startServodRun{board: "board", model: "model", servoSerial: "serial", servodContainerName: "docker_servod", noServodProcess: false, dockerTag: "beta"},
			"docker_servod",
			*buildServodContainerArgs(ServodContainerOptions{"docker_servod", "board", "model", "serial", true, ufsCros.ServoSetupType_SERVO_SETUP_REGULAR, "", false, "beta"}),
			false,
		},
	}

	for _, tc := range tests {
		fakeDockerClient := NewFakeDockerClient(false, false)

		err := tc.inputCommand.runOrchestratedCommand(context.Background(), &fakeDockerClient)
		if tc.err && err == nil {
			t.Errorf("Expected an error")
		} else if !tc.err && err != nil {
			t.Errorf("Unexpected err: %v", err)
		}

		if diff := cmp.Diff(fakeDockerClient.runningContainers[tc.expectedContainerName], tc.expectedContainerArgs); diff != "" {
			t.Errorf("Docker container launched with unexpected diff: %s", diff)
		}
	}
}

// TestValidate tests behavior of validate under different user inputs
func Test_Validate(t *testing.T) {
	t.Parallel()

	type test struct {
		inputCommand   *startServodRun
		inputArgs      []string
		expectedOutput *startServodRun
		expectedErr    bool
	}

	tests := []test{
		{&startServodRun{host: ""}, []string{}, nil, true},
		{&startServodRun{host: "satlab-1234-eli"}, []string{}, &startServodRun{host: "satlab-1234-eli"}, false},
		{&startServodRun{host: "satlab-1234-eli"}, []string{"bad"}, nil, true},
		{&startServodRun{board: "board", model: "model", servoSerial: "serial"}, []string{}, &startServodRun{board: "board", model: "model", servoSerial: "serial"}, false},
		{&startServodRun{board: "board", servoSerial: "serial"}, []string{}, &startServodRun{board: "board", servoSerial: "serial"}, false},
	}

	for _, tc := range tests {
		err := tc.inputCommand.validate(tc.inputArgs)
		if tc.expectedErr != (err != nil) {
			t.Errorf("Expected tc to error: %t, but was the opposite for input %+v", tc.expectedErr, tc)
		}

		if !tc.expectedErr {
			if diff := cmp.Diff(tc.inputCommand.host, tc.expectedOutput.host); diff != "" {
				t.Errorf("unexpected diff: %s for input %+v", diff, tc.inputCommand)
			}
		}
	}
}
