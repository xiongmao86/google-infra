// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package dutssh

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"log"
	"os"
	"os/exec"
	"strings"
	"syscall"
	"time"
)

func runCommand(args ...string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, args[0], args[1:]...)

	var stderr bytes.Buffer
	cmd.Stderr = &stderr

	log.Printf("Running %+v", cmd.Args)
	stdout, err := cmd.Output()
	if err != nil {
		return nil, fmt.Errorf("Failed to run %+v: %w\nstdout: %s\nstderr: %s", cmd.Args, err, string(stdout), stderr.String())
	}

	return stdout, nil
}

type ADBClient struct {
	parentCtx context.Context

	// internalCtx is closed with either the `parentCtx` has closed, or when
	// the `Close()` method is called. This signal is used to disconnect from the
	// target.
	internalCtx context.Context
	// stop is called to begin disconnecting.
	stop context.CancelCauseFunc
	// externalCtx will be closed when ADB has disconnected, and it will contain
	// any errors encountered while disconnecting.
	externalCtx   context.Context
	target        string
	adbPath       string
	serverAddress string
}

func (c *ADBClient) runAdbCommand(args ...string) ([]byte, error) {
	allArgs := append([]string{c.adbPath, "-L", c.serverAddress}, args...)
	return runCommand(allArgs...)
}

// connectToTarget will attempt to connect to the specified target.
func connectToTarget(parentCtx context.Context, adbPath string, serverAddress string, target string) error {
	// Use a short timeout for the attempt.
	ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
	cmd := exec.CommandContext(ctx, adbPath, "-L", serverAddress, "connect", target)
	log.Printf("Running %+v", cmd.Args)
	output, err := cmd.CombinedOutput()
	cancel()

	// adb connect always returns a zero exit code, so we need to parse stdout.
	// We can't check the error until we've checked the output.
	sout := string(output)
	log.Printf("output: %s", sout)

	if !strings.Contains(sout, "connected to") {
		if err != nil {
			return fmt.Errorf("adb connect failed with error: %w. Last output: %s", err, sout)
		}
		return fmt.Errorf("adb connect failed. Last output: %s", sout)
	}

	log.Printf("adb connect succeeded")
	return nil
}

// NewADBClient creates a new ADB client. `parentCtx` will be used to
// automatically close the ADB client. This is useful if `target` is provided
// by a different service.
func NewADBClient(parentCtx context.Context, target string) (*ADBClient, error) {
	adbPath := "adb"
	if path, ok := os.LookupEnv("ADB_PATH"); ok {
		adbPath = path
	}

	tempDir, err := os.MkdirTemp("", "adb-cros-dut.")
	if err != nil {
		return nil, fmt.Errorf("failed to create temp dir for adb server: %w", err)
	}

	// Create a unique temporary directory for the adb server socket.
	// This ensures that each ADBClient instance gets its own isolated adb server,
	// preventing conflicts with other concurrently running tests or processes.
	// In containerized environments, a pre-existing adb server might be running
	// in a different mount namespace. If our process connects to it, that server
	// would not be able to see the unix socket we create for the DUT connection,
	// causing the connection to fail. By creating a unique socket in a temporary
	// directory and using the -L flag, we force adb to start a new server that
	// is guaranteed to be in the same mount namespace as this process.
	serverAddress := fmt.Sprintf("localfilesystem:%s/adb.sock", tempDir)

	internalCtx, stop := context.WithCancelCause(parentCtx)
	externalCtx, signalStopped := context.WithCancelCause(context.Background())
	c := &ADBClient{parentCtx, internalCtx, stop, externalCtx, target, adbPath, serverAddress}

	context.AfterFunc(internalCtx, func() {
		var errs []error
		defer os.RemoveAll(tempDir)

		// Canceled means a nil error was passed into `stop`.
		// i.e., an intentional disconnect.
		if err := context.Cause(internalCtx); !errors.Is(err, context.Canceled) {
			errs = append(errs, err)
		}

		if _, err := c.runAdbCommand("disconnect", target); err != nil {
			errs = append(errs, err)
		}

		// Also kill the server we started.
		if _, err := c.runAdbCommand("kill-server"); err != nil {
			errs = append(errs, err)
		}

		signalStopped(errors.Join(errs...))
	})

	if err := connectToTarget(parentCtx, adbPath, serverAddress, target); err != nil {
		c.stop(err)
		return nil, c.Close()
	}

	if !c.IsAlive() {
		c.stop(fmt.Errorf("adb: device is not up"))
		return nil, c.Close()
	}

	if _, err := c.runAdbCommand("-s", target, "root"); err != nil {
		log.Printf("adb: Failed to switch to root, running user build?")
	}

	return c, nil
}

// Ctx returns a context that will be closed once ADB has been disconnected.
func (s *ADBClient) Ctx() context.Context {
	return s.externalCtx
}

func (c *ADBClient) Close() error {
	c.stop(nil)

	<-c.externalCtx.Done()

	err := context.Cause(c.externalCtx)
	if errors.Is(err, context.Canceled) {
		// signalStopped was called with a nil error.
		return nil
	}
	return err
}

func (c *ADBClient) Wait() error {
	_, err := c.runAdbCommand("-s", c.target, "wait-for-disconnect")
	return err
}

func (c *ADBClient) IsAlive() bool {
	out, err := c.runAdbCommand("-s", c.target, "get-state")
	if err != nil {
		return false
	}
	state := string(out)
	state = strings.TrimSpace(state)
	log.Printf("Got state '%s' for target %s", state, c.target)

	return state == "device"
}

func (c *ADBClient) NewSession(ctx context.Context) (SessionInterface, error) {
	return NewAdbSession(ctx, c)
}

type AdbSession struct {
	client *ADBClient
	cmd    *exec.Cmd
}

func NewAdbSession(ctx context.Context, client *ADBClient) (*AdbSession, error) {
	cmd := exec.CommandContext(ctx, client.adbPath, "-L", client.serverAddress, "-s", client.target, "shell")

	// We want to send a SIGTERM instead of SIGKILL so that adb can clean up
	// the remote process.
	cmd.Cancel = func() error {
		return cmd.Process.Signal(syscall.SIGTERM)
	}

	return &AdbSession{
		client: client,
		cmd:    cmd,
	}, nil
}

func (s *AdbSession) SetStdout(writer io.Writer) {
	s.cmd.Stdout = writer
}

func (s *AdbSession) SetStderr(writer io.Writer) {
	s.cmd.Stderr = writer
}

func (s *AdbSession) SetStdin(reader io.Reader) {
	s.cmd.Stdin = reader
}

func (s *AdbSession) Run(script string) error {
	if err := s.Start(script); err != nil {
		return err
	}
	return s.Close()
}

func (s *AdbSession) Start(script string) error {
	if s.cmd.Process != nil {
		return fmt.Errorf("Command already executed")
	}

	s.cmd.Args = append(s.cmd.Args, script)

	log.Printf("<adb> running %+v", s.cmd.Args)
	if err := s.cmd.Start(); err != nil {
		return fmt.Errorf("<adb> Failed to invoke %+v: %w", s.cmd.Args, err)
	}

	return nil
}

func (s *AdbSession) Close() error {
	if err := s.cmd.Wait(); err != nil {
		return fmt.Errorf("<adb> command %+v failed: %w", s.cmd.Args, err)
	}

	return nil
}

func (s *AdbSession) Output(script string) ([]byte, error) {
	s.cmd.Args = append(s.cmd.Args, script)

	return s.cmd.Output()
}

func (s *AdbSession) StdoutPipe() (io.Reader, error) {
	return s.cmd.StdoutPipe()
}

func (s *AdbSession) StderrPipe() (io.Reader, error) {
	return s.cmd.StderrPipe()
}
