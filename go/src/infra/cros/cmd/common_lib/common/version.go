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
func getBuildInfo() (revision, date, modified string, ok bool) {
	buildInfo, ok := debug.ReadBuildInfo()
	if !ok {
		return "", "", "", false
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
		log.Printf("buildInfo.Settings: %s", buildInfo.Settings)
	}
	return revision, date, modified, true
}

// Version returns a formatted version string from the build info, if available.
// It returns the version string and a boolean indicating if the info was found.
func Version() (version string, ok bool) {
	revision, date, modified, ok := getBuildInfo()
	if !ok {
		return "", false
	}
	return fmt.Sprintf("%s%s @ %s", revision, modified, date), true
}

// VersionSummary returns a summary of the current executable's version information and logs it.
func VersionSummary() (version string, ok bool) {
	ver, ok := Version()
	if ok {
		log.Printf("Version Info: %s", ver)
	}
	return ver, ok
}
