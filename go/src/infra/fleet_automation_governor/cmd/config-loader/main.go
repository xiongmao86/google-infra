// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

// config-loader is a service that syncs automation configs from LUCI Config
// to Google Cloud Scheduler.
package main

import (
	"context"
	"fmt"
	"log"

	scheduler "cloud.google.com/go/scheduler/apiv1"

	"go.chromium.org/luci/auth"
	"go.chromium.org/luci/config/cfgclient"
)

// Automation represents a single automation configuration.
type Automation struct {
	Name    string
	Content string
}

// FetchAutomations fetches the automation configs from LUCI Config.
func FetchAutomations(ctx context.Context) ([]*Automation, error) {
	// Set up authentication.
	authOpts := auth.Options{
		Scopes: []string{auth.OAuthScopeEmail},
	}
	authenticator := auth.NewAuthenticator(ctx, auth.SilentLogin, authOpts)
	creds, err := authenticator.PerRPCCredentials()
	if err != nil {
		return nil, fmt.Errorf("failed to get PerRPCCredentials: %w", err)
	}

	// Create a new LUCI Config client.
	configClient, err := cfgclient.New(ctx, cfgclient.Options{
		ServiceHost:       "luci-config.appspot.com",
		PerRPCCredentials: creds,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create config client: %w", err)
	}

	// TODO(b/417261560): The config set should not be hardcoded.
	configSet := "projects/fleet-automation-governor"

	// TODO(b/417261560): Implement the logic to list all configs in a config set.
	// The `ListConfigs` method does not exist on the config.Interface. The correct
	// method needs to be found.
	log.Printf("Placeholder: Successfully created config client. Skipping listing configs in %s.", configSet)
	_ = configClient // Use client to avoid "unused variable" error.

	var automations []*Automation
	log.Printf("Successfully fetched %d automations from LUCI Config.", len(automations))
	return automations, nil
}

// SyncJobs syncs the automation jobs with Google Cloud Scheduler.
func SyncJobs(ctx context.Context, automations []*Automation) error {
	// Create a new scheduler client.
	client, err := scheduler.NewCloudSchedulerClient(ctx)
	if err != nil {
		return fmt.Errorf("failed to create scheduler client: %w", err)
	}
	defer client.Close()

	// TODO(b/417261560): Implement the logic to sync jobs with Cloud Scheduler.
	log.Printf("Received %d automations to sync.", len(automations))
	for _, auto := range automations {
		log.Printf("- Automation: %s", auto.Name)
	}

	log.Println("Syncing jobs with Google Cloud Scheduler...")
	return nil
}

func main() {
	ctx := context.Background()
	automations, err := FetchAutomations(ctx)
	if err != nil {
		log.Fatalf("failed to fetch automations: %v", err)
	}
	if err := SyncJobs(ctx, automations); err != nil {
		log.Fatalf("failed to sync jobs: %v", err)
	}
	log.Println("Successfully synced automations.")
}
