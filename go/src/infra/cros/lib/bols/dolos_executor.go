// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package bols

import (
	"context"
	"strings"
	"time"

	"google.golang.org/protobuf/encoding/protojson"

	"go.chromium.org/chromiumos/config/go/test/api/bols"
	"go.chromium.org/luci/common/errors"
)

const (
	dolosCmd = "/usr/bin/doloscmd"
)

// FindDolosUART finds the UART of the Dolos.
func (r *BolsExecutor) FindDolosUart(ctx context.Context, serialCable string) (string, error) {
	const dolosSubCmdFindUart = "find-uartname"
	args := []string{dolosSubCmdFindUart, "--serial", serialCable}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return "", errors.Annotate(err, "find dolos uart: failed to run %s with args %v: %s", dolosCmd, args, string(out)).Err()
	}
	return string(out), nil
}

// GetDolosStatus retrieves the status of a Dolos device.
func (r *BolsExecutor) GetDolosStatus(ctx context.Context, uartname string, serial string) (*bols.GetDolosStatusResponse, error) {
	r.logger.Printf("Executing doloscmd get-status for uartname - %s or serial- %s", uartname, serial)
	const dolosSubCmdGetStatus = "get-status"
	var args []string
	if uartname != "" {
		args = []string{dolosSubCmdGetStatus, "--uartname", uartname}
	} else {
		args = []string{dolosSubCmdGetStatus, "--serial", serial}
	}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return nil, errors.Annotate(err, "doloscmd get-status failed with output %q", string(out)).Err()
	}
	r.logger.Printf("doloscmd get-status output: %s", string(out))
	jsonByte, err := r.extractJSONBytes(string(out))
	r.logger.Printf("doloscmd update-firmware version jsonByte: %s", string(jsonByte))
	if err != nil {
		return nil, errors.Annotate(err, "dolos status failed to retrieve jsonByte").Err()
	}
	var dolosStatus bols.GetDolosStatusResponse
	if err := protojson.Unmarshal(jsonByte, &dolosStatus); err != nil {
		return nil, errors.Annotate(err, "failed to unmarshal dolos status").Err()
	}
	return &dolosStatus, nil
}

// GetDolosVersion retrieves the version of a Dolos device.
func (r *BolsExecutor) GetDolosVersion(ctx context.Context, uartname string, serial string) (string, error) {
	r.logger.Printf("Executing doloscmd version for uartname - %s", uartname)
	r.logger.Printf("Executing doloscmd version for serial - %s", serial)
	const dolosSubCmdVersion = "version"
	var args []string
	if uartname != "" {
		args = []string{dolosSubCmdVersion, "--uartname", uartname}
	} else {
		args = []string{dolosSubCmdVersion, "--serial", serial}
	}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return "", errors.Annotate(err, "doloscmd version failed with output %q", string(out)).Err()
	}
	r.logger.Printf("doloscmd version output: %s", string(out))
	jsonByte, err := r.extractJSONBytes(string(out))
	if err != nil {
		return "", errors.Annotate(err, "dolos version failed to retrieve jsonByte").Err()
	}
	r.logger.Printf("doloscmd version jsonByte: %s", string(jsonByte))
	var decoded bols.GetDolosVersionResponse
	if err := protojson.Unmarshal(jsonByte, &decoded); err != nil {
		return "", errors.Annotate(err, "failed to unmarshal dolos version").Err()
	}
	return decoded.GetVersion(), nil
}

// UpdateDolosVersion will update the Dolos version if version does not match expected one.
func (r *BolsExecutor) UpdateDolosVersion(ctx context.Context, uartname string, serial string, fwVersion string) (string, error) {
	r.logger.Printf("Executing doloscmd update-firmware --firmware_version - %s", fwVersion)

	const dolosSubCmdUpdateVersion = "update-firmware"
	var args []string
	if uartname != "" {
		args = []string{dolosSubCmdUpdateVersion, "--uartname", uartname, "--firmware_version", fwVersion}
	} else {
		args = []string{dolosSubCmdUpdateVersion, "--serial", serial, "--firmware_version", fwVersion}
	}
	out, err := r.Executor.RunCommand(ctx, 20*time.Second, dolosCmd, args...)
	if err != nil {
		return "", errors.Annotate(err, "doloscmd update-firmware version failed with output %q", string(out)).Err()
	}
	r.logger.Printf("doloscmd update-firmware version output: %s", string(out))
	jsonByte, err := r.extractJSONBytes(string(out))
	if err != nil {
		return "", errors.Annotate(err, "dolos version failed to retrieve jsonByte").Err()
	}
	r.logger.Printf("doloscmd version jsonByte: %s", string(jsonByte))
	var decoded bols.UpdateDolosVersionResponse
	if err := protojson.Unmarshal(jsonByte, &decoded); err != nil {
		return "", errors.Annotate(err, "failed to unmarshal dolos updateDolosVersion").Err()
	}
	return decoded.GetVersion(), nil
}

func (r *BolsExecutor) extractJSONBytes(rawOutput string) ([]byte, error) {
	// Convert to string to find JSON boundaries
	outStr := string(rawOutput)

	// Find the start of the JSON object
	jsonStart := strings.LastIndex(outStr, "{")
	if jsonStart == -1 {
		r.logger.Println("ERROR: Could not find the start of the JSON object ({)")
		return nil, errors.New("error parsing string: could not find the start of the JSON object")
	}
	// Find the end of the JSON object
	jsonEnd := strings.LastIndex(outStr, "}")
	if jsonEnd == -1 {
		r.logger.Println("ERROR: Could not find the end of the JSON object (})")
		return nil, errors.New("error parsing string: could not find the end of the JSON object")
	}
	if jsonStart > jsonEnd {
		r.logger.Println("ERROR: Found closing brace } before opening brace {")
		return nil, errors.New("error parsing string: closing brace } before opening brace")
	}
	// Extract the JSON part
	jsonStr := outStr[jsonStart : jsonEnd+1]
	r.logger.Printf("Extracted JSON string: %s\n", jsonStr)

	return []byte(jsonStr), nil
}
