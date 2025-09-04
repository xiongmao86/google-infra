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
  -DBUILD_SHARED_LIBS=OFF \
  -DCMAKE_BUILD_TYPE=Release \
  -DCMAKE_INSTALL_PREFIX="$PREFIX"
cmake --build . --config Release --target install -j "$(nproc)"

# CMake may output static libraries to $PREFIX/lib64.
# Allow dependent 3pp packages to reference using -L$DEPS_PREFIX/lib.
mkdir -p $PREFIX/lib
(
  # No work to do if lib64 wasn't created.
  cd "$PREFIX/lib64" 2>/dev/null || exit

  # Replicate the directory structure.
  # (Linking directories too would conflict with identically named directories
  # from other packages that get extracted to $DEPS_PREFIX.)
  find . -type d -exec mkdir -p "$PREFIX/lib/{}" \;

  # Create relative symlinks to all files.
  find . -type f -exec ln -s -r "$PREFIX/lib64/{}" "$PREFIX/lib/{}" \;
)
