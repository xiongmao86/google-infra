#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

export CFLAGS="-DHAVE_SYS_RANDOM_H=0"
export CXXFLAGS="-DHAVE_SYS_RANDOM_H=0"

cd deps/cares
ac_cv_header_sys_random_h=no ./configure
mv src/lib/ares_config.h config/linux/ares_config.h
cd ../..
ac_cv_header_sys_random_h=no ./configure --prefix="$PREFIX" --fully-static
make -j$(nproc)
make install
