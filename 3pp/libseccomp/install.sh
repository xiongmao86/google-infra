#!/bin/bash

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail
PREFIX=$1
DEPS_PREFIX=$2

# For extra debuggability, show us what files are unpacked where.
find .


sh autogen.sh
mkdir build
pushd build
../configure --enable-maintainer-mode --disable-shared --enable-static --host="$CROSS_TRIPLE" --prefix="$PREFIX"
make
make install
popd
