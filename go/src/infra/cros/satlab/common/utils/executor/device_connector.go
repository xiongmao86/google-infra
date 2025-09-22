// Copyright 2023 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package executor

import (
	"context"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"go.chromium.org/luci/common/logging"
	"golang.org/x/crypto/ssh"
)

const timeout = time.Second * 10
const retryDelay = time.Second

type IDeviceExecutor interface {
	RunCommand(ctx context.Context, cmd string) ([]byte, error)

	Close(ctx context.Context) error

	OS() string

	Addr() string
}

type connectionResult struct {
	connector IDeviceExecutor
	err       error
	method    string
}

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
			if err == nil && strings.Contains(strings.ToLower(string(out)), "chromeos_release_track=testimage-channel") {
				resultCh <- connectionResult{connector: connector, err: nil, method: "ssh"}
				return
			}
		}

		resultCh <- connectionResult{connector: nil, err: fmt.Errorf("can get the ssh client, but it is not a test-image"), method: "ssh"}
	}()

	var lastError error

	for i := 0; i < 2; i++ {
		result := <-resultCh
		if result.err == nil {
			return result.connector, nil
		}
		lastError = result.err
		logging.Errorf(ctx, "Failed to connect to %s using %s: %v", addr, result.method, result.err)
	}

	return nil, fmt.Errorf("failed to connect to %s: %v", addr, lastError)
}

func tryADBConnect(ctx context.Context, addr string) (IDeviceExecutor, error) {
	cmd := exec.CommandContext(ctx, "adb", "connect", addr)
	if out, err := cmd.CombinedOutput(); err != nil {
		return nil, fmt.Errorf("adb connect failed: %v, output: %s", err, out)
	}

	adb := &ADBConnector{addr: addr, executor: &ExecCommander{}}
	adb.loginAsRoot(ctx)
	return adb, nil
}

func trySSHConnect(ctx context.Context, addr string) (IDeviceExecutor, error) {
	signer, err := readSSHKey("/home/moblab/.ssh/testing_rsa")
	if err != nil {
		return nil, fmt.Errorf("failed to read SSH key: %v", err)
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
		return nil, fmt.Errorf("ssh connect failed: %v", err)
	}

	return &SSHConnector{client: client, addr: addr}, nil
}

type SSHConnector struct {
	client *ssh.Client
	addr   string
}

func (s *SSHConnector) RunCommand(ctx context.Context, cmd string) ([]byte, error) {
	session, err := s.client.NewSession()
	if err != nil {
		return nil, fmt.Errorf("can't open SSH session: %v", err)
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

func (s *SSHConnector) Close(ctx context.Context) error {
	if err := s.client.Close(); err != nil {
		logging.Errorf(ctx, "can't close the ssh client, got an error :%s", err.Error())
		return err
	}

	return nil
}

func (s *SSHConnector) OS() string {
	return "chromeOS"
}

func (s *SSHConnector) Addr() string {
	return s.addr
}

type ADBConnector struct {
	addr     string
	executor IExecCommander
	isRoot   bool
}

func (a *ADBConnector) RunCommand(ctx context.Context, cmd string) ([]byte, error) {
	if !a.isRoot {
		a.loginAsRoot(ctx)
	}
	command := exec.CommandContext(ctx, "adb", "-s", a.addr, "shell", cmd)
	return a.executor.CombinedOutput(command)
}

func (a *ADBConnector) Close(ctx context.Context) error {
	cmd := exec.Command("adb", "disconnect", a.addr)
	if _, err := a.executor.CombinedOutput(cmd); err != nil {
		logging.Errorf(ctx, "can't cloase disconnect the adb: %s, got an error: %s", a.addr, err.Error())
		return err
	}
	return nil
}

func (a *ADBConnector) Addr() string {
	return a.addr
}

func (a *ADBConnector) loginAsRoot(ctx context.Context) {
	if a.isRoot {
		return
	}

	// Check if the adb is already root
	command := exec.CommandContext(ctx, "adb", "-s", a.addr, "shell", "whoami")
	out, err := a.executor.CombinedOutput(command)
	if err != nil {
		logging.Errorf(ctx, "can't get `whoami` as root via `adb` on %s, got an error %v", a.addr, err)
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
		logging.Errorf(ctx, "can't login as root via `adb` on %s, got an error %v", a.addr, err)
	}
	a.isRoot = true
}

func (a *ADBConnector) OS() string {
	return "android"
}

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
				logging.Infof(ctx, "Can't create a ssh client %v", err)
				return
			}

			// As the ssh.Dial is a blocking operation
			// If the context is done or some channel has
			// already returned the client. It shouldn't
			// send the client back again. as the client
			// channel is closed.
			select {
			case <-ctx.Done():
				err := client.Close()
				if err != nil {
					// we can't do anything here. log the err message
					logging.Infof(ctx, "Can't close the ssh connection %v", err)
				}
				return
			case <-done:
				err := client.Close()
				if err != nil {
					// we can't do anything here. log the err message
					logging.Infof(ctx, "Can't close the ssh connection %v", err)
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
