// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dut_services

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"os/exec"
	"regexp"
	"strings"
	"sync"
	"time"

	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cros/satlab/common/enumeration"
	"go.chromium.org/infra/cros/satlab/common/paths"
	"go.chromium.org/infra/cros/satlab/common/utils/collection"
	"go.chromium.org/infra/cros/satlab/common/utils/executor"
	"go.chromium.org/infra/cros/satlab/satlabrpcserver/utils/constants"
)

const UnknownCCDStatus = "Unknown"

type ListFirmwareCommandResponse struct {
	FwId     string                         `json:"fwid"`
	Model    string                         `json:"model"`
	FwUpdate map[string]*ListFirmwareResult `json:"fw_update"`
}

type ListFirmwareResult struct {
	Host        *Host          `json:"host"`
	Ec          map[string]any `json:"ec"`
	SignatureId string         `json:"signature_id"`
}

type Host struct {
	Versions *HostVersions `json:"versions"`
}

type HostVersions struct {
	RO string `json:"ro"`
	RW string `json:"rw"`
}

type GSCInfo struct {
	GSCSerial     string `json:"gsc_serial"`
	ServoUSBCount int    `json:"servo_usb_count"`
}

// DUTServicesImpl implement details of IDUTServices
type DUTServicesImpl struct {
	// commandExecutor define a interface for executing a command
	commandExecutor executor.IExecCommander
	// subnetSearchRe the regex for parsing the `fping` command.
	// put it in here for testing
	subnetSearchRe *regexp.Regexp
}

func New() (IDUTServices, error) {

	return &DUTServicesImpl{
		commandExecutor: &executor.ExecCommander{},
		subnetSearchRe:  regexp.MustCompile(`(?P<IP>192\.168\.231\.[0-9]+[0-9]*).*`),
	}, nil
}

func (d *DUTServicesImpl) fetchLeasesFile() (map[string]string, error) {
	// List all IPs that we applied.
	out, err := d.commandExecutor.CombinedOutput(exec.Command(
		paths.DockerPath,
		"exec",
		"dhcp",
		"/bin/cat",
		paths.LeasesPath,
	))

	if err != nil {
		return nil, err
	}

	rawData := strings.Split(string(out), "\n")
	ipToMAC := map[string]string{}

	dnsmasqIPIndex := 2
	dnsmasqMACAddressIndex := 1
	for _, row := range rawData {
		fields := strings.Fields(row)
		// Handle valid data
		if len(fields) == 5 {
			IP := fields[dnsmasqIPIndex]
			mac := fields[dnsmasqMACAddressIndex]
			ipToMAC[IP] = mac
		}
	}

	return ipToMAC, nil
}

func (d *DUTServicesImpl) pingDUTs(ctx context.Context, potentialIPs []string) ([]string, error) {
	// Use fping to figure out which IPs are active
	args := []string{"-a", "-t200", "-B1.0", "-r2"}
	args = append(args, potentialIPs...)

	// Use `Output` instead of `CombinedOutput` here
	// because we need to get error code from error.
	out, err := d.commandExecutor.Output(exec.CommandContext(ctx, paths.Fping, args...))

	if err != nil {
		var xerr *exec.ExitError
		ok := errors.As(err, &xerr)
		// For reference:
		// fping will return exit status 1 if some hosts were unreachable.
		// https://fping.org/fping.1.html
		if !ok || xerr.ExitCode() != 1 {
			return []string{}, err
		}
	}

	rawData := strings.Split(string(out), "\n")
	var activeIPs []string

	for _, row := range rawData {
		if d.subnetSearchRe.MatchString(row) {
			matches := d.subnetSearchRe.FindStringSubmatch(row)
			IPIndex := d.subnetSearchRe.SubexpIndex("IP")
			activeIPs = append(activeIPs, matches[IPIndex])
		}
	}

	return activeIPs, nil
}

// GetConnectedIPs get the connected IPs from `dnsmasq.lease`
// and then check the IPs are alive.
func (d *DUTServicesImpl) GetConnectedIPs(ctx context.Context) ([]Device, error) {
	// This will list all IPs from a leases file
	now := time.Now()
	ipToMACMap, err := d.fetchLeasesFile()
	logging.Infof(ctx, "fetch leasees file took %v", time.Since(now))
	if err != nil {
		return []Device{}, err
	}

	// Try to ping the IPs and get the active IPs
	now = time.Now()
	var potentialIPs []string
	for IP := range ipToMACMap {
		potentialIPs = append(potentialIPs, IP)
	}
	activeIPs, err := d.pingDUTs(ctx, potentialIPs)
	logging.Infof(ctx, "ping ips took %v", time.Since(now))
	if err != nil {
		return []Device{}, err
	}

	var result []Device
	var mu sync.Mutex
	now = time.Now()
	var wg sync.WaitGroup
	for _, addr := range activeIPs {
		wg.Add(1)
		go func(addr string) {
			defer wg.Done()
			c, err := executor.NewDeviceConnector(ctx, addr)
			if err != nil {
				logging.Errorf(ctx, "can't establish connection via %s, got an error %s", addr, err.Error())
				mu.Lock()
				result = append(result, Device{
					IP:         addr,
					IsPingable: true,
					MACAddress: ipToMACMap[addr],
				})
				mu.Unlock()
				return
			}

			hasTestImage := c.OS() == executor.ChromeOS
			hasADImage := c.OS() == executor.Android

			mu.Lock()
			result = append(result, Device{
				IP:           addr,
				IsPingable:   true,
				MACAddress:   ipToMACMap[addr],
				HasTestImage: hasTestImage,
				HasADImage:   hasADImage,
				Executor:     c,
			})
			mu.Unlock()
		}(addr)
	}

	for _, addr := range collection.Subtract(potentialIPs, activeIPs, func(a, b string) bool {
		return a == b
	}) {
		mu.Lock()
		result = append(result, Device{
			IP:         addr,
			MACAddress: ipToMACMap[addr],
		})
		mu.Unlock()
	}

	wg.Wait()
	logging.Infof(ctx, "getting ips connection took %v", time.Since(now))

	return result, nil
}

// GetUSBDevicePaths returns all the USBDevices instance of plugged devices
func (d *DUTServicesImpl) GetUSBDevicePaths(_ context.Context) ([]enumeration.USBDevice, error) {
	return enumeration.GetAllServoUSBDevices()
}

func GetBoard(ctx context.Context, e executor.IDeviceExecutor) (string, error) {
	if e == nil {
		return "", fmt.Errorf("error, executor is empty")
	}

	if e.OS() == executor.ChromeOS {
		out, err := e.RunCommand(ctx, constants.GrepLSBReleaseCommand)
		if err != nil {
			logging.Errorf(ctx, "Error executing ssh command: %v", err)
			return "", err
		}

		for _, line := range strings.Split(string(out), "\n") {
			if b, ok := strings.CutPrefix(line, constants.ChromeosReleaseBoard); ok {
				return strings.TrimRight(b, "\n\t"), nil
			}
		}

		logging.Errorf(ctx, "can't find the board from `lsb-release`, output %s", string(out))
		return "", fmt.Errorf("can't find the board from `lsb-release`")
	}

	if e.OS() == executor.Android {
		out, err := e.RunCommand(ctx, "getprop ro.product.name")
		if err != nil {
			logging.Errorf(ctx, "Error executing adb shell command `getprop ro.product.name` on %s, got an error %v", e.Addr(), err)
			return "", err
		}
		return strings.TrimRight(string(out), "\n\t"), nil
	}

	return "", fmt.Errorf("unsupported operating system: %s", e.OS())
}

func GetModel(ctx context.Context, e executor.IDeviceExecutor) (string, error) {
	if e == nil {
		return "", fmt.Errorf("error, executor is empty")
	}

	if e.OS() == executor.ChromeOS {
		for _, cmd := range constants.GetModelCommands {
			out, err := e.RunCommand(ctx, cmd)
			if err != nil {
				continue
			}

			if string(out) != "" {
				// If we find the model isn't empty then we return it.
				return strings.TrimRight(string(out), "\n\t"), nil
			}
		}

		return "", fmt.Errorf("can't get the model information from these commands %v on %s", constants.GetModelCommands, e.Addr())
	}

	if e.OS() == executor.Android {
		out, err := e.RunCommand(ctx, "getprop vendor.device.product.name")
		if err != nil {
			logging.Errorf(ctx, "Error executing adb shell command `getprop vender.device.product.name` on %s, got an error %v", e.Addr(), err)
			return "", err
		}
		return strings.TrimRight(string(out), "\n\t"), nil
	}

	return "", fmt.Errorf("unsupported operating system: %s", e.OS())
}

var CCDStatusRegex = regexp.MustCompile(`State:\s*(\w+)`)

func GetCCDStatus(ctx context.Context, e executor.IDeviceExecutor) string {
	if e == nil {
		return UnknownCCDStatus
	}

	var out []byte
	var err error
	out, err = e.RunCommand(ctx, constants.CCDStatusCommand)
	if err != nil {
		logging.Errorf(ctx, "can't get the ccd status on %s, got an error %v", e.Addr(), err)
		return UnknownCCDStatus
	}
	match := CCDStatusRegex.FindStringSubmatch(string(out))
	if len(match) > 1 {
		return match[1]
	}

	return UnknownCCDStatus
}

func getGSCSerialAndServoUSBCount(ctx context.Context, e executor.IDeviceExecutor) (*GSCInfo, error) {
	var gscInfo GSCInfo

	out, err := e.RunCommand(ctx, constants.GetGSCSerialAndServoUSB)
	if err != nil {
		logging.Infof(ctx, "command '%s'to get gsc serial and servo usb connector failed on %s: %v", constants.GetGSCSerialAndServoUSB, e.Addr(), err)
		return nil, err
	}

	err = json.Unmarshal(out, &gscInfo)
	if err != nil {
		logging.Infof(ctx, "Json decode error while processing gsc serial: %v", err)
		return nil, err
	}
	return &gscInfo, nil
}

func GetServoSerial(ctx context.Context, e executor.IDeviceExecutor, usbDevices []enumeration.USBDevice) (bool, string, error) {
	if e == nil {
		return false, "", fmt.Errorf("can't get the servo serial, the executor is empty")
	}

	gscServoInfo, err := getGSCSerialAndServoUSBCount(ctx, e)
	if err != nil {
		logging.Errorf(ctx, "unable to get gsc serial and servo usb count: %v", err)
		return false, "", err
	}

	if gscServoInfo.GSCSerial == "" {
		logging.Infof(ctx, "gsc serial is empty, cannot determine servo serial")
		return false, "", nil
	}

	// Check if there are any servo connections found
	if gscServoInfo.ServoUSBCount > 0 {
		device, err := enumeration.FindServoFromDUT(gscServoInfo.GSCSerial, usbDevices)
		if err != nil {
			logging.Infof(ctx, "found servo connection but not detected on cr50/ti50 (serial:%s) port for %s : %v", gscServoInfo.GSCSerial, e.Addr(), err)
			return true, "", nil
		}
		logging.Infof(ctx, "detected servo connection with serial %s: cr50/ti50 (serial:%s) port for %s ", device.Serial, gscServoInfo.GSCSerial, e.Addr())
		return true, device.Serial, nil
	}

	return false, "", nil
}
