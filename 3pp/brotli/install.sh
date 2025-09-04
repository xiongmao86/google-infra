#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

mkdir cmake-build
cd cmake-build
cmake .. \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX="$PREFIX"
cmake --build . --config Release --target install -j "$(nproc)"

# Allow dependent 3pp packages to always use `-L$DEPS_PREFIX/lib`.
# TODO: this doesn't seem to work?
mkdir -p $PREIFX/lib
(cd $PREFIX/lib && [ -z "$(ls ../lib64/* 2>/dev/null)" ] || ln -s ../lib64/* ./)
