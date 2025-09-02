#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

mkdir -p "${PREFIX}/kythe-go"
go build -o "${PREFIX}/kythe-go" ./...
