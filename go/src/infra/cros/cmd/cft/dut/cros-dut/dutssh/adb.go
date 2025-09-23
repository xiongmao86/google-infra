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
	// Always log these since `adb connect` always returns 0 (even on failure).
	log.Printf("stdout: %s\nstderr: %s", string(stdout), stderr.String())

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
	externalCtx context.Context
	target      string
	adbPath     string
}

func logCurrentProcessMountNamespace() {
	mntNs, _ := os.Readlink("/proc/self/ns/mnt")
	log.Printf("--- Mount namespace for current process (%s) (pid %d) (uid %d) (gid %d) ---", mntNs, os.Getpid(), os.Getuid(), os.Getgid())
	mountinfo, err := os.ReadFile("/proc/self/mountinfo")
	if err != nil {
		log.Printf("could not read mountinfo for current process: %v", err)
		return
	}
	log.Printf("\n%s", string(mountinfo))
	log.Printf("--- End of mount namespace for current process ---")
}

func logAdbServerMountNamespace() {
	// Find adb server process
	output, err := exec.Command("pgrep", "-f", "adb.*fork-server").Output()
	if err != nil {
		// pgrep returns 1 if no processes matched.
		if exitErr, ok := err.(*exec.ExitError); ok && exitErr.ExitCode() == 1 {
			log.Printf("adb server process not found.")
		} else {
			log.Printf("could not find adb server process with pgrep: %v", err)
		}
		return
	}
	pidsStr := strings.TrimSpace(string(output))
	pids := strings.Split(pidsStr, "\n")
	if len(pids) == 0 || pids[0] == "" {
		log.Printf("adb server process not found")
		return
	}

	for _, pidStr := range pids {
		status, err := os.ReadFile(fmt.Sprintf("/proc/%s/status", pidStr))
		if err != nil {
			log.Printf("could not read status for adb server (pid %s): %v", pidStr, err)
			continue
		}
		uid := "N/A"
		gid := "N/A"
		for _, line := range strings.Split(string(status), "\n") {
			if strings.HasPrefix(line, "Uid:") {
				uid = strings.Fields(line)[1]
			}
			if strings.HasPrefix(line, "Gid:") {
				gid = strings.Fields(line)[1]
			}
		}

		mntNs, _ := os.Readlink(fmt.Sprintf("/proc/%s/ns/mnt", pidStr))
		log.Printf("--- Mount namespace for adb server (%s) (pid %s) (uid %s) (gid %s) ---", mntNs, pidStr, uid, gid)
		mountinfo, err := os.ReadFile(fmt.Sprintf("/proc/%s/mountinfo", pidStr))
		if err != nil {
			log.Printf("could not read mountinfo for adb server (pid %s): %v", pidStr, err)
			continue
		}
		log.Printf("\n%s", string(mountinfo))
		log.Printf("--- End of mount namespace for adb server (pid %s) ---", pidStr)
	}
}

// connectWithRetry will attempt to connect to the specified target. It will
// retry a few times if the connection fails.
// TODO(b/443783977) - Switch over to using adb_cmds.go
func connectWithRetry(parentCtx context.Context, adbPath string, target string) error {
	var err error
	var output []byte
	connected := false

	log.Printf("Checking mount namespaces before adb connect...")
	logCurrentProcessMountNamespace()
	logAdbServerMountNamespace()

	// b/440104091: The unix socket for what ever reason takes a bit of time
	// to get started. This can cause `adb connect` to fail if the `adbd` is
	// already running. If we see a failure, we retry a few times.
	for range 5 {
		if err := parentCtx.Err(); err != nil {
			return err
		}
		// Use a short timeout for each attempt.
		ctx, cancel := context.WithTimeout(parentCtx, 10*time.Second)
		cmd := exec.CommandContext(ctx, adbPath, "connect", target)
		log.Printf("Running %+v", cmd.Args)
		output, err = cmd.CombinedOutput()
		cancel()

		// adb connect always returns a zero exit code, so we need to parse stdout.
		// We can't check the error until we've checked the output.
		sout := string(output)
		log.Printf("output: %s", sout)

		if strings.Contains(sout, "connected to") {
			connected = true
			break
		}

		log.Printf("adb connect failed, retrying...")
		select {
		case <-time.After(1 * time.Second):
		case <-parentCtx.Done():
			return parentCtx.Err()
		}
	}

	if !connected {
		log.Printf("adb connect failed, checking mount namespaces...")
		logAdbServerMountNamespace()
		if err != nil {
			return fmt.Errorf("adb connect failed after retries with error: %w. Last output: %s", err, string(output))
		}
		return fmt.Errorf("adb connect failed after retries. Last output: %s", string(output))
	}

	log.Printf("adb connect succeeded, checking mount namespaces...")
	logAdbServerMountNamespace()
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

	if err := connectWithRetry(parentCtx, adbPath, target); err != nil {
		return nil, err
	}

	internalCtx, stop := context.WithCancelCause(parentCtx)
	externalCtx, signalStopped := context.WithCancelCause(context.Background())
	context.AfterFunc(internalCtx, func() {
		var errs []error

		// Canceled means a nil error was passed into `stop`.
		// i.e., an intentional disconnect.
		if err := context.Cause(internalCtx); !errors.Is(err, context.Canceled) {
			errs = append(errs, err)
		}

		if _, err := runCommand(adbPath, "disconnect", target); err != nil {
			errs = append(errs, err)
		}

		signalStopped(errors.Join(errs...))
	})

	c := &ADBClient{parentCtx, internalCtx, stop, externalCtx, target, adbPath}

	// `adb connect` will return success even if the connection is down.
	if !c.IsAlive() {
		c.stop(fmt.Errorf("adb: device is not up"))
		return nil, c.Close()
	}

	if _, err := runCommand(adbPath, "-s", target, "root"); err != nil {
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
	_, err := runCommand(c.adbPath, "-s", c.target, "wait-for-disconnect")
	return err
}

func (c *ADBClient) IsAlive() bool {
	out, err := runCommand(c.adbPath, "-s", c.target, "get-state")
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
	cmd := exec.CommandContext(ctx, client.adbPath, "-s", client.target, "shell")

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
