// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"fmt"
	"strconv"
	"strings"

	labapi "go.chromium.org/chromiumos/config/go/test/lab/api"
)

// toIpEndpoint converts a string to a *labapi.IpEndpoint.
// The string should be in the format "address:port".
func toIpEndpoint(addr string) (*labapi.IpEndpoint, error) {
	splitted := strings.Split(addr, ":")
	if len(splitted) != 2 {
		return nil, fmt.Errorf("invalid address format: %s", addr)
	}
	address := splitted[0]
	portStr := splitted[1]
	port, err := strconv.Atoi(portStr)
	if err != nil {
		return nil, fmt.Errorf("invalid port: %s", portStr)
	}
	return &labapi.IpEndpoint{
		Address: address,
		Port:    int32(port),
	}, nil
}

// addLSNexus adds lsnexus endpoints to the args map.
// It returns an error if the args map is nil, the duts list is empty, or the lsnexuses list is empty.
// It also returns an error if the number of lsnexus endpoints is less than the number of duts.
func addLSNexus(args map[string]string, duts []*labapi.Dut, lsNexuses []string) error {
	if args == nil {
		return fmt.Errorf("add lsnexus to params: map is not provided")
	}
	if len(duts) == 0 {
		return fmt.Errorf("add lsnexus to params: no duts provided")
	}
	if len(lsNexuses) == 0 {
		return fmt.Errorf("add lsnexus to params: no lsnexus addresses provided")
	}
	// Index for next chromeOS device.
	i := 0
	for _, dut := range duts {
		addr := dut.GetChromeos().GetSsh().GetAddress()
		if addr == "" {
			continue
		}
		if len(lsNexuses) <= i {
			return fmt.Errorf("add lsnexus to params: try to get addresses %d but total we have only %d", i+1, len(lsNexuses))
		}
		args["lsnexus_"+addr] = lsNexuses[i]
		i++
	}
	return nil
}
