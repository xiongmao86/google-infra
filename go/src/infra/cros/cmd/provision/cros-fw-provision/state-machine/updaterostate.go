// Copyright 2022 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// First step of FirmwareService State Machine. Installs RW firmware.
package state_machine

import (
	"context"
	goerrors "errors"
	"fmt"
	"log"
	"regexp"
	"time"

	"github.com/pkg/errors"

	"go.chromium.org/chromiumos/config/go/test/api"
	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/chromiumos/config/go/test/api/lsnexus"

	firmwareservice "go.chromium.org/infra/cros/cmd/provision/cros-fw-provision/service"
)

// FirmwareUpdateRoState updates firmware with write protection disabled.
type FirmwareUpdateRoState struct {
	service *firmwareservice.FirmwareService
}

// Execute flashes firmware with write-protection disabled using futility.
func (s FirmwareUpdateRoState) Execute(ctx context.Context, log *log.Logger) (*api.FirmwareProvisionResponse, api.InstallResponse_Status, error) {
	// form futility command args based on the request
	var futilityImageArgs []string
	// Detailed Request
	var mainRoPath, ecRoPath string
	var err error

	for _, canUnlockCSME := range []bool{true, false} {
		board := s.service.GetBoard()
		ecRoMetadata, ok := s.service.GetImageMetadata(s.service.GetEcRoPath())
		// Skip EC provisioning on Wilco duts that don't have Chrome ECs. Since there are only 2,
		// hard code them here.
		if ok && board != "drallion" && board != "sarien" {
			// Check for RO_AT_BOOT before downloading images, as /var/tmp may be cleared on reboot.
			out, _, err := firmwareservice.RunDUTCommand(ctx, s.service.DUTServer, time.Minute, "ectool", []string{"flashprotect"}, nil)
			log.Printf("flashprotect: %s %v", out, err)
			roAtBootRe := regexp.MustCompile("Flash protect flags:.*(ro_at_boot)")
			if roAtBootRe.MatchString(out) {
				log.Printf("EC Write protect problem")
				if s.service.LSNexusClient != nil {
					log.Printf("Disable HW WP")
					_, err := s.service.LSNexusClient.StartServod(ctx, &lsnexus.StartServodRequest{
						ReuseExisting: true,
					})
					if err != nil {
						return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, errors.Wrap(err, "failed to start servod (lsnexus)")
					}
					_, err = s.service.LSNexusClient.CallServod(ctx, &lsnexus.CallServodRequest{
						Method:  lsnexus.CallServodRequest_SET,
						Control: "fw_wp_state",
						Args:    []*bols.ServodValue{{Value: &bols.ServodValue_StringValue{StringValue: "force_off"}}},
					})
					if err != nil {
						return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, errors.Wrap(err, "failed to disable hw wp")
					}
				} else {
					log.Printf("LSNexus missing, skipping hw wp disable")
				}
				log.Printf("Reboot EC")
				_, _, err := firmwareservice.RunDUTCommand(ctx, s.service.DUTServer, time.Minute, "sync", []string{"-d", "/var/tmp", "/usr/local/tmp"}, nil)
				if err != nil {
					return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, err
				}
				// Ignore the err, because the ssh connection is expected to break
				firmwareservice.RunDUTCommand(ctx, s.service.DUTServer, time.Minute, "ectool", []string{"reboot_ec"}, nil)
				for range 20 {
					_, _, err := firmwareservice.RunDUTCommand(ctx, s.service.DUTServer, time.Minute, "true", nil, nil)
					if err == nil {
						break
					}
					log.Printf("%s", err)
					time.Sleep(10 * time.Second)
				}
				out, _, err := firmwareservice.RunDUTCommand(ctx, s.service.DUTServer, time.Minute, "ectool", []string{"flashprotect", "now", "disable"}, nil)
				log.Printf("flashprotect after reboot: %s %s", out, err)
				if roAtBootRe.MatchString(out) {
					return nil, api.InstallResponse_STATUS_PRE_PROVISION_SETUP_FAILED, errors.Errorf("EC write protect enabled: %s", out)
				}
			}
			log.Printf("[FW Provisioning: Update RO] extracting EC image to flash")
			ecRoPath, err = firmwareservice.PickAndExtractECImage(ctx, s.service.DUTServer, ecRoMetadata, s.service.GetEcRoPath(), s.service)
			if err != nil {
				return nil, api.InstallResponse_STATUS_DOWNLOADING_FIRMWARE_FAILED, err
			}
			// For SSH, we can simply run `futility ... --ec-image=$EC_IMAGE ...`
			futilityImageArgs = append(futilityImageArgs, []string{fmt.Sprint("--ec_image=", ecRoPath)}...)
		}

		mainRoMetadata, ok := s.service.GetImageMetadata(s.service.GetMainRoPath())
		if ok {
			log.Printf("[FW Provisioning: Update RO] extracting AP image to flash")
			mainRoPath, err = firmwareservice.PickAndExtractMainImage(ctx, s.service.DUTServer, mainRoMetadata, s.service.GetMainRoPath(), s.service)
			if err != nil {
				return nil, api.InstallResponse_STATUS_DOWNLOADING_FIRMWARE_FAILED, err
			}
			futilityImageArgs = append(futilityImageArgs, []string{fmt.Sprint("--image=", mainRoPath)}...)
			hasCSME, err := s.service.CheckForCSMESections(ctx, mainRoPath)
			if err != nil {
				return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, err
			}
			if hasCSME {
				futilityImageArgs = append(futilityImageArgs, "--quirks", "unlock_csme")
			}
		}

		// If EC RW is present, but AP RW is not, and we were going to flash the AP anyway, then run swap_ec_rw on mainRoPath
		// Unless EC-RW is the same image as AP-RO
		ecRwMetadata, ok := s.service.GetImageMetadata(s.service.GetEcRwPath())
		if mainRoPath != "" && s.service.GetMainRwPath() == "" && ok && board != "drallion" && board != "sarien" &&
			s.service.GetMainRoPath() != s.service.GetEcRwPath() {
			log.Printf("[FW Provisioning: Update RO] extracting EC-RW image to flash")
			ecRwPath := ""
			apImageForEcRwPath, err := firmwareservice.PickAndExtractMainImage(ctx, s.service.DUTServer, ecRwMetadata, s.service.GetEcRwPath(), s.service)
			if err != nil {
				if !errors.Is(err, &firmwareservice.ImageNotFoundError{}) {
					return nil, api.InstallResponse_STATUS_DOWNLOADING_FIRMWARE_FAILED, err
				}
				ecRwPath, err = firmwareservice.PickAndExtractECImage(ctx, s.service.DUTServer, ecRwMetadata, s.service.GetEcRwPath(), s.service)
				if err != nil {
					return nil, api.InstallResponse_STATUS_DOWNLOADING_FIRMWARE_FAILED, err
				}
			}
			newMainPath, err := firmwareservice.SwapECRWImage(ctx, s.service.DUTServer, mainRoPath, ecRwPath, apImageForEcRwPath)
			if err != nil {
				return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, err
			}
			if newMainPath != mainRoPath {
				return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, errors.Errorf("newMainPath unexpected, got %q, want %q", newMainPath, mainRoPath)
			}
		}

		if err := s.service.ExtractFirmwareVersions(ctx, false /* WP */, futilityImageArgs, mainRoPath); err != nil {
			return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, err
		}
		if s.service.SkipFlashIfVersionIsCorrect() {
			log.Printf("[FW Provisioning: Update RO] checking versions")
			versions, err := s.service.ActiveFirmwareVersions(ctx)
			if err != nil {
				return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, err
			}
			expected := &firmwareservice.FirmwareVersions{}
			expected.AP.Versions.RO = s.service.ExpectedVersions.AP.Versions.RO
			expected.EC.Versions.RO = s.service.ExpectedVersions.EC.Versions.RO
			// If we are not flashing RW, then verify those also.
			if s.service.GetMainRwPath() == "" {
				expected.AP.Versions.RW = s.service.ExpectedVersions.AP.Versions.RW
				expected.EC.Versions.RW = s.service.ExpectedVersions.EC.Versions.RW
				expected.EC.Versions.RWHash = s.service.ExpectedVersions.EC.Versions.RWHash
			}
			ok, err = s.service.CompareVersions(ctx, versions, expected)
			if err != nil {
				return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, err
			}
			if ok {
				log.Printf("[FW Provisioning: Update RO] Existing version is correct, skipping flashing")
				return nil, api.InstallResponse_STATUS_SUCCESS, nil
			}
		}

		log.Printf("[FW Provisioning: Update RO] flashing RO/RW firmware with futility")
		status, err := s.service.FlashWithFutility(ctx, false /* WP */, futilityImageArgs, mainRoPath, ecRoPath)
		// If the CSME is locked, then try to unlock it
		if status == api.InstallResponse_STATUS_FIRMWARE_CSME_LOCKED && canUnlockCSME {
			err = s.UnlockCSME(ctx)
			if err != nil {
				return nil, api.InstallResponse_STATUS_FIRMWARE_CSME_LOCKED, errors.Wrap(err, "csme unlock failed")
			}
			continue
		}
		if err != nil {
			return nil, status, errors.Wrap(err, "futility failed")
		}

		return nil, api.InstallResponse_STATUS_SUCCESS, nil
	}
	return nil, api.InstallResponse_STATUS_UPDATE_FIRMWARE_FAILED, errors.New("unreachable code reached")
}

func (s FirmwareUpdateRoState) UnlockCSME(ctx context.Context) (retErr error) {
	if s.service.LSNexusClient == nil {
		return errors.New("no LSNexusClient")
	}
	log.Printf("Attempting to unlock CSME via servo")
	_, err := s.service.LSNexusClient.StartServod(ctx, &lsnexus.StartServodRequest{
		ReuseExisting: true,
	})
	if err != nil {
		return errors.Wrap(err, "failed to start servod (lsnexus)")
	}
	tempDir, err := s.service.LSNexusClient.MakeTempDir(ctx, &lsnexus.MakeTempDirRequest{})
	if err != nil {
		return errors.Wrap(err, "failed to create servo temp dir")
	}
	defer func() {
		_, err := s.service.LSNexusClient.RemoveDir(ctx, &lsnexus.RemoveDirRequest{
			Path: tempDir.Path,
		})
		if err != nil {
			retErr = goerrors.Join(retErr, errors.Wrap(err, "failed to delete temp dir"))
		}
	}()
	// Shutdown the DUT, but ignore the err code
	firmwareservice.RunDUTCommand(ctx, s.service.DUTServer, time.Minute, "powerOff", nil, nil)

	tempFile := fmt.Sprintf("%s/bios.bin", tempDir.GetPath())
	log.Printf("Reading BIOS into %s", tempFile)
	out, err := s.service.LSNexusClient.RunFutility(ctx, &lsnexus.RunFutilityRequest{
		Params: []string{"read", tempFile},
	})
	if err != nil {
		return errors.Wrapf(err, "backup fw failed: %s", string(out.GetOutput().GetStderr()))
	}
	log.Printf("Writing BIOS")
	out, err = s.service.LSNexusClient.RunFutility(ctx, &lsnexus.RunFutilityRequest{
		Params: []string{"update", "--quirks=unlock_csme", "-i", tempFile, "--mode=recovery", "--wp=0"},
	})
	if err != nil {
		return errors.Wrapf(err, "update fw failed: %s", string(out.Output.Stderr))
	}
	if err := s.service.WaitForReconnect(ctx); err != nil {
		return errors.Wrap(err, "DUT not avaliable after CSME unlock")
	}
	return nil
}

func (s FirmwareUpdateRoState) Next() ServiceState {
	if s.service.UpdateRw() {
		return FirmwareUpdateRwState(s)
	} else {
		return FirmwarePostInstallState(s)
	}
}

const UpdateRoStateName = "Firmware Update RO"

func (s FirmwareUpdateRoState) Name() string {
	return UpdateRoStateName
}
