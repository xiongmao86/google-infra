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

export CFLAGS="-I${DEPS_PREFIX}/include"
export CGO_CFLAGS="${CFLAGS}"

export LDFLAGS="-L${DEPS_PREFIX}/lib -lassuan -lgpg-error -lgpgme -lm"
export CGO_LDFLAGS="${LDFLAGS}"

make podman

test -f ./bin/podman

make podman-remote

make rootlessport

make quadlet

make docs

make install
