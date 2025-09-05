#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# This is an unofficial packaging of Kythe's Go binaries to
# workaround official binaries being built only for linux-amd64,
# so place the resulting output accordingly.
export GOBIN="${PREFIX}/kythe-go"

# Need CGO to know of Brotli and LevelDB static lib dependencies.
# Brotli needs lstdc++ and libm. LevelDB needs lpthread.
export CGO_CFLAGS="-I$DEPS_PREFIX/include"
if [[ $OSTYPE = darwin* ]]; then
  export CGO_LDFLAGS="-L$DEPS_PREFIX/lib -lc++ -lm -lleveldb -lbrotlidec -lbrotlienc -lbrotlicommon"
else
  # Specify linker group to prevent undefined dependency ordering.
  # (e.g. brotlidec/brotlienc need brotlicommon)
  export CGO_LDFLAGS="-L$DEPS_PREFIX/lib -lstdc++ -lm -Wl,--start-group -lleveldb -lbrotlidec -lbrotlienc -lbrotlicommon -lpthread -Wl,--end-group"
fi

go install ./...
