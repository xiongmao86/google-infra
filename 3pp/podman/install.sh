#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# The podman script likes using git to get information about the repo it is
# in. We need to tell it not to do that.
export EPOCH_TEST_COMMIT=true
export COMMIT_NO="aaaaaaaaaaaa"
export GIT_COMMIT="$COMMIT_NO"

export DESTDIR="$PREFIX"

make podman

test -f ./bin/podman

make podman-remote

make install
