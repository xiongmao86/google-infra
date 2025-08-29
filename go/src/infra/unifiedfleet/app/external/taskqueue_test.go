// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package external

import (
	"context"
	"os"
	"testing"

	"go.chromium.org/luci/common/testing/ftt"
	"go.chromium.org/luci/common/testing/truth/assert"
	"go.chromium.org/luci/common/testing/truth/should"
	"go.chromium.org/luci/server/tq"

	ufspb "go.chromium.org/infra/unifiedfleet/api/v1/models"
	"go.chromium.org/infra/unifiedfleet/app/config"
	"go.chromium.org/infra/unifiedfleet/app/util"
)

var testTaskClassID = "test-ufs-change-tq-pubsub"

func TestMain(m *testing.M) {
	tq.RegisterTaskClass(tq.TaskClass{
		ID:          testTaskClassID,
		Prototype:   &ufspb.EntityUpdate{},
		Kind:        tq.NonTransactional,
		TopicPicker: topicPicker,
	})
	os.Exit(m.Run())
}

func withTestContext(ctx context.Context) context.Context {
	ctx = config.Use(ctx, &config.Config{
		ChangePubSub: &config.ChangePubSub{
			OldBrowserLabAdminRealmTopic:  "old-browser-lab-admin-topic",
			BrowserLabAdminRealmTopic:     "browser-lab-admin-topic",
			AtlLabAdminRealmTopic:         "atl-lab-admin-topic",
			AtlLabChromiumAdminRealmTopic: "atl-lab-chromium-admin-topic",
			AcsLabAdminRealmTopic:         "acs-lab-admin-topic",
			SatLabInternalUserRealmTopic:  "satlab-internal-user-topic",
		},
	})
	return ctx
}

// TestPublishChangeMessage tests the publishChangeMessage function.
func TestPublishChangeMessage(t *testing.T) {
	t.Parallel()
	ctx := withTestContext(context.Background())
	ftt.Run("TestPublishChangeMessage", t, func(t *ftt.Test) {
		t.Run("publish update messages", func(t *ftt.Test) {
			ctx, s := tq.TestingContext(ctx, nil)

			// Temporarily replace the package-level taskclassId with our test-specific ID.
			oldTaskClassID := taskclassId
			taskclassId = testTaskClassID
			defer func() { taskclassId = oldTaskClassID }()

			payload := &ufspb.EntityUpdate{
				EntityId: "test-entity-update",
				Realm:    util.BrowserLabAdminRealm,
			}

			// Test update
			err := publishChangeMessage(ctx, payload)
			assert.NoErr(t, err)

			tasks := s.Tasks()
			assert.Loosely(t, tasks, should.HaveLength(1))
		})
		t.Run("publish delete messages", func(t *ftt.Test) {
			ctx, s := tq.TestingContext(ctx, nil)

			// Temporarily replace the package-level taskclassId with our test-specific ID.
			oldTaskClassID := taskclassId
			taskclassId = testTaskClassID
			defer func() { taskclassId = oldTaskClassID }()

			payload := &ufspb.EntityUpdate{
				EntityId: "test-entity-delete",
				Realm:    util.BrowserLabAdminRealm,
				Deleted:  true,
			}

			// Test delete
			err := publishChangeMessage(ctx, payload)
			assert.NoErr(t, err)

			tasks := s.Tasks()
			assert.Loosely(t, tasks, should.HaveLength(1))
		})
	})
}

func TestTopicPicker(t *testing.T) {
	t.Parallel()
	ctx := withTestContext(context.Background())
	ftt.Run("TestTopicPicker", t, func(t *ftt.Test) {
		testCases := []struct {
			name    string
			realm   string
			topic   string
			wantErr bool
		}{
			{"OldBrowserLabAdminRealm", util.OldBrowserLabAdminRealm, "old-browser-lab-admin-topic", false},
			{"BrowserLabAdminRealm", util.BrowserLabAdminRealm, "browser-lab-admin-topic", false},
			{"AtlLabAdminRealm", util.AtlLabAdminRealm, "atl-lab-admin-topic", false},
			{"AtlLabChromiumAdminRealm", util.AtlLabChromiumAdminRealm, "atl-lab-chromium-admin-topic", false},
			{"AcsLabAdminRealm", util.AcsLabAdminRealm, "acs-lab-admin-topic", false},
			{"SatLabInternalUserRealm", util.SatLabInternalUserRealm, "satlab-internal-user-topic", false},
			{"UnknownRealm", "unknown-realm", "", true},
		}

		for _, tc := range testCases {
			t.Run(tc.name, func(t *ftt.Test) {
				task := &tq.Task{
					Payload: &ufspb.EntityUpdate{
						Realm: tc.realm,
					},
				}
				topic, err := topicPicker(ctx, task)
				if tc.wantErr {
					assert.Loosely(t, err, should.NotBeNil)
				} else {
					assert.NoErr(t, err)
				}
				assert.That(t, topic, should.Equal(tc.topic))
			})
		}
	})
}

func TestPayloadWithMetadata(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ftt.Run("TestPayloadWithMetadata", t, func(t *ftt.Test) {
		t.Run("payload with metadata happy path", func(t *ftt.Test) {
			entityUpdate := &ufspb.EntityUpdate{
				EntityType: "test-type",
			}
			payload, err := payloadWithMetadata(ctx, entityUpdate)
			assert.NoErr(t, err)
			assert.That(t, payload.Meta["entity_type"], should.Equal("test-type"))
		})
	})
}

func TestPublishChangeMessageWithMock(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	ftt.Run("TestPublishChangeMessageWithMock", t, func(t *ftt.Test) {
		t.Run("publish change message with mock happy path", func(t *ftt.Test) {
			var receivedPayload *ufspb.EntityUpdate
			mockPublish := func(ctx context.Context, payload *ufspb.EntityUpdate) error {
				receivedPayload = payload
				return nil
			}
			ctx := installPubsubHandler(ctx, mockPublish)

			payload := &ufspb.EntityUpdate{
				EntityId: "test-entity",
			}
			err := PublishChangeMessage(ctx, payload)
			assert.NoErr(t, err)
			assert.Loosely(t, receivedPayload, should.Resemble(payload))
		})
	})
}

func TestPublishChangeMessageWithDispatcher(t *testing.T) {
	t.Parallel()
	ctx := withTestContext(context.Background())
	ftt.Run("TestPublishChangeMessageWithDispatcher", t, func(t *ftt.Test) {
		t.Run("Payload with known realm publishes task", func(t *ftt.Test) {
			ctx, s := tq.TestingContext(ctx, nil)

			// Temporarily replace the package-level taskclassId with our test-specific ID.
			oldTaskClassID := taskclassId
			taskclassId = testTaskClassID
			defer func() { taskclassId = oldTaskClassID }()

			ctx = installPubsubHandler(ctx, func(ctx context.Context, payload *ufspb.EntityUpdate) error {
				return publishChangeMessage(ctx, payload)
			})

			payload := &ufspb.EntityUpdate{
				EntityId: "test-entity",
				Realm:    util.BrowserLabAdminRealm,
			}
			err := PublishChangeMessage(ctx, payload)
			assert.NoErr(t, err)

			tasks := s.Tasks()
			assert.Loosely(t, tasks, should.HaveLength(1))
			task := tasks[0]
			assert.That(t, task.Class, should.Equal(testTaskClassID))
			assert.Loosely(t, task.Payload, should.Resemble(payload))
		})
		t.Run("Payload with unknown realm does not publish task", func(t *ftt.Test) {
			ctx, s := tq.TestingContext(ctx, nil)

			// Temporarily replace the package-level taskclassId with our test-specific ID.
			oldTaskClassID := taskclassId
			taskclassId = testTaskClassID
			defer func() { taskclassId = oldTaskClassID }()

			ctx = installPubsubHandler(ctx, func(ctx context.Context, payload *ufspb.EntityUpdate) error {
				return publishChangeMessage(ctx, payload)
			})

			payload := &ufspb.EntityUpdate{
				EntityId: "test-entity",
				Realm:    "unknown-test-realm",
			}
			err := PublishChangeMessage(ctx, payload)
			assert.NoErr(t, err)

			tasks := s.Tasks()
			assert.Loosely(t, tasks, should.HaveLength(0))
		})
	})
}
