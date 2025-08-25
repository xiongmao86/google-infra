// Copyright 2020 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package util

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"time"

	"cloud.google.com/go/pubsub"
	"github.com/golang/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"

	"go.chromium.org/infra/libs/skylab/jsonutil"
	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	"go.chromium.org/infra/unifiedfleet/app/config"
)

// PSRequest helps to unmarshall json data sent from pubsub
//
// The format of the data sent by PubSub is described in
// https://cloud.google.com/pubsub/docs/push?hl=en#receiving_push_messages
type PSRequest struct {
	Msg struct {
		Data      string `json:"data"`
		MessageID string `json:"messageId"`
	} `json:"message"`
	Sub string `json:"subscription"`
}

// NewPSRequest returns a PSRequest object constructed from http request
func NewPSRequest(r *http.Request) (*PSRequest, error) {
	var res PSRequest
	if err := json.NewDecoder(r.Body).Decode(&res); err != nil {
		return nil, err
	}
	return &res, nil
}

// DecodeMessage decodes []byte pertaining to the request
func (p *PSRequest) DecodeMessage() ([]byte, error) {
	var err error
	if data, err := base64.StdEncoding.DecodeString(p.Msg.Data); err == nil {
		return data, err
	}
	return nil, err
}

// PublishHaRTAssetInfoRequest sends a request for asset info update for given assets
func PublishHaRTAssetInfoRequest(ctx context.Context, assets []string) error {
	// Create a pubsub topic for publish to HaRT for update
	conf := config.Get(ctx).GetHart()
	batchSize := int(conf.GetBatchSize()) // Convert uint32 to int.
	if batchSize == 0 {
		return errors.New("PublishHaRTAssetInfoRequest - batch_size cannot be 0. Set correct configuration")
	}
	proj := conf.GetProject()
	topic := conf.GetTopic()
	client, err := pubsub.NewClient(ctx, proj)
	var top *pubsub.Topic
	if err != nil {
		return errors.Fmt("PublishHaRTAssetInfoRequest - Failed to publish asset info update request to %s: %w", proj, err)
	}
	// Return resources at the end of request
	defer client.Close()

	top = client.Topic(topic)
	// Topic's publish methods creates a few go routines. Call stop before returning.
	defer top.Stop()

	// Accumulate all error messages to a single error.
	var errs []error

	for i := 0; i < len(assets); i += batchSize {
		msg := &ufspb.AssetInfoRequest{}
		if (i + batchSize) <= len(assets) {
			msg.AssetTags = assets[i : i+batchSize]
		} else {
			msg.AssetTags = assets[i:]
		}
		data, e := proto.Marshal(msg)
		if e != nil {
			errs = append(errs, errors.Fmt("Failed to marshal message %v: %w", msg, e))
			continue
		}
		result := top.Publish(ctx, &pubsub.Message{
			Data: data,
		})
		// Wait until the transaction is completed
		s, e := result.Get(ctx)
		if e != nil {
			errs = append(errs, errors.Fmt("PubSub req %v failed: %s", s, e))
			continue
		}
	}

	return errors.Join(errs...)
}

// PublishHeartbeat publishes a heartbeat event (containing no useful information, just that the service is alive) to another project.
func PublishHeartbeat(ctx context.Context, myProject string, theirProject string) (*ufspb.Heartbeat, error) {
	client, err := pubsub.NewClient(ctx, theirProject)
	if err != nil {
		return nil, errors.Fmt("failed to publish heartbeat %w", err)
	}
	utcNow := time.Now().UTC()
	req := &ufspb.Heartbeat{
		SourceCloudProject: myProject,
		Timestamp:          timestamppb.New(utcNow),
	}
	data, err := jsonutil.JSONPBMarshaller.MarshalToString(req)
	if err != nil {
		return nil, err
	}
	topic := client.Topic("heartbeat")
	publishResult := topic.Publish(ctx, &pubsub.Message{
		Data: []byte(data),
	})
	id, err := publishResult.Get(ctx)
	logging.Infof(ctx, "publish heartbeat result is %d", id)
	return req, err
}
