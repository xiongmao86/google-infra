// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"fmt"
	"log"
	"runtime/debug"
)

// getBuildInfo reads build information from the running binary.
// It extracts the VCS revision, commit time, and modified status.
func getBuildInfo() (revision, date, modified string, buildSettings []debug.BuildSetting, ok bool) {
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		return "", "", "", nil, false
	}

	revision = "unknown" // Default revision if not found in build settings
	for _, setting := range buildInfo.Settings {
		switch setting.Key {
		case "vcs.revision":
			revision = setting.Value
		case "vcs.time":
			date = setting.Value
		case "vcs.modified":
			if setting.Value == "true" {
				modified = " (modified)"
			}
		}
	}
	return revision, date, modified, buildInfo.Settings, true
}

// Version returns a formatted version string from the build info, if available.
// It returns the version string and a boolean indicating if the info was found.
func Version() (version string, ok bool) {
	revision, date, modified, _, ok := getBuildInfo()
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%s%s @ %s", revision, modified, date), true
}

// VersionSummary returns a summary of the current executable's version information and logs it.
func VersionSummary() (version string, ok bool) {
	revision, date, modified, buildSettings, ok := getBuildInfo()
	ver := fmt.Sprintf("%s%s @ %s", revision, modified, date)
	if ok {
		log.Printf("Version Info: %s", ver)
		log.Printf("buildSettings: %v", buildSettings)
	}
	return ver, ok
}
