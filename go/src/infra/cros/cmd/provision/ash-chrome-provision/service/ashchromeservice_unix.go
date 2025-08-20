// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package ashchromeservice

import (
	"bytes"
	"context"
	"log"
	"os/exec"
	"syscall"
	"time"
)

// runWithTimeout executes a command with a timeout. On Unix-like systems,
// it creates a new process group and kills the entire group on timeout.
func (service *AshChromeService) runWithTimeout(ctx context.Context, timeoutSecs int, printLog bool, command ...string) (stdout string, stderr string, err error) {
	log.Printf("Run command: %v", command)
	ctx, cancel := context.WithTimeout(ctx, time.Duration(timeoutSecs)*time.Second)
	defer cancel()
	var se, so bytes.Buffer
	cmd := exec.CommandContext(ctx, command[0], command[1:]...)
	cmd.Stdout = &so
	cmd.Stderr = &se
	cmd.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}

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
		log.Printf("Command timed out. Attempting to kill process group...")
		if cmd.Process != nil {
			if killErr := syscall.Kill(-cmd.Process.Pid, syscall.SIGKILL); killErr != nil {
				log.Printf("Failed to kill process group: %v", killErr)
			} else {
				log.Printf("Successfully killed process group %d", cmd.Process.Pid)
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
