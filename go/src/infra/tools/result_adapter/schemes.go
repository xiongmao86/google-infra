// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package main

import (
	"fmt"
	"regexp"
	"strings"

	sinkpb "go.chromium.org/luci/resultdb/sink/proto/v1"
)

const (
	gtestScheme  = "gtest"
	pyunitScheme = "pyunit"
	deqpScheme   = "deqp"
	xctestScheme = "xctest"
	flatScheme   = "flat"
	singleScheme = "single"
)

// Regular expression to match the Python test id Format.
// Example test ID: "path.to.my.test_package.GenerateCodeCacheTest.testGenerateCodeCacheModuleBasic"
var pythonTestIDRE = regexp.MustCompile(`^(.+)\.([^.]+)\.([^.]+)$`)

// isKnownScheme returns true if the given scheme name is one that the implementation
// knows to parse.
func isKnownScheme(scheme string) bool {
	switch scheme {
	case gtestScheme, pyunitScheme, deqpScheme, xctestScheme, flatScheme, singleScheme:
		return true
	default:
		return false
	}
}

// parseTestIDAsScheme converts a raw test ID to one suitable for the given ResultDB scheme.
func parseTestIDAsScheme(testID string, scheme string) (*sinkpb.TestIdentifier, error) {
	var structuredTestID *sinkpb.TestIdentifier
	switch scheme {
	case gtestScheme:
		var err error
		_, structuredTestID, err = rewriteGTestID(testID)
		if err != nil {
			return nil, fmt.Errorf("parsing GTest test ID: %w", err)
		}
	case deqpScheme:
		var err error
		structuredTestID, err = parseDEQPTestID(testID)
		if err != nil {
			return nil, fmt.Errorf("parsing dEQP test ID: %w", err)
		}
	case pyunitScheme:
		var err error
		structuredTestID, err = parsePythonUnitTestID(testID)
		if err != nil {
			return nil, fmt.Errorf("parsing Python unit test ID: %w", err)
		}
	case xctestScheme:
		var err error
		structuredTestID, err = parseXCTestID(testID)
		if err != nil {
			return nil, fmt.Errorf("parsing xctext test ID: %w", err)
		}
	case flatScheme:
		structuredTestID = asFlatTestID(testID)
	case singleScheme:
		structuredTestID = singleTestID()
	default:
		return nil, fmt.Errorf("unknown ResultDB scheme %q", scheme)
	}
	return structuredTestID, nil
}

// parseDEQPTestID converts a raw test ID to one suitable for the ResultDB scheme "deqp"
// (for drawElements Quality Program tests).
func parseDEQPTestID(testID string) (*sinkpb.TestIdentifier, error) {
	parts := strings.Split(testID, ".")
	if len(parts) < 2 {
		return nil, fmt.Errorf("dEQP test ID %q does not match expected format (excepted at least a '.')", testID)
	}

	if len(parts) == 2 {
		// E.g. some tests like TestArtifactsFakeTest-info.vendor.
		structuredID := &sinkpb.TestIdentifier{
			CoarseName:         parts[0],
			FineName:           "-",
			CaseNameComponents: []string{parts[1]},
		}
		return structuredID, nil
	}

	// E.g. "dEQP-GLES3.functional.shaders.operator.binary_operator".
	pathToGroup := strings.Join(parts[:len(parts)-2], ".") // E.g. "dEQP-GLES3.functional.shader".
	groupName := parts[len(parts)-2]                       // E.g. "operator"
	caseName := parts[len(parts)-1]                        // E.g. "binary_operator".

	structuredID := &sinkpb.TestIdentifier{
		CoarseName:         pathToGroup,
		FineName:           groupName,
		CaseNameComponents: []string{caseName},
	}
	return structuredID, nil
}

// parsePythonUnitTestID converts a raw test ID to one suitable for the ResultDB scheme "pyunit"
// (for python unit tests).
func parsePythonUnitTestID(testID string) (*sinkpb.TestIdentifier, error) {
	matches := pythonTestIDRE.FindStringSubmatch(testID)

	if len(matches) == 4 {
		packageName := matches[1]
		class := matches[2]
		methodName := matches[3]

		structuredID := &sinkpb.TestIdentifier{
			CoarseName:         packageName,
			FineName:           class,
			CaseNameComponents: []string{methodName},
		}
		return structuredID, nil
	}

	return nil, fmt.Errorf("python unit test ID %q does not match expected format %s", testID, pythonTestIDRE)

}

// parseXCTestID converts a raw test ID to one suitable for the ResultDB scheme "xctest"
// (for XCode tests).
func parseXCTestID(testID string) (*sinkpb.TestIdentifier, error) {
	parts := strings.Split(testID, "/")
	if len(parts) != 2 {
		return nil, fmt.Errorf("xctext test ID %q does not match expected format", testID)
	}

	className := parts[0]
	methodName := parts[1]

	structuredID := &sinkpb.TestIdentifier{
		FineName:           className,
		CaseNameComponents: []string{methodName},
	}
	return structuredID, nil
}

// asFlatTestID converts a raw test ID to one suitable for the scheme "flat".
// This scheme is a fallback scheme for uploading tests from bespoke/escoteric test harnesses
// which do not have their own scheme defined yet.
func asFlatTestID(testID string) *sinkpb.TestIdentifier {
	return &sinkpb.TestIdentifier{
		CaseNameComponents: []string{testID},
	}
}

// singleTestID returns the only test ID possible for the scheme "single".
// There should only be a single test in a module using this scheme.
func singleTestID() *sinkpb.TestIdentifier {
	return &sinkpb.TestIdentifier{
		CaseNameComponents: []string{"*fixture"},
	}
}
