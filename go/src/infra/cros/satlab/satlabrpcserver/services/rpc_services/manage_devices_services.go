// Copyright 2024 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

//go:build !windows

package rpc_services

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"strings"

	"gopkg.in/yaml.v3"

	pb "go.chromium.org/chromiumos/infra/proto/go/satlabrpcserver"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/cros/satlab/common/dut"
	"go.chromium.org/infra/cros/satlab/common/site"
	"go.chromium.org/infra/cros/satlab/satlabrpcserver/models"
)

type Streaming struct {
	server pb.SatlabRpcService_OpenCCDServer
}

func (s *Streaming) Write(data []byte) (n int, err error) {
	res := &pb.OpenCCDReply{
		Message: string(data),
	}

	err = s.server.Send(res)
	if err != nil {
		logging.Errorf(s.server.Context(), "can't send message on streaming, got an error: %s", err.Error())
	}

	return len(data), err
}

// OpenCCD trigger `open CCD`
func (s *SatlabRpcServiceServer) OpenCCD(req *pb.OpenCCDRequest, stream pb.SatlabRpcService_OpenCCDServer) error {
	logging.Infof(stream.Context(), "start open ccd")
	if req.ServoSerial == "" {
		return errors.New("open ccd, servo serial can't be empty")
	}

	ccd := dut.CCDOpenRun{
		ServoSerial:  req.ServoSerial,
		UseRmaAuth:   req.RmaAuth,
		ResetFactory: true,
		WPDisable:    true,
	}

	writer := Streaming{
		server: stream,
	}

	r, w := io.Pipe()
	reader := bufio.NewReader(r)

	s.ccdSession[req.ServoSerial] = models.CCDSession{
		Writer: w,
	}

	defer func() {
		// Remove the session from dictionary
		delete(s.ccdSession, req.ServoSerial)
	}()

	return ccd.TriggerRun(stream.Context(), s.commandExecutor, &writer, *reader)
}

func (s *SatlabRpcServiceServer) SendMessageToCCDSession(ctx context.Context, req *pb.SendMessageToCCDSessionRequest) (*pb.SendMessageToCCDSessionResponse, error) {
	session, found := s.ccdSession[req.ServoSerial]
	if !found {
		return nil, fmt.Errorf("can't find the session by %s", req.ServoSerial)
	}

	if err := session.Send(req.Message); err != nil {
		return nil, fmt.Errorf("can't send a message to session. Reason: %v", err)
	}

	return &pb.SendMessageToCCDSessionResponse{}, nil
}

// UpdateDevice updates the details of a device based on the provided UpdateDeviceRequest and returns a response or an error.
func (s *SatlabRpcServiceServer) UpdateDevice(ctx context.Context, in *pb.UpdateDeviceRequest) (*pb.UpdateDeviceResponse, error) {
	os := dut.None
	loweredRestriction := strings.ToLower(in.OsRestriction)
	if loweredRestriction == "any" {
		os = dut.Any
	} else if loweredRestriction == "chromeos_only" {
		os = dut.ChromeOS
	} else if loweredRestriction == "android_only" {
		os = dut.AndroidDesktop
	}

	req := dut.UpdateDUT{
		Hostname:      in.Hostname,
		OSRestriction: os,
	}

	if err := req.TriggerRun(ctx, s.commandExecutor); err != nil {
		logging.Errorf(ctx, "can't update the DUT, got an error: %s", err.Error())
	}

	return &pb.UpdateDeviceResponse{}, nil
}

type WifiConfig struct {
	SSID     string `yaml:"ssid"`
	Password string `yaml:"password"`
}

func (s *SatlabRpcServiceServer) DutWifiInfo(context.Context, *pb.DutWifiInfoRequest) (*pb.DutWifiInfoResponse, error) {
	f, err := os.ReadFile(site.WifiInfoPath())
	if err != nil {
		// The file doesn't exist means there is no information
		return &pb.DutWifiInfoResponse{}, nil
	}

	var data WifiConfig
	if err := yaml.Unmarshal(f, &data); err != nil {
		return nil, err
	}

	return &pb.DutWifiInfoResponse{
		Ssid:     data.SSID,
		Password: data.Password,
	}, nil
}

func (s *SatlabRpcServiceServer) SetDutWifiInfo(_ context.Context, req *pb.SetDutWifiInfoRequest) (*pb.SetDutWifiInfoResponse, error) {
	data := WifiConfig{
		SSID:     req.GetSsid(),
		Password: req.GetPassword(),
	}

	f, err := os.OpenFile(site.WifiInfoPath(), os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0644)
	if err != nil {
		return nil, err
	}
	defer f.Close()

	encoder := yaml.NewEncoder(f)
	if err = encoder.Encode(data); err != nil {
		return nil, err
	}

	return &pb.SetDutWifiInfoResponse{}, nil
}
