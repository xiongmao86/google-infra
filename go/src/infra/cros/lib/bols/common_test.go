// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package bols

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"
)

// mockCommandExecutor is a mock implementation of the CommandExecutor interface for testing.
type mockCommandExecutor struct {
	t                *testing.T
	commandResponses map[string][]byte
	commandErrors    map[string]error
}

// newMockCommandExecutor creates a new mockCommandExecutor.
func newMockCommandExecutor(t *testing.T) *mockCommandExecutor {
	return &mockCommandExecutor{
		t:                t,
		commandResponses: make(map[string][]byte),
		commandErrors:    make(map[string]error),
	}
}

// RunCommand is the mock implementation of the RunCommand method.
func (m *mockCommandExecutor) RunCommand(ctx context.Context, timeout time.Duration, command string, args ...string) ([]byte, error) {
	cmdString := command + " " + strings.Join(args, " ")
	if err, ok := m.commandErrors[cmdString]; ok {
		return nil, err
	}
	if resp, ok := m.commandResponses[cmdString]; ok {
		return resp, nil
	}
	m.t.Fatalf("unexpected command: %s", cmdString)
	return nil, fmt.Errorf("unexpected command: %s", cmdString)
}

// addResponse adds a canned response for a specific command.
func (m *mockCommandExecutor) addResponse(command string, args []string, response []byte) {
	cmdString := command + " " + strings.Join(args, " ")
	m.commandResponses[cmdString] = response
}

// addError adds a canned error for a specific command.
func (m *mockCommandExecutor) addError(command string, args []string, err error) {
	cmdString := command + " " + strings.Join(args, " ")
	m.commandErrors[cmdString] = err
}
