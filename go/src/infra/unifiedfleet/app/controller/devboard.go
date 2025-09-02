// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package controller

import (
	"context"
	"fmt"
	"strings"

	"github.com/golang/protobuf/proto"
	"google.golang.org/genproto/protobuf/field_mask"
	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/gae/service/datastore"

	"go.chromium.org/infra/libs/skylab/common/heuristics"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	chromeosLab "go.chromium.org/infra/unifiedfleet/api/v1/models/chromeos/lab"
	"go.chromium.org/infra/unifiedfleet/app/model/inventory"
	"go.chromium.org/infra/unifiedfleet/app/model/registration"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

// CreateDUT creates ChromeOSMachineLSE entities for a DUT.
//
// Creates MachineLSE for Devboard
func CreateDevboard(ctx context.Context, machinelse *ufspb.MachineLSE) (*ufspb.MachineLSE, error) {
	f := func(ctx context.Context) error {
		logging.Infof(ctx, "Creating Devboard. Hostname: %s", machinelse.Hostname)

		hc := getHostHistoryClient(machinelse)
		machinelses := []*ufspb.MachineLSE{machinelse}

		// Get machine to get zone and rack info for machinelse table indexing
		machine, err := GetMachine(ctx, machinelse.GetMachines()[0])
		if err != nil {
			return errors.Annotate(err, "Unable to get machine %s", machinelse.GetMachines()[0]).Err()
		}

		// Validate input
		if err := validateCreateMachineLSE(ctx, machinelse, nil, machine); err != nil {
			return errors.Annotate(err, "Validation error - Failed to Create ChromeOSMachineLSEDUT").Err()
		}

		oldMachine := proto.Clone(machine).(*ufspb.Machine)
		machine.ResourceState = ufspb.State_STATE_SERVING
		setOutputField(ctx, machine, machinelse)

		// BatchUpdate DUT and its machine
		if _, err := registration.BatchUpdateMachines(ctx, []*ufspb.Machine{machine}); err != nil {
			return errors.Annotate(err, "Fail to update machine %s", machine.GetName()).Err()
		}
		hc.LogMachineChanges(oldMachine, machine)
		machinelse.ResourceState = ufspb.State_STATE_REGISTERED
		_, err = inventory.BatchUpdateMachineLSEs(ctx, machinelses)
		if err != nil {
			return errors.Annotate(err, "Failed to BatchUpdate MachineLSEs").Err()
		}
		hc.LogMachineLSEChanges(nil, machinelse)

		// Create corresponding device labels
		if err = updateChromeOSDeviceLabels(ctx, hc, &ufspb.ChromeOSDeviceData{LabConfig: machinelse, Machine: machine}, false); err != nil {
			return errors.Annotate(err, "Error creating device labels").Err()
		}

		// Update states
		if err := hc.stUdt.addLseStateHelper(ctx, machinelse, machine); err != nil {
			return err
		}
		return hc.SaveChangeEvents(ctx)
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to create MachineLSE in datastore: %s", err)
		return nil, err
	}
	return machinelse, nil
}

// UpdateDevboard updates a Devboard MachineLSE.
func UpdateDevboard(ctx context.Context, machinelse *ufspb.MachineLSE, mask *field_mask.FieldMask) (*ufspb.MachineLSE, error) {
	for i, f := range mask.GetPaths() {
		if !heuristics.LooksLikeFieldMask(f) {
			return nil, status.Errorf(codes.InvalidArgument, "Update Devboard - mask field #%d %q is not valid", i, f)
		}
	}
	f := func(ctx context.Context) error {
		logging.Infof(ctx, "Updating Devboard. Name: %s", machinelse.GetName())

		hc := getHostHistoryClient(machinelse)

		// Get the existing MachineLSE(Devboard).
		oldMachinelse, err := inventory.GetMachineLSE(ctx, machinelse.GetName())
		if err != nil {
			return errors.Fmt("Failed to get existing MachineLSE: %w", err)
		}
		// Validate that we are updating a Devboard. Will lead to segfault later otherwise.
		if oldMachinelse.GetChromeosMachineLse() == nil || oldMachinelse.GetChromeosMachineLse().GetDeviceLse().GetDevboard() == nil {
			return status.Errorf(codes.Aborted, "%s is not a Devboard. Cannot update", machinelse.GetName())
		}

		// Validate the input. Not passing the update mask as there is a different validation for dut.
		if err := validateUpdateDevboardMachineLSE(ctx, oldMachinelse, machinelse); err != nil {
			return errors.Fmt("Validation error - Failed to update ChromeOSMachineLSEDevboard: %w", err)
		}

		var machine *ufspb.Machine

		// Validate the update mask and process it.
		if mask != nil && len(mask.Paths) > 0 {
			logging.Infof(ctx, "aluo: mask %+v", mask.Paths)
			machine, err = GetMachine(ctx, oldMachinelse.GetMachines()[0])
			if err != nil {
				return errors.Fmt("unable to get machine %s: %w", oldMachinelse.GetMachines()[0], err)
			}
			if err := validateUpdateDevboardMachineLSEMask(mask, machinelse, machine); err != nil {
				return err
			}
			machinelse, err = processUpdateDevboardMachineLSEMask(ctx, proto.Clone(oldMachinelse).(*ufspb.MachineLSE), machinelse, mask)
			if err != nil {
				return err
			}
		} else {
			logging.Infof(ctx, "aluo: full update")
			// Full update, Machines cannot be empty.
			if len(machinelse.GetMachines()) > 0 {
				if len(oldMachinelse.GetMachines()) == 0 {
					return errors.New("Devboard in invalid state. Delete Devboard and recreate")
				}
				if machine, err = GetMachine(ctx, machinelse.GetMachines()[0]); err != nil {
					return err
				}
				// Check if the machines have been changed.
				if machinelse.GetMachines()[0] != oldMachinelse.GetMachines()[0] {
					setOutputField(ctx, machine, machinelse)
				}
			} else {
				// Empty machines field, Invalid update.
				return status.Error(codes.InvalidArgument, "machines field cannot be empty/nil.")
			}
			// Copy state if its not updated.
			if machinelse.GetResourceState() == ufspb.State_STATE_UNSPECIFIED {
				machinelse.ResourceState = oldMachinelse.GetResourceState()
			}
			// Verify LogicalZone
			if err := validateMachineLSELogicalZone(machinelse, machine); err != nil {
				return err
			}
		}

		machinelses := []*ufspb.MachineLSE{machinelse}

		// BatchUpdate devboard
		_, err = inventory.BatchUpdateMachineLSEs(ctx, machinelses)
		if err != nil {
			logging.Errorf(ctx, "Failed to BatchUpdate ChromeOSMachineLSEDevboard %s", err)
			return err
		}
		hc.LogMachineLSEChanges(oldMachinelse, machinelse)

		// Update corresponding device labels
		if err = updateChromeOSDeviceLabels(ctx, hc, &ufspb.ChromeOSDeviceData{LabConfig: machinelse}, true); err != nil {
			return errors.Fmt("Error updating device labels: %w", err)
		}
		if err = updateSchedulingUnitDeviceLabels(ctx, hc, &ufspb.ChromeOSDeviceData{LabConfig: machinelse}, true); err != nil {
			return errors.Fmt("Error updating device labels: %w", err)
		}

		// Update state changes.
		dutState := machinelse.GetResourceState()
		if err := hc.stUdt.updateStateHelper(ctx, dutState); err != nil {
			return err
		} else {
			logging.Infof(ctx, "aluo: update success")
		}
		return hc.SaveChangeEvents(ctx)
	}
	if err := datastore.RunInTransaction(ctx, f, nil); err != nil {
		logging.Errorf(ctx, "Failed to update MachineLSE DUT in datastore: %s", err)
		return nil, errors.Fmt("UpdateDUT - failed transaction: %w", err)
	}
	return machinelse, nil
}

// validateUpdateDevboardMachineLSE validates if a devboard machinelse can be updated in the datastore.
func validateUpdateDevboardMachineLSE(ctx context.Context, oldMachinelse *ufspb.MachineLSE, machinelse *ufspb.MachineLSE) error {
	machine, err := registration.GetMachine(ctx, oldMachinelse.GetMachines()[0])
	if err != nil {
		return errors.Fmt("unable to get machine %s: %w", oldMachinelse.GetMachines()[0], err)
	}
	// Check permission
	if err := util.CheckPermission(ctx, util.InventoriesUpdate, machine.GetRealm()); err != nil {
		return err
	}

	// 1. Check if resources does not exist
	// Aggregate resource to check if machinelse does not exist
	resourcesNotfound := []*Resource{GetMachineLSEResource(machinelse.Name)}
	// Aggregate resource to check if machines does not exist
	for _, machineName := range machinelse.GetMachines() {
		if machineName != "" {
			resourcesNotfound = append(resourcesNotfound, GetMachineResource(machineName))
		}
	}

	// Aggregate resources referenced by the machinelse to check if they do not exist
	if machineLSEPrototypeID := machinelse.GetMachineLsePrototype(); machineLSEPrototypeID != "" {
		resourcesNotfound = append(resourcesNotfound, GetMachineLSEProtoTypeResource(machineLSEPrototypeID))
	}
	if err := ResourceExist(ctx, resourcesNotfound, nil); err != nil {
		//return err //nolint:staticcheck
		return errors.Fmt("%s: %w", machinelse.Name, err)
	}

	// 2. Check if any machine is already associated with another MachineLSE
	// A machine cannot be associated with multiple hosts/machinelses
	for _, machineName := range machinelse.GetMachines() {
		machinelses, err := inventory.QueryMachineLSEByPropertyName(ctx, "machine_ids", machineName, true)
		if err != nil {
			return errors.Fmt("Failed to query machinelses for machine %s: %w", machineName, err)
		}
		if len(machinelses) == 1 && machinelses[0].GetName() != machinelse.Name {
			errorMsg := fmt.Sprintf("Host %s cannot be updated because "+
				"there is another host %s which is referring this machine %s. "+
				"A machine cannot be associated with multiple hosts. "+
				"Please delete the other host and then update this host.\n",
				machinelse.Name, machinelses[0].Name, machineName)
			return status.Error(codes.FailedPrecondition, errorMsg)
		}
		if len(machinelses) > 1 {
			var errorMsg strings.Builder
			errorMsg.WriteString(fmt.Sprintf("More than one host associated "+
				"with the machine %s. Data discrepancy error. Host %s cannot be "+
				"updated because there are other hosts which are referring this "+
				"machine %s. A machine cannot be associated with multiple hosts. ",
				machineName, machinelse.Name, machineName))
			errorMsg.WriteString(fmt.Sprintf("Hosts referring the machine %s:\n", machineName))
			for _, mlse := range machinelses {
				errorMsg.WriteString(mlse.Name + ", ")
			}
			errorMsg.WriteString(fmt.Sprintf("\nPlease delete the hosts and then "+
				"add this host %s.\n", machinelse.Name))
			logging.Errorf(ctx, errorMsg.String())
			return status.Error(codes.FailedPrecondition, errorMsg.String())
		}
	}

	return nil
}

// validateUpdateDevboardMachineLSEMask validates the input mask for the given machineLSE.
//
// Assumes that dut and mask aren't empty. This is because this function is not called otherwise.
func validateUpdateDevboardMachineLSEMask(mask *field_mask.FieldMask, machinelse *ufspb.MachineLSE, machine *ufspb.Machine) error {
	maskSet := make(map[string]struct{}) // Set of all the masks
	for _, path := range mask.Paths {
		maskSet[path] = struct{}{}
	}
	// validate the give field mask
	for _, path := range mask.Paths {
		switch path {
		case util.NamePath:
			return status.Error(codes.InvalidArgument, "validateUpdateDevboardMachineLSEUpdateMask - name cannot be updated, delete and create a new machinelse instead.")
		case "update_time":
			return status.Error(codes.InvalidArgument, "validateUpdateMachineLSEDUTUpdateMask - update_time cannot be updated, it is a output only field.")
		case "machines":
			if machinelse.GetMachines() == nil || len(machinelse.GetMachines()) == 0 || machinelse.GetMachines()[0] == "" {
				return status.Error(codes.InvalidArgument, "machines field cannot be empty/nil.")
			}
		case "logicalZone":
			if err := validateMachineLSELogicalZone(machinelse, machine); err != nil {
				return err
			}
		case "deploymentTicket":
		case "tags":
		case "description":
		case "resourceState":
		case util.DevboardDebuggerPath:
		case util.DevboardGscPath:
		case util.DevboardPoolsPath:
		case util.DevboardPoolsRemovePath:
		case util.DevboardHivePath:
			// valid fields, nothing to validate.
		default:
			return status.Errorf(codes.InvalidArgument, "validateUpdateDevboardMachineLSEMask - unsupported update mask path %q", path)
		}
	}
	return nil
}

// processUpdateDevboardMachineLSEMask process the update mask and returns the machine lse with updated parameters.
func processUpdateDevboardMachineLSEMask(ctx context.Context, oldMachineLse, newMachineLse *ufspb.MachineLSE, mask *field_mask.FieldMask) (*ufspb.MachineLSE, error) {
	oldDevboard := oldMachineLse.GetChromeosMachineLse().GetDeviceLse().GetDevboard()
	newDevboard := newMachineLse.GetChromeosMachineLse().GetDeviceLse().GetDevboard()
	for _, path := range mask.Paths {
		switch path {
		case "machines":
			// Get machine to get zone and rack info for machinelse table indexing
			machine, err := GetMachine(ctx, newMachineLse.GetMachines()[0])
			if err != nil {
				return oldMachineLse, errors.Fmt("Unable to get machine %s: %w", newMachineLse.GetMachines()[0], err)
			}
			oldMachineLse.Machines = newMachineLse.GetMachines()
			// Check permission
			if err := util.CheckPermission(ctx, util.InventoriesUpdate, machine.GetRealm()); err != nil {
				return oldMachineLse, err
			}
			setOutputField(ctx, machine, oldMachineLse)
		case "logicalZone":
			oldMachineLse.LogicalZone = newMachineLse.GetLogicalZone()
		case "deploymentTicket":
			oldMachineLse.DeploymentTicket = newMachineLse.GetDeploymentTicket()
		case "tags":
			if tags := newMachineLse.GetTags(); len(tags) > 0 {
				// Regular tag updates append to the existing tags.
				oldMachineLse.Tags = mergeTags(oldMachineLse.GetTags(), newMachineLse.GetTags())
			} else {
				// Updating tags without any input clears the tags.
				oldMachineLse.Tags = nil
			}
		case "description":
			oldMachineLse.Description = newMachineLse.Description
		case "resourceState":
			// Avoid setting unspecified state.
			if newMachineLse.GetResourceState() != ufspb.State_STATE_UNSPECIFIED {
				oldMachineLse.ResourceState = newMachineLse.GetResourceState()
			}
		case "mlseprototype":
			oldMachineLse.MachineLsePrototype = newMachineLse.GetMachineLsePrototype()
		default:
			if strings.HasPrefix(path, "devboard") {
				processUpdateDevboardMachineLSEDevboardMask(oldDevboard, newDevboard, path)
			}
		}
	}
	// return existing/old machinelse with new updated values.
	return oldMachineLse, nil
}

// processUpdateDevboardMachineLSEDevboardMask process the devboard update mask and returns the machine lse with updated parameters.
func processUpdateDevboardMachineLSEDevboardMask(oldDevboard, newDevboard *chromeosLab.Devboard, path string) {
	switch path {
	// Appends the contents of pools from rpc to the devboard pools.
	case util.DevboardPoolsPath:
		// Append/Clear the pools given.
		if len(newDevboard.GetPools()) > 0 {
			oldDevboard.Pools = util.AppendUniqueStrings(oldDevboard.GetPools(), newDevboard.GetPools()...)
		} else {
			// Clear all the pools assigned if nothing is given.
			oldDevboard.Pools = nil
		}
	// Removes the contents of pools from rpc to the devboard pools.
	case util.DevboardPoolsRemovePath:
		oldPools := oldDevboard.GetPools()
		for _, p := range newDevboard.GetPools() {
			oldPools = util.RemoveStringEntry(oldPools, p)
		}
		oldDevboard.Pools = oldPools
	case util.DevboardDebuggerPath:
		oldDevboard.Debugger = newDevboard.Debugger
	case util.DevboardGscPath:
		oldDevboard.Gsc = newDevboard.Gsc
	case util.DevboardHivePath:
		oldDevboard.Hive = newDevboard.Hive
	}
}
