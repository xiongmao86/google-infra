// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build windows

package ashchromeservice

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os/exec"
	"time"
)

// runWithTimeout executes a command with a timeout. On Windows, it attempts
// to kill the process tree using taskkill command.
// ChromeOS Infra does not run on Windows. This is only to make infra CIPD
// compiler happy on all platforms. Actual functions are not verified.
func (service *AshChromeService) runWithTimeout(ctx context.Context, timeoutSecs int, printLog bool, command ...string) (stdout string, stderr string, err error) {
	log.Printf("Run command: %v", command)
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSecs)*time.Second)
	defer cancel()
	var se, so bytes.Buffer
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdout = &so
	cmd.Stderr = &se
	// SysProcAttr with Setpgid is not available on Windows.
	defer func() {
		stdout = so.String()
		stderr = se.String()
		if printLog {
			if stdout != "" {
				log.Printf("stdout: %s", stdout)
			}
			if stderr != "" {
				log.Printf("stderr: %s", stderr)
			}
		}
	}()
	if err = cmd.Start(); err != nil {
		log.Printf("failed to start cmd: %v", err)
		return
	}
	done := make(chan error, 1)
	go func() {
		done <- cmd.Wait()
	}()
	select {
	case <-ctx.Done():
		log.Printf("Command timed out. Attempting to kill process tree...")
		if cmd.Process != nil {
			// Use taskkill to terminate the process and any children (/T).
			pid := fmt.Sprintf("%d", cmd.Process.Pid)
			killCmd := exec.Command("taskkill", "/F", "/T", "/PID", pid)
			if err := killCmd.Run(); err != nil {
				log.Printf("Failed to kill process tree with taskkill: %v.", err)
			} else {
				log.Printf("Successfully killed process tree for PID %s", pid)
			}
		}
		<-done
		err = ctx.Err()
	case err = <-done:
		log.Printf("command exited.")
	}
	if err != nil {
		log.Printf("error found with cmd: %v", err)
	}
	return
}
