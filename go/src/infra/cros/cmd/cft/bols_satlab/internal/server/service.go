// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// Package server implement bols-service API.
package server

import (
	"archive/tar"
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"time"

	"google.golang.org/grpc/codes"
	"google.golang.org/grpc/status"

	"go.chromium.org/chromiumos/config/go/test/api/bols"

	lib_bols "go.chromium.org/infra/cros/lib/bols"
	"go.chromium.org/infra/cros/lib/bols/util"
	"go.chromium.org/infra/cros/lib/bols/xmlrpc"
	"go.chromium.org/infra/cros/recovery/dev"
	"go.chromium.org/infra/cros/recovery/docker"
	"go.chromium.org/infra/cros/satlab/common/utils/misc"
	servod_xmlrpc "go.chromium.org/infra/cros/servo/xmlrpc"
)

const bufSize int = 1024 * 1024

// localDevOptions implements the dev.ActiveLocalDevOption interface for development mode.
type localDevOptions struct{}

// PrintDUTProtos returns false to suppress DUT proto printing in dev mode.
func (o *localDevOptions) PrintDUTProtos() bool {
	return false
}

// IsActive returns true to indicate that local development options are active.
func (o *localDevOptions) IsActive() bool {
	return true
}

// newDockerClient creates a new Docker client, applying special development
// options to the context if the service is in devMode.
func (s *service) newDockerClient(ctx context.Context) (docker.Client, error) {
	if s.devMode {
		s.logger.Println("Running in dev mode, enabling local dev options for Docker client.")
		// Create a new context with the dev options.
		ctx = dev.WithDevOptions(ctx, &localDevOptions{})
	}
	return docker.NewClient(ctx)
}

func (s *service) GetFileStat(ctx context.Context, req *bols.GetFileStatRequest) (*bols.GetFileStatResponse, error) {
	s.logger.Printf("Receive GetFileStat request for file %q in container %q", req.GetFilepath(), req.GetStationId().GetContainerName())
	containerName := req.GetStationId().GetContainerName()
	filePath := req.GetFilepath()
	if filePath == "" {
		return nil, s.logAndReturnErrorf("filepath is required")
	}
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to create docker client: %w", err)
	}
	stat, err := c.ContainerStatPath(ctx, containerName, filePath)
	if err != nil {
		return nil, s.logAndReturnErrorf("failed to stat path %q in container %q: %w", filePath, containerName, err)
	}
	resolvedPath := filePath
	if (stat.Mode & os.ModeSymlink) != 0 {
		// Resolve the symbolic link target if it is a symlink.
		// Note that this is relative to the container's filesystem.
		realpath, _, err := containerExecCmd(ctx, c, containerName, []string{"realpath", filePath}, timeRemaining(ctx))
		if err != nil {
			return nil, s.logAndReturnErrorf("failed to get realpath for %q in container %q: %w", filePath, containerName, err)
		}
		resolvedPath = realpath
	}

	s.logger.Println("Served GetFileStat Request Successfully")
	return &bols.GetFileStatResponse{
		FileStats: &bols.FileStat{
			Name:      stat.Name,
			Path:      resolvedPath,
			Size:      stat.Size,
			IsDir:     stat.Mode.IsDir(),
			IsSymlink: (stat.Mode & os.ModeSymlink) != 0,
		},
	}, nil
}

func (s *service) GetFile(req *bols.GetFileRequest, stream bols.BolsService_GetFileServer) error {
	s.logger.Println("Receive GetFile request for file ", req.GetFilename())
	ctx := stream.Context()
	args := []string{"realpath", req.GetFilename()}
	containerName := req.StationId.GetContainerName()
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return s.logAndReturnErrorf("fail to create docker client: %w", err)
	}
	timeout := timeRemaining(ctx)
	eReq := &docker.ExecRequest{
		Timeout: timeout,
		Cmd:     args,
	}
	res, err := c.Exec(ctx, req.GetStationId().GetContainerName(), eReq)
	if err != nil {
		return s.logAndReturnErrorf("failed to exec cmd %q: %w", strings.Join(args, " "), err)
	}
	realpath := strings.TrimSpace(string(res.Stdout))

	tempDir, err := createTempDir("getfile-*")
	if err != nil {
		return s.logAndReturnErrorf("failed to create temporary directory for GetFile: %w", err)
	}
	defer os.RemoveAll(tempDir) // Clean up the directory when done

	tarFileName := filepath.Join(tempDir, fmt.Sprintf("%s.*.tar", filepath.Base(realpath)))
	if err := c.CopyFrom(ctx, containerName, realpath, tarFileName); err != nil {
		return s.logAndReturnErrorf("failed to copy %s from container %s: %v",
			realpath, containerName, err)
	}
	tempFileName := filepath.Join(tempDir, filepath.Base(realpath))
	if err := extractOneFileFromTarFile(tempFileName, tarFileName); err != nil {
		return s.logAndReturnErrorf("failed to extract %s from tar file: %v",
			realpath, err)
	}

	file, err := os.Open(tempFileName)
	if err != nil {
		return s.logAndReturnErrorf("failed to open %s: %w", tempFileName, err)
	}
	defer file.Close()
	buffer := make([]byte, bufSize)
	for {
		n, err := file.Read(buffer)
		if err != nil {
			if err != io.EOF {
				return s.logAndReturnErrorf("failed to read %s: %w", tempFileName, err)
			}
			break // End of file
		}
		stream.Send(&bols.GetFileResponse{
			Data: buffer[:n],
		})
	}
	s.logger.Println("Served GetFile Request Successfully")
	return nil
}

func (s *service) PutFile(stream bols.BolsService_PutFileServer) error {
	s.logger.Println("Receive PutFile Request")
	var f *os.File
	var fn string
	var dir string
	var containerName string
	ctx := stream.Context()

	tempDir, err := createTempDir("putfile-*")
	if err != nil {
		return s.logAndReturnErrorf("failed to create temporary directory for PutFile: %w", err)
	}
	defer os.RemoveAll(tempDir) // Clean up the directory when done

	timeout := timeRemaining(ctx)
	for {
		req, err := stream.Recv()
		if err == io.EOF {
			if f == nil {
				return s.logAndReturnErrorf("stream was closed prematurely")
			}
			f.Close()
			c, err := s.dockerClient(ctx, containerName)
			if err != nil {
				return s.logAndReturnErrorf("fail to create docker client: %w", err)
			}
			if err := mkdirInContainer(ctx, c, containerName, dir, timeout); err != nil {
				return s.logAndReturnErrorf("failed to make directory %s in container %s: %w",
					dir, containerName, err)
			}
			tarFileName := fmt.Sprintf("%s.tar", f.Name())
			if err := copyFileToTar(f.Name(), tarFileName); err != nil {
				return s.logAndReturnErrorf("failed to create tar file %s: %w",
					tarFileName, err)
			}
			if err := c.CopyTo(ctx, containerName, tarFileName, dir); err != nil {
				return s.logAndReturnErrorf("failed to copy file %s to container %s as %s: %w",
					f.Name(), containerName, fn, err)
			}
			break
		}
		if err != nil {
			return s.logAndReturnErrorf("failed to receive streaming data: %w", err)
		}
		switch {
		case req.GetReqInfo() != nil:
			info := req.GetReqInfo()
			containerName = info.GetStationId().GetContainerName()
			fn = info.GetFilename()
			dir = filepath.Dir(fn)
			base := filepath.Base(fn)
			f, err = os.OpenFile(filepath.Join(tempDir, base), os.O_RDWR|os.O_CREATE, 0644)
			if err != nil {
				return s.logAndReturnErrorf("failed to create temporary file for %s: %w", fn, err)
			}
			s.logger.Println("PutFile Request destination file: ", fn)
		case req.GetData() != nil:
			if f == nil {
				return s.logAndReturnErrorf("data was send before file name")
			}
			if _, err := f.Write(req.GetData()); err != nil {
				return s.logAndReturnErrorf("failed to write file %s: %w", fn, err)
			}
		}
	}
	stream.SendAndClose(&bols.PutFileResponse{})
	s.logger.Println("Served PutFile Request Successfully")
	return nil
}

func (s *service) DownloadFile(ctx context.Context, req *bols.DownloadFileRequest) (*bols.DownloadFileResponse, error) {
	s.logger.Println("Receive DownloadFile Request for url", req.GetUrl())
	containerName := req.GetStationId().GetContainerName()
	destDir := req.GetDest()
	url := req.GetUrl()
	if destDir == "" || url == "" {
		return nil, s.logAndReturnErrorf("DownloadFile: destination directory, and URL are required")
	}

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("DownloadFile: fail to create docker client: %w", err)
	}

	// Ensure destination directory exists.
	if err := mkdirInContainer(ctx, c, containerName, destDir, timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("DownloadFile: failed to create destination directory %s: %w", destDir, err)
	}

	fileName := filepath.Base(url)
	fullDestPath := filepath.Join(destDir, fileName)
	args := []string{"curl", "-f", "-L", "-sS", "-o", fullDestPath}
	for _, header := range req.GetHeaders() {
		args = append(args, "-H", fmt.Sprintf("%s: %s", header.GetKey(), header.GetValue()))
	}
	args = append(args, url)

	if _, _, err := containerExecCmd(ctx, c, containerName, args, timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("DownloadFile: failed to execute curl: %w", err)
	}

	s.logger.Println("Served DownloadFile Request Successfully, file at", fullDestPath)
	return &bols.DownloadFileResponse{File: fullDestPath}, nil
}

func (s *service) RemoveFile(ctx context.Context, req *bols.RemoveFileRequest) (*bols.RemoveFileResponse, error) {
	s.logger.Println("Receive RemoveFile Request for file", req.GetFilename())
	containerName := req.GetStationId().GetContainerName()
	filename := req.GetFilename()
	if filename == "" {
		return nil, s.logAndReturnErrorf("RemoveFile: file name is required")
	}
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("RemoveFile: fail to create docker client: %w", err)
	}

	args := []string{"rm", filename}
	if _, _, err := containerExecCmd(ctx, c, containerName, args, timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("RemoveFile: failed to execute %q: %w", strings.Join(args, " "), err)
	}

	s.logger.Println("Served RemoveFile Request Successfully")
	return &bols.RemoveFileResponse{}, nil
}

func (s *service) GetDirInfo(ctx context.Context, req *bols.GetDirInfoRequest) (*bols.GetDirInfoResponse, error) {
	s.logger.Println("Receive GetDirInfo Request for path", req.GetPath())
	containerName := req.GetStationId().GetContainerName()
	path := req.GetPath()
	if path == "" {
		return nil, s.logAndReturnErrorf("GetDirInfo: path is required")
	}
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("GetDirInfo: fail to create docker client: %w", err)
	}

	// Using find  stat is more robust than parsing 'ls -l'.
	// -maxdepth 1 and -mindepth 1 ensures we only get the immediate contents of the directory.
	// %F - file type
	// %s - size in bytes
	// %n - file name
	args := []string{"find", path, "-maxdepth", "1", "-mindepth", "1", "-exec", "stat", "--format=%F|%s|%n", "{}", "+"}
	stdout, _, err := containerExecCmd(ctx, c, containerName, args, timeRemaining(ctx))
	if err != nil {
		// containerExecCmd already annotates the error well enough.
		return nil, s.logAndReturnErrorf("GetDirInfo: failed to list directory contents: %w", err)
	}

	fileStats, err := parseDirInfo(stdout)
	if err != nil {
		return nil, s.logAndReturnErrorf("GetDirInfo: failed to parse directory info: %w", err)
	}

	s.logger.Println("Served GetDirInfo Request Successfully")
	return &bols.GetDirInfoResponse{
		Info: &bols.DirectoryInfo{
			Path:      path,
			FileStats: fileStats,
		},
	}, nil
}

func (s *service) MakeDir(ctx context.Context, req *bols.MakeDirRequest) (*bols.MakeDirResponse, error) {
	s.logger.Println("Receive MakeDir Request for path", req.GetPath())
	containerName := req.GetStationId().GetContainerName()
	path := req.GetPath()
	if containerName == "" || path == "" {
		return nil, s.logAndReturnErrorf("MakeDir: container name and path are required")
	}

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("MakeDir: fail to create docker client: %w", err)
	}

	if err := mkdirInContainer(ctx, c, containerName, path, timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("MakeDir: failed to make directory %s in container %s: %w",
			path, containerName, err)
	}

	s.logger.Println("Served MakeDir Request Successfully")
	return &bols.MakeDirResponse{}, nil
}

func (s *service) MakeTempDir(ctx context.Context, req *bols.MakeTempDirRequest) (*bols.MakeTempDirResponse, error) {
	s.logger.Println("Receive MakeTempDir Request")
	containerName := req.GetStationId().GetContainerName()

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("MakeTempDir: fail to create docker client: %w", err)
	}

	args := []string{"mktemp", "-d"}
	if d := req.GetDir(); d != "" {
		// Use --tmpdir for mktemp to specify the parent directory.
		args = append(args, fmt.Sprintf("--tmpdir=%s", d))
	}
	if p := req.GetPattern(); p != "" {
		// mktemp uses a template that must end in X's.
		// If the pattern contains a '*', replace it with 'XXXXX' to create
		// a valid mktemp template. Otherwise, use the pattern as is.
		p = strings.ReplaceAll(p, "*", "XXXXX")
		args = append(args, p)
	}

	stdout, _, err := containerExecCmd(ctx, c, containerName, args, timeRemaining(ctx))
	if err != nil {
		return nil, s.logAndReturnErrorf("MakeTempDir: failed to execute mktemp: %w", err)
	}

	tempDirPath := strings.TrimSpace(stdout)
	if tempDirPath == "" {
		return nil, s.logAndReturnErrorf("MakeTempDir: mktemp did not return a path")
	}

	s.logger.Println("Served MakeTempDir Request Successfully, created", tempDirPath)
	return &bols.MakeTempDirResponse{
		Info: &bols.DirectoryInfo{
			Path:      tempDirPath,
			FileStats: []*bols.FileStat{}, // A new temp directory is empty.
		},
	}, nil
}

func (s *service) RemoveDir(ctx context.Context, req *bols.RemoveDirRequest) (*bols.RemoveDirResponse, error) {
	s.logger.Println("Receive RemoveDir Request for path", req.GetPath())
	containerName := req.GetStationId().GetContainerName()
	path := req.GetPath()
	if containerName == "" || path == "" {
		return nil, s.logAndReturnErrorf("RemoveDir: container name and path are required")
	}
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("RemoveDir: fail to create docker client: %w", err)
	}
	if err := rmdirInContainer(ctx, c, containerName, path, req.GetRemoveAll(), timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("RemoveDir: failed to remove directory: %w", err)
	}

	s.logger.Println("Served RemoveDir Request Successfully")
	return &bols.RemoveDirResponse{}, nil
}

func (s *service) DMesg(req *bols.DMesgRequest, stream bols.BolsService_DMesgServer) error {
	s.logger.Println("Receive DMesg Request")
	ctx := stream.Context()
	args := []string{"dmesg", "-H"}
	c, err := s.dockerClient(ctx, req.StationId.GetContainerName())
	if err != nil {
		return s.logAndReturnErrorf("fail to create docker client: %w", err)
	}

	tmpStdout, err := createTempDir("dmesg-stdout-*.txt") // Using createTempDir for consistency, though it creates a dir
	if err != nil {
		return s.logAndReturnErrorf("failed to create temporary directory for dmesg stdout: %w", err)
	}
	defer os.RemoveAll(tmpStdout) // Clean up the directory
	// We need a file, not a directory for os.CreateTemp behavior. Let's revert this part for dmesg.
	// Reverting dmesg temp file creation to os.CreateTemp as it needs a file, not a dir.
	// The createTempDir helper is for directories.

	stdoutFile, err := os.CreateTemp("", "dmesg-stdout-*.txt")
	if err != nil {
		return s.logAndReturnErrorf("failed to create temporary file to capture dmesg stdout: %w", err)
	}
	stdoutFileName := stdoutFile.Name()
	defer os.Remove(stdoutFileName) // Clean up the file

	timeout := timeRemaining(ctx)
	eReq := &docker.ExecRequest{
		Timeout: timeout,
		Cmd:     args,
		Stdout:  stdoutFile, // Pass the *os.File object
	}
	res, err := c.Exec(ctx, req.GetStationId().GetContainerName(), eReq)
	stdoutFile.Close() // Close the file after exec

	if err != nil {
		return s.logAndReturnErrorf("failed to exec cmd %q: %w", strings.Join(args, " "), err)
	}
	if res != nil && res.ExitCode != 0 {
		return s.logAndReturnErrorf("command %s failed with exit code: %d, stderr: %s", args[0], res.ExitCode, res.Stderr)
	}
	buffer := make([]byte, bufSize)
	file, err := os.Open(stdoutFileName)
	if err != nil {
		return s.logAndReturnErrorf("failed to open %s for stdout of dmesg: %w", stdoutFileName, err)
	}
	defer file.Close()
	for {
		n, err := file.Read(buffer)
		if err != nil {
			if err != io.EOF {
				return s.logAndReturnErrorf("failed to read %s for stdout of dmesg: %w", stdoutFileName, err)
			}
			break // End of file
		}
		stream.Send(&bols.DMesgResponse{
			Output: &bols.OutputStream{
				Stdout: buffer[:n],
			},
		})
	}
	s.logger.Println("Served DMesg Request Successfully")
	return nil
}

func (s *service) WriteFileByBlock(bols.BolsService_WriteFileByBlockServer) error {
	return status.Errorf(codes.Unimplemented, "method WriteFileByBlock not implemented")
}

func (s *service) ReadFileByBlock(*bols.ReadFileByBlockRequest, bols.BolsService_ReadFileByBlockServer) error {
	return status.Errorf(codes.Unimplemented, "method ReadFileByBlock not implemented")
}

func (s *service) RunMount(ctx context.Context, req *bols.RunMountRequest) (*bols.RunMountResponse, error) {
	s.logger.Printf("Receive RunMount Request: src=%s, dest=%s", req.GetSrc(), req.GetDest())

	containerName := req.GetStationId().GetContainerName()
	src := req.GetSrc()
	dest := req.GetDest()
	if src == "" || dest == "" {
		return nil, s.logAndReturnErrorf("RunMount: container name, source, and destination are required")
	}

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("RunMount: fail to create docker client: %w", err)
	}

	args := []string{"mount"}
	args = append(args, req.GetParams()...)
	args = append(args, src, dest)

	if _, _, err := containerExecCmd(ctx, c, containerName, args, timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("RunMount: failed to execute mount command: %w", err)
	}
	s.logger.Println("Served RunMount Request Successfully")
	return &bols.RunMountResponse{}, nil
}

func (s *service) RunUMount(ctx context.Context, req *bols.RunUMountRequest) (*bols.RunUMountResponse, error) {
	s.logger.Printf("Receive RunUMount Request for path %s", req.GetPath())

	containerName := req.GetStationId().GetContainerName()
	path := req.GetPath()
	if path == "" {
		return nil, s.logAndReturnErrorf("RunUMount: container name and path are required")
	}

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("RunUMount: fail to create docker client: %w", err)
	}

	args := []string{"umount", path}

	if _, _, err := containerExecCmd(ctx, c, containerName, args, timeRemaining(ctx)); err != nil {
		return nil, s.logAndReturnErrorf("RunUMount: failed to execute umount command: %w", err)
	}
	s.logger.Println("Served RunUMount Request Successfully")
	return &bols.RunUMountResponse{}, nil
}

// StartServod is the gRPC handler for starting a servod instance.
func (s *service) StartServod(ctx context.Context, req *bols.StartServodRequest) (res *bols.StartServodResponse, err error) {
	s.logger.Println("Receive StartServod Request")
	containerName := req.GetStationId().GetContainerName()
	reuseExisting := req.GetReuseExisting()

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("StartServod: fail to create docker client: %w", err)
	}

	// Use a defer func to cache the IP address only on a successful return.
	defer func() {
		if err == nil {
			s.cacheContainerIP(ctx, c, containerName)
		}
	}()

	isUp, err := c.IsUp(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to check if servod container %s is up: %v",
			containerName, err)
	}

	if isUp {
		servodStatus := getServodStatus(ctx, c, containerName, req.GetStationId().GetServodPort())
		if servodStatus == bols.ServodStatus_SERVOD_RUNNING {
			s.logger.Printf("Container %q is already running with servod", containerName)
		} else {
			s.logger.Printf("Container %q is already running, but servod is not", containerName)
		}
		if reuseExisting && servodStatus == bols.ServodStatus_SERVOD_RUNNING {
			s.logger.Printf("Reusing existing container %q", containerName)
			return &bols.StartServodResponse{}, nil
		}

		s.logger.Printf("Restarting container %q", containerName)
		if err = s.stopContainer(ctx, c, containerName); err != nil {
			return nil, s.logAndReturnErrorf("StartServod: failed to stop existing container for restart: %w", err)
		}
	}

	s.logger.Printf("Starting servod container %q...", containerName)
	if err = s.startServod(ctx, containerName, req.GetBoard(), req.GetModel(), req.GetStationId().GetServoSerial(), req.GetConfig(), req.GetRecoveryMode(), req.GetStationId().GetServodPort()); err != nil {
		return nil, s.logAndReturnErrorf("fail to start servod: %w", err)
	}

	s.logger.Println("Served StartServod Request Successfully")
	return &bols.StartServodResponse{}, nil
}

// StopServod is the gRPC handler for stopping a servod instance.
func (s *service) StopServod(ctx context.Context, req *bols.StopServodRequest) (*bols.StopServodResponse, error) {
	s.logger.Println("Receive StopServod Request")
	containerName := req.GetStationId().GetContainerName()
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("StopServod: fail to create docker client: %w", err)
	}

	isUp, err := c.IsUp(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("StopServod: failed to check status of container %q: %w", containerName, err)
	}
	if !isUp {
		s.logger.Printf("StopServod: container %q is not running, considering it already stopped.", containerName)
		return &bols.StopServodResponse{}, nil
	}

	if err := s.stopContainer(ctx, c, containerName); err != nil {
		// The helper function returns a detailed error, so we just wrap it.
		return nil, s.logAndReturnErrorf("failed to stop servod: %w", err)
	}
	s.logger.Println("Served StopServod Request Successfully")
	return &bols.StopServodResponse{}, nil
}

// StartEmptyContainer starts a servod container without running a servod
// process. For BOLS services that run servod in a container, this is
// useful for maintenance or debugging, such as when updating servo
// firmware. If the BOLS service does not use a container, this RPC will do
// nothing.
// When work in the empty container is complete, users should call StopServod
// to clean up and remove the container.
func (s *service) StartEmptyContainer(ctx context.Context, req *bols.StartEmptyContainerRequest) (*bols.StartEmptyContainerResponse, error) {
	s.logger.Println("Receive StartEmptyContainer Request")
	stationID := req.GetStationId()
	if _, err := s.restartAsEmptyContainer(
		ctx,
		stationID.GetContainerName(),
		req.GetBoard(),
		req.GetModel(),
		stationID.GetServoSerial(),
		req.GetConfig(),
		req.GetRecoveryMode(),
	); err != nil {
		return nil, s.logAndReturnErrorf("StartEmptyContainer: failed to restart as empty container: %w", err)
	}

	s.logger.Println("Served StartEmptyContainer Request Successfully")
	return &bols.StartEmptyContainerResponse{}, nil
}

func (s *service) GetServodStatus(ctx context.Context, req *bols.GetServodStatusRequest) (*bols.GetServodStatusResponse, error) {
	s.logger.Println("Receive GetServodStatus Request")
	c, err := s.newDockerClient(ctx)
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to create docker client: %w", err)
	}
	statusVal, err := s.servodStatus(ctx, c, req.GetStationId().GetContainerName(), req.GetStationId().GetServodPort())
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to get servod status: %w", err)
	}
	s.logger.Println("Served GetServodStatus Request Successfully")
	return &bols.GetServodStatusResponse{Status: statusVal}, nil
}

// HWInitServod calls hwinit of servod.
func (s *service) HWInitServod(ctx context.Context, req *bols.HWInitServodRequest) (*bols.HWInitServodResponse, error) {
	s.logger.Println("Receive HWInitServod Request")
	err := runXMLRPCActionWithRetry(s, ctx, req.GetStationId(),
		func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) error {
			return xmlrpc.HWInitServod(ctx, cl)
		},
	)
	if err != nil {
		return nil, s.logAndReturnErrorf("HWInitServod failed after retries: %w", err)
	}
	s.logger.Println("Served HWInitServod Request Successfully")
	return &bols.HWInitServodResponse{}, nil
}

// DocServod reads a servod control documentation.
func (s *service) DocServod(ctx context.Context, req *bols.DocServodRequest) (*bols.DocServodResponse, error) {
	s.logger.Printf("Receive DocServod Request for control %q", req.GetControl())
	docString, err := runXMLRPCOpWithRetry(s, ctx, req.GetStationId(),
		func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (string, error) {
			return xmlrpc.DocServod(ctx, req.GetControl(), cl)
		},
	)
	if err != nil {
		return nil, s.logAndReturnErrorf("DocServod failed after retries for control %q: %w", req.GetControl(), err)
	}
	s.logger.Println("Served DocServod Request Successfully")
	return &bols.DocServodResponse{
		Control:     req.GetControl(),
		Description: docString,
	}, nil
}

// GetServod gets a servod control value.
func (s *service) GetServod(ctx context.Context, req *bols.GetServodRequest) (*bols.GetServodResponse, error) {
	s.logger.Println("Receive GetServod Request")
	op := func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (*bols.GetServodResponse, error) {
		return xmlrpc.GetServod(ctx, cl, req.GetControl())
	}
	rpsn, err := runXMLRPCOpWithRetry(s, ctx, req.GetStationId(), op)
	if err != nil {
		return nil, s.logAndReturnErrorf("GetServod failed after retries: %w", err)
	}
	s.logger.Println("Served GetServod Request Successfully")
	return rpsn, nil
}

// SetServod sets a servod control value.
func (s *service) SetServod(ctx context.Context, req *bols.SetServodRequest) (*bols.SetServodResponse, error) {
	s.logger.Println("Receive SetServod Request")
	op := func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (*bols.SetServodResponse, error) {
		return xmlrpc.SetServod(ctx, cl, req.GetControl(), req.GetValue())
	}
	rpsn, err := runXMLRPCOpWithRetry(s, ctx, req.GetStationId(), op)
	if err != nil {
		return nil, s.logAndReturnErrorf("SetServod failed after retries: %w", err)
	}
	s.logger.Println("Served SetServod Request Successfully")
	return rpsn, nil
}

// GetServodVersion gets the servod version.
func (s *service) GetServodVersion(ctx context.Context, req *bols.GetServodVersionRequest) (*bols.GetServodVersionResponse, error) {
	s.logger.Println("Receive GetServodVersion Request")
	op := func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (*bols.GetServodVersionResponse, error) {
		return xmlrpc.GetServodVersion(ctx, cl)
	}
	rpsn, err := runXMLRPCOpWithRetry(s, ctx, req.GetStationId(), op)
	if err != nil {
		return nil, s.logAndReturnErrorf("GetServodVersion failed after retries: %w", err)
	}
	s.logger.Println("Served GetServodVersion Request Successfully")
	return rpsn, nil
}

// EchoServod sends an echo request to servod.
func (s *service) EchoServod(ctx context.Context, req *bols.EchoServodRequest) (*bols.EchoServodResponse, error) {
	s.logger.Println("Receive EchoServod Request")
	op := func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (*bols.EchoServodResponse, error) {
		return xmlrpc.EchoServod(ctx, cl, req.GetEcho())
	}
	rpsn, err := runXMLRPCOpWithRetry(s, ctx, req.GetStationId(), op)
	if err != nil {
		return nil, s.logAndReturnErrorf("EchoServod failed after retries: %w", err)
	}
	s.logger.Println("Served EchoServod Request Successfully")
	return rpsn, nil
}

// validateGetServoTopologyRequest validates the incoming request for GetServoTopology.
func validateGetServoTopologyRequest(req *bols.GetServoTopologyRequest) error {
	if req.GetStationId() == nil {
		return errors.New("get servo topology: station id cannot be empty")
	}
	if req.GetStationId().GetContainerName() == "" {
		return errors.New("get servo topology: container name cannot be empty")
	}
	if req.GetStationId().GetServoSerial() == "" {
		return errors.New("get servo topology: servo serial cannot be empty")
	}
	return nil
}

func (s *service) GetServoTopology(ctx context.Context, req *bols.GetServoTopologyRequest) (*bols.GetServoTopologyResponse, error) {
	s.logger.Println("received get servo topology request")
	if err := validateGetServoTopologyRequest(req); err != nil {
		return nil, err
	}
	containerName := req.GetStationId().GetContainerName()
	servoSerial := req.GetStationId().GetServoSerial()

	s.mu.Lock()
	executor, ok := s.executors[containerName]
	if !ok {
		var err error
		executor, err = NewDockerCommandExecutor(containerName)
		if err != nil {
			s.mu.Unlock()
			return nil, s.logAndReturnErrorf("failed to create docker executor: %w", err)
		}
		s.executors[containerName] = executor
	}
	s.mu.Unlock()
	bolsExecutor := lib_bols.NewBolsExecutor(executor, s.logger)

	topology, err := bolsExecutor.GetServoTopology(ctx, servoSerial)
	if err != nil {
		return nil, s.logAndReturnErrorf("failed to get servo topology: %w", err)
	}

	s.logger.Println("Served GetServoTopology Request Successfully")
	return topology, nil
}

// restartAsEmptyContainer ensures any existing container with the given name is removed,
// then starts a new, temporary container that stays alive. It returns a cleanup
// function to be deferred by the caller to ensure the container is stopped.
func (s *service) restartAsEmptyContainer(ctx context.Context, containerName, board, model, serial, config string, recoveryMode bool) (cleanup func(), err error) {
	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, s.logAndReturnErrorf("restartAsEmptyContainer: failed to create docker client: %w", err)
	}

	isUp, err := c.IsUp(ctx, containerName)
	if err != nil {
		// Log the error but continue, as this can happen if the container doesn't exist, which is the desired state.
		s.logger.Printf("restartAsEmptyContainer: could not check status of container %q, proceeding assuming it is down: %v", containerName, err)
	} else if isUp {
		// If there was no error and the container is up, it must be stopped.
		s.logger.Printf("restartAsEmptyContainer: stopping existing container %q", containerName)
		if err := s.stopContainer(ctx, c, containerName); err != nil {
			return nil, s.logAndReturnErrorf("restartAsEmptyContainer: failed to stop existing container: %w", err)
		}
	}

	execCmd := []string{"tail", "-f", "/dev/null"}
	// Pass the board, model, and config so that subsequent exec commands have the correct environment.
	if err := s.startServodContainer(ctx, containerName, board, model, serial, config, recoveryMode, 0, execCmd); err != nil {
		return nil, s.logAndReturnErrorf("restartAsEmptyContainer: failed to start temporary container: %w", err)
	}

	cleanup = func() {
		s.logger.Printf("Cleaning up temporary container %q", containerName)
		if err := s.stopContainer(ctx, c, containerName); err != nil {
			s.logger.Printf("Failed to clean up temporary container %q: %v", containerName, err)
		}
	}

	return cleanup, nil
}

// UpdateServoFirmware updates the firmware of servo devices connected to the same hub as the servo with the given serial.
// It can update specific servo types or all qualified servo types.
// The firmware channel (stable, dev, etc.) and whether to force the update can be specified.
// Note: The servod process must be stopped before calling this API, as the update will fail if servod is running.
func (s *service) UpdateServoFirmware(ctx context.Context, req *bols.UpdateServoFirmwareRequest) (*bols.UpdateServoFirmwareResponse, error) {
	s.logger.Println("Receive UpdateServoFirmware Request")

	containerName := req.GetStationId().GetContainerName()
	s.mu.Lock()
	executor, ok := s.executors[containerName]
	if !ok {
		var err error
		executor, err = NewDockerCommandExecutor(containerName)
		if err != nil {
			s.mu.Unlock()
			return nil, s.logAndReturnErrorf("failed to create docker executor: %w", err)
		}
		s.executors[containerName] = executor
	}
	s.mu.Unlock()
	bolsExecutor := lib_bols.NewBolsExecutor(executor, s.logger)

	if err := bolsExecutor.UpdateServoFirmware(ctx, req); err != nil {
		return nil, s.logAndReturnErrorf("UpdateServoFirmware: %w", err)
	}

	s.logger.Println("Served UpdateServoFirmware Request Successfully")
	return &bols.UpdateServoFirmwareResponse{}, nil
}

func (s *service) RunFutility(ctx context.Context, req *bols.RunFutilityRequest) (*bols.RunFutilityResponse, error) {
	s.logger.Println("Receive RunFutility Request")
	if err := util.CheckFutilityParams(req); err != nil {
		return nil, s.logAndReturnErrorf("failed to validate parameters: %w", err)
	}
	args := append([]string{"futility"}, req.GetParams()...)
	c, err := s.newDockerClient(ctx)
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to create docker client: %w", err)
	}
	stdout, stderr, err := containerExecCmd(ctx, c, req.StationId.GetContainerName(), args,
		timeRemaining(ctx))
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to execute futility command: %w", err)
	}
	s.logger.Println("Served RunFutility Request Successfully")
	return &bols.RunFutilityResponse{
			Output: &bols.OutputStream{
				Stdout: []byte(stdout),
				Stderr: []byte(stderr),
			}},
		nil
}

func (s *service) RunFlashEC(ctx context.Context, req *bols.RunFlashECRequest) (*bols.RunFlashECResponse, error) {
	s.logger.Println("Receive RunFlashEC Request")
	if err := util.CheckFlashECParams(req); err != nil {
		return nil, s.logAndReturnErrorf("failed to validate parameters: %w", err)
	}
	args := append([]string{"flash_ec"}, req.GetParams()...)
	c, err := s.newDockerClient(ctx)
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to create docker client: %w", err)
	}
	stdout, stderr, err := containerExecCmd(ctx, c, req.StationId.GetContainerName(), args,
		timeRemaining(ctx))
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to execute flash_ec command: %w", err)
	}
	s.logger.Println("Served RunFlashEC Request Successfully")
	return &bols.RunFlashECResponse{
		Output: &bols.OutputStream{
			Stdout: []byte(stdout),
			Stderr: []byte(stderr),
		}}, nil
}

// RunGSCTool runs the gsctool command in the specified container.
func (s *service) RunGSCTool(ctx context.Context, req *bols.RunGSCToolRequest) (*bols.RunGSCToolResponse, error) {
	s.logger.Println("Receive RunGSCTool Request")
	// No special parameter validation is noted for gsctool.
	args := append([]string{"gsctool"}, req.GetParams()...)
	c, err := s.dockerClient(ctx, req.StationId.GetContainerName())
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to create docker client: %w", err)
	}

	stdout, stderr, err := containerExecCmd(ctx, c, req.StationId.GetContainerName(), args, timeRemaining(ctx))
	if err != nil {
		// containerExecCmd already includes stderr in the error message.
		return nil, s.logAndReturnErrorf("fail to execute gsctool command: %w", err)
	}

	s.logger.Println("Served RunGSCTool Request Successfully")
	return &bols.RunGSCToolResponse{
		Output: &bols.OutputStream{
			Stdout: []byte(stdout),
			Stderr: []byte(stderr),
		}}, nil
}

// RunUARTStressTester runs the uart_stress_tester.py command in the specified container.
func (s *service) RunUARTStressTester(ctx context.Context, req *bols.RunUARTStressTesterRequest) (*bols.RunUARTStressTesterResponse, error) {
	s.logger.Println("Receive RunUARTStressTester Request")
	args := append([]string{"uart_stress_tester.py"}, req.GetParams()...)
	c, err := s.dockerClient(ctx, req.StationId.GetContainerName())
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to create docker client: %w", err)
	}

	stdout, stderr, err := containerExecCmd(ctx, c, req.StationId.GetContainerName(), args, timeRemaining(ctx))
	if err != nil {
		return nil, s.logAndReturnErrorf("fail to execute uart_stress_tester.py command: %w", err)
	}

	s.logger.Println("Served RunUARTStressTester Request Successfully")
	return &bols.RunUARTStressTesterResponse{
		Output: &bols.OutputStream{
			Stdout: []byte(stdout),
			Stderr: []byte(stderr),
		}}, nil
}

func (s *service) GetDolosVersion(context.Context, *bols.GetDolosVersionRequest) (*bols.GetDolosVersionResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDolosVersion not implemented")
}

func (s *service) UpdateDolosVersion(context.Context, *bols.UpdateDolosVersionRequest) (*bols.UpdateDolosVersionResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method UpdateDolosVersion not implemented")
}

func (s *service) GetDolosStatus(context.Context, *bols.GetDolosStatusRequest) (*bols.GetDolosStatusResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method GetDolosStatus not implemented")
}

func (s *service) FindDolosUART(context.Context, *bols.FindDolosUARTRequest) (*bols.FindDolosUARTResponse, error) {
	return nil, status.Errorf(codes.Unimplemented, "method FindDolosUART not implemented")
}

// Helper functions.

// startServodContainer creates and starts a new servod docker container with a specified command.
func (s *service) startServodContainer(ctx context.Context, containerName, board, model, serial, config string,
	recoveryMode bool, port int32, execCmd []string) error {
	const (
		servodRegistryUri             = "SERVOD_REGISTRY_URI"
		servodContainerlLabel         = "SERVOD_CONTAINER_LABEL"
		servodRegistryUriFallback     = "us-docker.pkg.dev/chromeos-partner-moblab/common-core"
		servodContainerlLabelFallback = "release"
	)
	if containerName == "" {
		return errors.New("servod docker container name is required")
	}
	servodDockerImagePath := fmt.Sprintf(
		"%s/servod:%s",
		misc.GetEnv(servodRegistryUri, servodRegistryUriFallback),
		misc.GetEnv(servodContainerlLabel, servodContainerlLabelFallback),
	)
	c, err := s.newDockerClient(ctx)
	if err != nil {
		return fmt.Errorf("fail to create docker client: %w", err)
	}

	containerEnvVars := []string{
		fmt.Sprintf("BOARD=%s", board),
		fmt.Sprintf("MODEL=%s", model),
		fmt.Sprintf("SERIAL=%s", serial),
		fmt.Sprintf("PORT=%d", port),
	}
	if config != "" {
		containerEnvVars = append(containerEnvVars, fmt.Sprintf("CONFIG=%s", config))
	}
	if recoveryMode {
		containerEnvVars = append(containerEnvVars, "REC_MODE=1")
	}

	vols := []string{
		"/dev:/dev",
		fmt.Sprintf("%s_log:/var/log/servod_%d/", serial, port),
	}

	networkName := "default_satlab"
	if s.devMode {
		networkName = ""
	}

	containerArgs := &docker.ContainerArgs{
		Detached:   true,
		Network:    networkName,
		Privileged: true,
		ImageName:  servodDockerImagePath,
		EnvVar:     containerEnvVars,
		Exec:       execCmd,
		Volumes:    vols,
	}
	_, err = c.Start(ctx, containerName, containerArgs, time.Minute)
	if err != nil {
		return fmt.Errorf("fail to start docker client: %w", err)
	}
	return nil
}

// startServod creates and starts a new servod docker container.
func (s *service) startServod(ctx context.Context, containerName, board, model, serial, config string,
	recoveryMode bool, port int32) error {
	execCmd := []string{"bash", "/start_servod.sh"}
	if err := s.startServodContainer(ctx, containerName, board, model, serial, config, recoveryMode, port, execCmd); err != nil {
		return err
	}
	c, err := s.newDockerClient(ctx)
	if err != nil {
		return fmt.Errorf("fail to create docker client for verification: %w", err)
	}
	if err := s.verifyServodDaemonIsUp(ctx, c, containerName, port, 60); err != nil {
		return fmt.Errorf("fail to verify docker client: %w", err)
	}
	return nil
}

// stopContainer stops and removes a docker container.
func (s *service) stopContainer(ctx context.Context, c docker.Client, containerName string) error {
	s.logger.Printf("Stopping and removing container %q...", containerName)
	if err := c.Remove(ctx, containerName, true); err != nil {
		return fmt.Errorf("failed to remove container %q: %w", containerName, err)
	}
	// After removing the container, also remove its IP from the cache.
	s.ipCache.Delete(containerName)
	return nil
}

func (s *service) verifyServodDaemonIsUp(ctx context.Context, dockerClient docker.Client,
	dockerContainerName string, servodPort int32, waitTime int) error {
	args := []string{
		"servodtool",
		"instance",
		"wait-for-active",
		"-p",
		fmt.Sprintf("%d", servodPort),
		"--timeout",
		fmt.Sprintf("%d", waitTime),
	}
	if stdout, stderr, err := containerExecCmd(ctx, dockerClient, dockerContainerName, args, 2*time.Minute); err != nil {
		s.logger.Printf("servodtool wait-for-active failed for %q. stdout: %q, stderr: %q", dockerContainerName, stdout, stderr)
		return fmt.Errorf("failed to exec servodtool wait-for-active on container %q: %w", dockerContainerName, err)
	}
	return nil
}

func containerExecCmd(ctx context.Context, dockerClient docker.Client, dockerContainerName string, args []string,
	timeout time.Duration) (stdout, stderr string, err error) {
	var stdoutBuf, stderrBuf bytes.Buffer
	eReq := &docker.ExecRequest{
		Cmd:     args,
		Timeout: timeout,
		Stdout:  &stdoutBuf,
		Stderr:  &stderrBuf,
	}

	res, err := dockerClient.Exec(ctx, dockerContainerName, eReq)
	// Always populate stdout and stderr from the buffers, so the caller
	// receives any partial output even when an error occurs.
	stdout = stdoutBuf.String()
	stderr = stderrBuf.String()
	if err != nil {
		return stdout, stderr, err
	}
	// The Exec command can succeed but the process can still fail.
	if res.ExitCode != 0 {
		return stdout, stderr, fmt.Errorf("command %v exited with code %d", args, res.ExitCode)
	}
	return stdout, stderr, nil
}

func (s *service) servodStatus(ctx context.Context, dockerClient docker.Client, dockerContainerName string,
	port int32) (bols.ServodStatus, error) {
	// Check if the docker client is up.
	isUp, err := dockerClient.IsUp(ctx, dockerContainerName)
	if err != nil {
		return bols.ServodStatus_SERVOD_UNKNOWN, fmt.Errorf("fail to check if servod container %s is up: %w",
			dockerContainerName, err)
	}
	if !isUp {
		return bols.ServodStatus_SERVOD_UNKNOWN, fmt.Errorf("servod container %s is not running", dockerContainerName)
	}
	return getServodStatus(ctx, dockerClient, dockerContainerName, port), nil
}

func getServodStatus(ctx context.Context, dockerClient docker.Client, dockerContainerName string,
	port int32) bols.ServodStatus {
	// TODO: Refactor this function to a command function so that we will have one common
	// function for both satlab and labstation.
	if _, _, err := containerExecCmd(ctx, dockerClient, dockerContainerName,
		[]string{"servodtool", "instance", "show", "-p", fmt.Sprintf("%d", port)},
		time.Minute); err == nil {
		return bols.ServodStatus_SERVOD_RUNNING
	}
	return bols.ServodStatus_SERVOD_STOPPED
}

func (s *service) dockerClient(ctx context.Context, containerName string) (docker.Client, error) {
	if containerName == "" {
		return nil, errors.New("servod docker container name is required")
	}
	c, err := s.newDockerClient(ctx)
	if err != nil {
		return nil, fmt.Errorf("fail to create docker client: %w", err)
	}
	return c, nil
}

func timeRemaining(ctx context.Context) time.Duration {
	const defaultTimeout = time.Minute
	if deadline, ok := ctx.Deadline(); ok {
		return time.Until(deadline)
	}
	return defaultTimeout
}

func mkdirInContainer(ctx context.Context, c docker.Client,
	containerName, path string, timeout time.Duration) error {
	args := []string{"mkdir", "-p", path}
	req := &docker.ExecRequest{
		Timeout: timeout,
		Cmd:     args,
	}
	res, err := c.Exec(ctx, containerName, req) // Modified to capture res
	if err != nil {
		return fmt.Errorf("failed to exec cmd %q: %w", strings.Join(args, " "), err)
	}
	// Check for non-zero exit code, as c.Exec might not return error for it
	if res != nil && res.ExitCode != 0 {
		return fmt.Errorf("failed to exec cmd %q, exit code %d, stderr: %s", strings.Join(args, " "), res.ExitCode, res.Stderr)
	}
	return nil
}

func rmdirInContainer(ctx context.Context, c docker.Client,
	containerName, path string, removeAll bool, timeout time.Duration) error {
	var args []string
	if removeAll {
		args = []string{"rm", "-rf", path}
	} else {
		args = []string{"rmdir", path}
	}
	if _, _, err := containerExecCmd(ctx, c, containerName, args, timeout); err != nil {
		return fmt.Errorf("failed to execute %q: %w", strings.Join(args, " "), err)
	}
	return nil
}

func copyFileToTar(filePath, tarFileName string) error {
	tarfile, err := os.Create(tarFileName)
	if err != nil {
		return fmt.Errorf("failed to creat tar file %s: %w", tarFileName, err)
	}
	defer tarfile.Close()

	// Create a new tar archive.
	tw := tar.NewWriter(tarfile)
	defer tw.Close()

	// Add a file to the archive.
	file, err := os.Open(filePath)
	if err != nil {
		return fmt.Errorf("failed to open %s: %w", filePath, err)
	}
	defer file.Close()

	// Get the file info.
	info, err := file.Stat()
	if err != nil {
		return fmt.Errorf("failed to get file stat from %s: %w", filePath, err)
	}

	// Create a tar header.
	header, err := tar.FileInfoHeader(info, info.Name())
	if err != nil {
		return fmt.Errorf("failed to create tar header: %w", err)
	}

	// Write the header.
	if err := tw.WriteHeader(header); err != nil {
		return fmt.Errorf("failed to write tar header: %w", err)
	}

	// Copy the file data to the tar writer.
	if _, err := io.Copy(tw, file); err != nil {
		return fmt.Errorf("failed to copy %s tar file %s archive: %w", filePath, tarFileName, err)
	}
	return nil
}

func extractOneFileFromTarFile(filePath, tarFileName string) error {
	tarFileReader, err := os.Open(tarFileName)
	if err != nil {
		return fmt.Errorf("failed to open tar file %s: %w", tarFileName, err)
	}
	defer tarFileReader.Close() // Added defer

	outFile, err := os.Create(filePath)
	if err != nil {
		return fmt.Errorf("failed to open file %s: %w", filePath, err)
	}
	defer outFile.Close() // Added defer

	tr := tar.NewReader(tarFileReader)
	if _, err := tr.Next(); err != nil {
		return fmt.Errorf("failed to get content from tar file %s: %w", tarFileName, err)
	}
	if _, err = io.Copy(outFile, tr); err != nil {
		return fmt.Errorf("failed to copy content from tar file %s to %s: %w", tarFileName, filePath, err)
	}
	return nil // outFile.Close() is handled by defer
}

// parseDirInfo parses the output of `find ... -exec stat --format='%F|%s|%n' {} `
func parseDirInfo(output string) ([]*bols.FileStat, error) {
	var stats []*bols.FileStat
	lines := strings.Split(strings.TrimSpace(output), "\n")
	if len(lines) == 1 && lines[0] == "" {
		// Handle empty directory case
		return stats, nil
	}

	for _, line := range lines {
		parts := strings.SplitN(line, "|", 3)
		if len(parts) != 3 {
			return nil, fmt.Errorf("unexpected stat output format: %q", line)
		}

		fileTypeStr := parts[0]
		sizeStr := parts[1]
		pathStr := parts[2]

		size, err := strconv.ParseInt(sizeStr, 10, 64)
		if err != nil {
			return nil, fmt.Errorf("failed to parse size %q from line %q: %w", sizeStr, line, err)
		}

		// The path from stat will handle symlinks correctly for our needs.
		// e.g., "symlink -> target"
		nameAndLink := strings.SplitN(pathStr, " -> ", 2)
		fullPath := nameAndLink[0]

		stat := &bols.FileStat{
			Name:      filepath.Base(fullPath),
			Path:      fullPath,
			Size:      size,
			IsDir:     fileTypeStr == "directory",
			IsSymlink: fileTypeStr == "symbolic link",
		}
		stats = append(stats, stat)
	}

	return stats, nil
}

// xmlrpcClient gets a client for servod's XML-RPC interface. Its algorithm is:
//  1. If reuseIPAddrIfAvail is true, it first attempts to retrieve a cached IP.
//     If successful, it returns a client with that IP and sets isNewIP to false.
//  2. If the cache is empty or reuseIPAddrIfAvail is false, it fetches a fresh
//     IP address from the Docker daemon.
//  3. It then updates the cache with this new IP.
//  4. It returns a client with the new IP and sets isNewIP to true, indicating
//     that the IP was just fetched.
//  5. If getting the IP from Docker fails, it returns an error and isNewIP is false.
func (s *service) xmlrpcClient(ctx context.Context, stationID *bols.StationIdentifier, reuseIPAddrIfAvail bool) (client *servod_xmlrpc.XMLRpc, isNewIP bool, err error) {
	containerName := stationID.GetContainerName()
	if containerName == "" {
		return nil, false, errors.New("container name is required for servod host")
	}
	port := int(stationID.GetServodPort())

	if reuseIPAddrIfAvail {
		ipAddress, found := s.ipCache.Get(containerName)
		if found {
			client = servod_xmlrpc.New(ipAddress, port)
			return client, false, nil
		}
	}

	c, err := s.dockerClient(ctx, containerName)
	if err != nil {
		return nil, false, fmt.Errorf("failed to create docker client: %w", err)
	}

	ipAddress, err := c.IPAddress(ctx, containerName)
	if err != nil {
		return nil, false, fmt.Errorf("failed to get IP address for container %q: %w", containerName, err)
	}

	s.logger.Printf("Fetched new IP address %s for container %s", ipAddress, containerName)
	s.ipCache.Set(containerName, ipAddress)

	client = servod_xmlrpc.New(ipAddress, port)
	return client, true, nil
}

// runXMLRPCOpWithRetry is a generic helper to execute an XML-RPC operation with a retry mechanism.
// It first tries with a cached IP. If that fails, it gets a new IP and tries exactly one more time.
// It will not retry if the first attempt already used a new IP (e.g., from an empty cache).
// The underlying cache management (getting, setting, and deleting IPs) is handled by the s.xmlrpcClient
// and s.stopContainer methods.
func runXMLRPCOpWithRetry[T any](
	s *service,
	ctx context.Context,
	stationID *bols.StationIdentifier,
	op func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (T, error),
) (T, error) {
	var zero T // Zero value for the response type T

	// First attempt, using cached IP if available.
	cl, isNewIP, err := s.xmlrpcClient(ctx, stationID, true)
	if err != nil {
		return zero, fmt.Errorf("failed to create xmlrpc client on first attempt: %w", err)
	}
	response, opErr := op(ctx, cl)
	if opErr == nil {
		return response, nil // Success on the first try
	}

	// If the first attempt failed but we were already using a new IP, there's no point retrying.
	if isNewIP {
		return zero, fmt.Errorf("operation failed on first attempt with a new IP, not retrying: %w", opErr)
	}

	s.logger.Printf("XML-RPC op failed with cached IP, retrying with a fresh IP: %v", opErr)

	// Second attempt, forcing a new IP address lookup.
	cl, _, err = s.xmlrpcClient(ctx, stationID, false)
	if err != nil {
		return zero, fmt.Errorf("failed to create xmlrpc client on second attempt: %w", err)
	}
	response, opErr = op(ctx, cl)
	if opErr != nil {
		return zero, fmt.Errorf("operation failed on second attempt: %w", opErr)
	}

	return response, nil
}

// runXMLRPCActionWithRetry is a wrapper around the generic helper for operations that only return an error.
func runXMLRPCActionWithRetry(
	s *service,
	ctx context.Context,
	stationID *bols.StationIdentifier,
	action func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) error,
) error {
	op := func(ctx context.Context, cl *servod_xmlrpc.XMLRpc) (struct{}, error) {
		return struct{}{}, action(ctx, cl)
	}
	_, err := runXMLRPCOpWithRetry(s, ctx, stationID, op)
	return err
}

// cacheContainerIP is a helper to fetch and cache the IP of a running container.
// If it fails to get an IP, it logs a warning and evicts any stale entry from the cache.
func (s *service) cacheContainerIP(ctx context.Context, c docker.Client, containerName string) {
	ipAddress, err := c.IPAddress(ctx, containerName)
	if err != nil {
		s.logger.Printf("Warning: failed to get IP address for container %q to update cache: %v", containerName, err)
		// If we can't get the IP, the container is likely gone or in a bad state.
		// Evict any stale IP from the cache to prevent future issues.
		s.ipCache.Delete(containerName)
		return
	}
	s.logger.Printf("Ensuring IP address is cached for container %q: %s", containerName, ipAddress)
	s.ipCache.Set(containerName, ipAddress)
}

// logAndReturnErrorf logs an error with the caller's function name and returns it.
func (s *service) logAndReturnErrorf(format string, a ...interface{}) error {
	err := fmt.Errorf(format, a...)
	if s.logger == nil {
		return err
	}
	prefix := ""
	pc, _, _, ok := runtime.Caller(1)
	if ok {
		funcInfo := runtime.FuncForPC(pc)
		if funcInfo != nil {
			parts := strings.Split(funcInfo.Name(), ".")
			funcName := parts[len(parts)-1]
			if strings.HasPrefix(funcInfo.Name(), "go.chromium.org/infra/cros/cmd/cft/bols_satlab/internal/server.(*service).") {
				prefix = fmt.Sprintf("%s:", funcName)
			} else {
				prefix = fmt.Sprintf("%s:", funcInfo.Name())
			}
		}
	}
	s.logger.Println(prefix, err)
	return err
}

// createTempDir creates a new temporary directory.
func createTempDir(pattern string) (string, error) {
	dir, err := os.MkdirTemp("", pattern)
	if err != nil {
		return "", fmt.Errorf("failed to create temporary directory with pattern %q: %w", pattern, err)
	}
	return dir, nil
}
