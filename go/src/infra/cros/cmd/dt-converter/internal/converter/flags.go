// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package converter

import (
	"fmt"
	"strings"
)

// lsnexusFlag is a custom flag type for parsing LSNexus service addresses.
// It allows associating a specific LSNexus address with a DUT name.
// The flag should be provided in the format: <dut-name>=<address>
//
// Example usage on the command line:
// -lsnexus my-dut-name=localhost:9100
// -lsnexus another-dut=127.0.0.1:9200
type lsnexusFlag map[string]string

func (f *lsnexusFlag) String() string {
	return fmt.Sprintf("%v", *f)
}

func (f *lsnexusFlag) Set(value string) error {
	parts := strings.SplitN(value, "=", 2)
	if len(parts) != 2 {
		return fmt.Errorf("invalid format for -lsnexus, expected 'dut-name=address', got %q", value)
	}
	dutName := parts[0]
	address := parts[1]
	if dutName == "" {
		return fmt.Errorf("dut-name cannot be empty in -lsnexus flag")
	}
	if address == "" {
		return fmt.Errorf("address cannot be empty in -lsnexus flag")
	}
	if *f == nil {
		*f = make(map[string]string)
	}
	(*f)[dutName] = address
	return nil
}
