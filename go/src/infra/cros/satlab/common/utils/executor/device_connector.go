// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"regexp"
	"strings"
	"time"

	"golang.org/x/crypto/ssh"

	"go.chromium.org/luci/common/logging"
)

// timeout the maximum timeout that we try to wait for establishing the connection
const timeout = time.Second * 10

// retryDelay is the delay used for making for SSH connection
const retryDelay = time.Second

type Platform string

const (
	ChromeOS Platform = "chromeOS"
	Android  Platform = "android"
	Unknown  Platform = "unknown"
)

// IDeviceExecutor is an interface that a user can use it
// run a command via ChromeOS or Android Desktop device
type IDeviceExecutor interface {
	// RunCommand run a command via the executor
	RunCommand(ctx context.Context, cmd string) ([]byte, error)

	// Close closes the connection
	Close() error

	// OS gets the which platform that executor is connected
	OS() Platform

	// Addr the IP address that the executor is connected
	Addr() string

	// setOS after checking the platform, we want to have
	// a function to set the platform OS
	setOS(os Platform)
}

// connectionResult the structure used for creating a connector.
type connectionResult struct {
	connector IDeviceExecutor
	err       error
	method    string
}

// NewDeviceConnector attempts to establish a connection to a device via ADB or SSH, returning an IDeviceExecutor interface.
//
// We try to establish the SSH and ADB connection at the same time. If either one connects
// successfully and passes the checking (ChromeOS checks the `lsb-release`, Android Desktop checks
// ro.hardware), we will return that connector.
func NewDeviceConnector(ctx context.Context, addr string) (IDeviceExecutor, error) {
	logging.Infof(ctx, "try to make a connector via %s", addr)
	resultCh := make(chan connectionResult)
	ctxWithTimeout, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	go func() {
		connector, err := tryADBConnect(ctxWithTimeout, addr)
		if err != nil {
			resultCh <- connectionResult{connector: nil, err: err, method: "adb"}
			return
		}

		if connector != nil {
			out, err := connector.RunCommand(ctxWithTimeout, "getprop ro.hardware")
			if err == nil && strings.Contains(string(out), "android-desktop") {
				connector.setOS(Android)
				resultCh <- connectionResult{connector: connector, err: nil, method: "adb"}
				return
			}
		}

		resultCh <- connectionResult{connector: nil, err: fmt.Errorf("can get the adb client, but it is not a android-desktop"), method: "adb"}
	}()

	go func() {
		connector, err := trySSHConnect(ctxWithTimeout, addr)
		if err != nil {
			resultCh <- connectionResult{connector: nil, err: err, method: "ssh"}
			return
		}

		if connector != nil {
			out, err := connector.RunCommand(ctxWithTimeout, "timeout 2 cat /etc/lsb-release")
			match, _ := regexp.MatchString(`(?i)chromeos_release_track=testimage-channel`, string(out))
			if err == nil && match {
				connector.setOS(ChromeOS)
				resultCh <- connectionResult{connector: connector, err: nil, method: "ssh"}
				return
			}
		}

		resultCh <- connectionResult{connector: nil, err: fmt.Errorf("can get the ssh client, but it is not a test-image"), method: "ssh"}
	}()

	var lastError error

	for range 2 {
		result := <-resultCh
		if result.err == nil {
			return result.connector, nil
		}
		lastError = result.err
		logging.Errorf(ctx, "Failed to connect to %s using %s: %v", addr, result.method, result.err)
	}

	return nil, fmt.Errorf("failed to connect to %s: %w", addr, lastError)
}

// tryADBConnect try to connect to the device on the IP address via `adb`
func tryADBConnect(ctx context.Context, addr string) (IDeviceExecutor, error) {
	cmd := exec.CommandContext(ctx, "adb", "connect", addr)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("adb connect failed: %w, output: %s", err, out)
	}

	adb := &ADBConnector{addr: addr, executor: &ExecCommander{}, os: Unknown}
	adb.loginAsRoot(ctx)
	return adb, nil
}

// sshKey the path of private key for connecting the DUT.
const sshKey = "/home/moblab/.ssh/testing_rsa"

// trySSHConnect try to connect to the device on the IP address via `ssh`
func trySSHConnect(ctx context.Context, addr string) (IDeviceExecutor, error) {
	signer, err := readSSHKey(sshKey)
	if err != nil {
		return nil, fmt.Errorf("failed to read SSH key: %w", err)
	}

	config := &ssh.ClientConfig{
		User: "root",
		Auth: []ssh.AuthMethod{
			ssh.PublicKeys(signer),
		},
		HostKeyCallback: ssh.InsecureIgnoreHostKey(),
		Timeout:         timeout,
	}

	client, err := connectSSH(ctx, fmt.Sprintf("%s:%d", addr, 22), config, 1)
	if err != nil {
		return nil, fmt.Errorf("ssh connect failed: %w", err)
	}

	return &SSHConnector{client: client, addr: addr, os: Unknown}, nil
}

// SSHConnector that uses for keeping the `ssh.Client` and reuse
// it on running a command
type SSHConnector struct {
	client *ssh.Client
	addr   string
	os     Platform
}

// RunCommand the implement of running a command via SSH
func (s *SSHConnector) RunCommand(ctx context.Context, cmd string) ([]byte, error) {
	session, err := s.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("can't open SSH session: %w", err)
	}
	defer session.Close()

	// tie session lifetime to context
	go func() {
		<-ctx.Done()
		err := session.Signal(ssh.SIGKILL)
		if err != nil {
			return
		} // or session.Close()
	}()

	out, err := session.CombinedOutput(cmd)
	return out, err
}

// Close the implement of closing the connection
func (s *SSHConnector) Close() error {
	if err := s.client.Close(); err != nil {
		return err
	}

	return nil
}

// OS returns which platform we are connected
func (s *SSHConnector) OS() Platform {
	return s.os
}

// Addr returns which IP address we are connected
func (s *SSHConnector) Addr() string {
	return s.addr
}

// setOS set the platform
func (s *SSHConnector) setOS(os Platform) {
	s.os = os
}

type ADBConnector struct {
	addr     string
	executor IExecCommander
	isRoot   bool
	os       Platform
}

// RunCommand the implement of running a command via ADB
func (a *ADBConnector) RunCommand(ctx context.Context, cmd string) ([]byte, error) {
	if !a.isRoot {
		a.loginAsRoot(ctx)
	}
	command := exec.CommandContext(ctx, "adb", "-s", a.addr, "shell", cmd)
	return a.executor.CombinedOutput(command)
}

// Close the implement of closing the connection
func (a *ADBConnector) Close() error {
	cmd := exec.Command("adb", "disconnect", a.addr)
	if _, err := a.executor.CombinedOutput(cmd); err != nil {
		return err
	}
	return nil
}

// Addr returns which IP address we are connected
func (a *ADBConnector) Addr() string {
	return a.addr
}

// setOS set the platform
func (a *ADBConnector) setOS(os Platform) {
	a.os = os
}

// loginAsRoot send a command to login as root via adb
func (a *ADBConnector) loginAsRoot(ctx context.Context) {
	if a.isRoot {
		return
	}

	// Check if the adb is already root
	command := exec.CommandContext(ctx, "adb", "-s", a.addr, "shell", "whoami")
	out, err := a.executor.CombinedOutput(command)
	if err != nil {
		logging.Errorf(ctx, "can't get `whoami` as root via `adb` on %s, got an error %w", a.addr, err)
		return
	}
	logging.Infof(ctx, "run the command `whoami`, got an output: %s", out)
	if string(out) == "root" {
		a.isRoot = true
		return
	}

	// login as root
	command = exec.CommandContext(ctx, "adb", "-s", a.addr, "root")
	if _, err := a.executor.CombinedOutput(command); err != nil {
		logging.Errorf(ctx, "can't login as root via `adb` on %s, got an error %w", a.addr, err)
	}
	a.isRoot = true
}

// OS returns which platform we are connected
func (a *ADBConnector) OS() Platform {
	return a.os
}

// connectSSH makes a SSH connection on the IP address
func connectSSH(ctx context.Context, IP string, config *ssh.ClientConfig, retry int) (*ssh.Client, error) {
	// use the timeout from constant value because we don't want to wait forever.
	timeout := timeout
	// Check if the timeout was set and use it.
	if config.Timeout.Abs().Microseconds() > 0 {
		timeout = config.Timeout
	}
	ctxWithTimeout, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()

	clientCh := make(chan *ssh.Client, 1)
	done := make(chan struct{}, 1)
	for range retry + 1 {
		go func() {
			client, err := ssh.Dial("tcp", IP, config)
			if err != nil {
				logging.Errorf(ctx, "Can't create a ssh client %w", err)
				return
			}

			// As the ssh.Dial is a blocking operation
			// If the context is done or some channel has
			// already returned the client. It shouldn't
			// send the client back again as the client
			// channel is closed.
			select {
			case <-ctx.Done():
				if err := client.Close(); err != nil {
					// we can't do anything here. log the err message
					logging.Errorf(ctx, "Can't close the ssh connection %w", err)
				}
				return
			case <-done:
				if err := client.Close(); err != nil {
					// we can't do anything here. log the err message
					logging.Errorf(ctx, "Can't close the ssh connection %w", err)
				}
				return
			default:
				// Fire the done event to all goroutines.
				// Let other channel doesn't try to send the
				// back the client as the channel is closed.
				done <- struct{}{}
				clientCh <- client
			}
		}()

		// Create a time ticker
		tick := time.NewTicker(retryDelay)
		select {
		case <-tick.C:
			// if the delay is reached, it should start the other connection and try again.
			continue
		case <-ctx.Done():
			// if we reach the context deadline. We should break the loop
			return nil, ctx.Err()
		case cl := <-clientCh:
			// if we receive the client, it means the connection should be established success.
			return cl, nil
		}
	}

	// Do the final check. If we can't get the client back, or reach
	// the context deadline. It should reach the max retry.
	for {
		time.Sleep(time.Second)
		select {
		case cl := <-clientCh:
			return cl, nil
		case <-ctx.Done():
			return nil, ctx.Err()
		case <-ctxWithTimeout.Done():
			return nil, fmt.Errorf("reach the max retry")
		}

	}
}

// ReadSSHKey read a ssh private key file and then parse it to `ssh.Signer`
func readSSHKey(path string) (ssh.Signer, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	signer, err := ssh.ParsePrivateKey(b)
	if err != nil {
		return nil, err
	}

	return signer, nil
}

type fakeResult struct {
	resp []byte
	err  error
}

type FakeExecutor struct {
	Response map[string]fakeResult
	os       Platform
}

func (f *FakeExecutor) OS() Platform {
	return Unknown
}

func (f *FakeExecutor) Close() error {
	return nil
}

func (f *FakeExecutor) RunCommand(_ context.Context, cmd string) ([]byte, error) {
	for k, v := range f.Response {
		if cmd == k {
			return v.resp, v.err
		}
	}

	return nil, fmt.Errorf("un-support command %s", cmd)
}

func (f *FakeExecutor) SetResponse(cmd string, resp string, err error) {
	f.Response[cmd] = fakeResult{resp: []byte(resp), err: err}
}

func (f *FakeExecutor) Addr() string {
	return "127.0.0.1"
}

func (f *FakeExecutor) setOS(_ Platform) {
	f.os = Unknown
}

func CreateFakeExecutor() FakeExecutor {
	return FakeExecutor{
		Response: make(map[string]fakeResult),
	}
}
