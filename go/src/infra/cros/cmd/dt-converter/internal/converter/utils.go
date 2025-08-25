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
