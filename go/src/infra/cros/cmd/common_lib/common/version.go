// Copyright 2025 The Chromium Authors
// Use of this source code is governed by a BSD-style license that can be
// found in the LICENSE file.

package common

import (
	"fmt"
	"log"
	"runtime/debug"
)

// VersionSummary returns a summary of the current executable's version information.
func VersionSummary() (version string, ok bool) {
	if buildInfo, ok := debug.ReadBuildInfo(); ok {
		version := "unknown"
		date := ""
		modified := ""
		for _, tag := range buildInfo.Settings {
			if tag.Key == "vcs.revision" {
				version = tag.Value
			}
			if tag.Key == "vcs.time" {
				date = tag.Value
			}
			if tag.Key == "vcs.modified" && tag.Value == "true" {
				modified = " (modified)"
			}
		}
		ver := fmt.Sprintf("%s%s @ %s", version, modified, date)
		log.Printf("Version Info: %s", buildInfo.Settings)
		return ver, true
	}
	return "", false
}
