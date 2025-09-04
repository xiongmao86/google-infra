#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

export CGO_CFLAGS="-I$DEPS_PREFIX/include"
export CGO_LDFLAGS="-L$DEPS_PREFIX/lib"

ls -al $PREFIX
ls -al $DEPS_PREFIX
ls -al $DEPS_PREFIX/lib

mkdir -p "${PREFIX}/kythe-go"
go build -o "${PREFIX}/kythe-go" ./...
