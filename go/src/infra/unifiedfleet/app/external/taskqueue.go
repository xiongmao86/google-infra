// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package external

import (
	"context"
	"fmt"
	"time"

	"google.golang.org/protobuf/encoding/protojson"
	"google.golang.org/protobuf/proto"
	"google.golang.org/protobuf/types/known/timestamppb"

	"go.chromium.org/luci/common/errors"
	"go.chromium.org/luci/common/logging"
	"go.chromium.org/luci/server/tq"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	"go.chromium.org/infra/unifiedfleet/app/config"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

var taskclassId = "ufs-change-tq-pubsub"

type publish func(ctx context.Context, payload *ufspb.EntityUpdate) error

func publishChangeMessage(ctx context.Context, payload *ufspb.EntityUpdate) error {
	var title string
	if payload.GetDeleted() {
		payload.UpdateTime = timestamppb.Now()
		title = fmt.Sprintf("Delete %s:%s", payload.GetEntityId(), payload.GetUpdateTime().AsTime().Format(time.RFC3339Nano))
	} else {
		title = fmt.Sprintf("Update %s:%s", payload.GetEntityId(), payload.GetUpdateTime().AsTime().Format(time.RFC3339Nano))
	}
	task := &tq.Task{
		Title:   title,
		Payload: payload,
	}
	if _, err := topicPicker(ctx, task); err != nil {
		logging.Infof(ctx, "Skipping pubsub publish: %w", err)
		return nil
	}
	return tq.AddTask(ctx, task)
}

func installPubsubHandler(ctx context.Context, p publish) context.Context {
	return context.WithValue(ctx, &taskclassId, p)
}

func PublishChangeMessage(ctx context.Context, payload *ufspb.EntityUpdate) error {
	if f, _ := ctx.Value(&taskclassId).(publish); f != nil {
		return f(ctx, payload)
	}
	return nil
}

func RegisterChangeHandler(ctx context.Context, prod bool) context.Context {
	tq.RegisterTaskClass(tq.TaskClass{
		ID:          taskclassId,
		Prototype:   &ufspb.EntityUpdate{},
		Kind:        tq.Transactional,
		TopicPicker: topicPicker,
		Custom:      payloadWithMetadata,
	})
	return installPubsubHandler(ctx, func(ctx context.Context, payload *ufspb.EntityUpdate) error {
		if !prod {
			return nil
		}
		return publishChangeMessage(ctx, payload)
	})

}

// topicPicker gets the pubsub topic based on the realm
func topicPicker(ctx context.Context, task *tq.Task) (string, error) {
	entityUpdate := task.Payload.(*ufspb.EntityUpdate)
	switch entityUpdate.GetRealm() {
	case util.OldBrowserLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetOldBrowserLabAdminRealmTopic(), nil
	case util.BrowserLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetBrowserLabAdminRealmTopic(), nil
	case util.AtlLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetAtlLabAdminRealmTopic(), nil
	case util.AtlLabChromiumAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetAtlLabChromiumAdminRealmTopic(), nil
	case util.AcsLabAdminRealm:
		return config.Get(ctx).GetChangePubSub().GetAcsLabAdminRealmTopic(), nil
	case util.SatLabInternalUserRealm:
		return config.Get(ctx).GetChangePubSub().GetSatLabInternalUserRealmTopic(), nil
	default:
		return "", errors.Fmt("Cannot find pubsub topic for the realm %s", entityUpdate.GetRealm())
	}
}

// payloadWithMetadata adds an entity_type annotation for subscriber filtering
func payloadWithMetadata(ctx context.Context, m proto.Message) (*tq.CustomPayload, error) {
	entityUpdate := m.(*ufspb.EntityUpdate)
	blob, err := (protojson.MarshalOptions{Indent: "\t"}).Marshal(entityUpdate)
	if err != nil {
		return nil, err
	}
	return &tq.CustomPayload{
		Meta: map[string]string{"entity_type": entityUpdate.GetEntityType()},
		Body: blob,
	}, nil
}
