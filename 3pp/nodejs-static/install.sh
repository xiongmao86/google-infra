#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# The build environment may not have sys/random.h, so we disable
# getrandom() to avoid a build failure.
export CFLAGS="${CFLAGS} -DGETRANDOM_SYSCALL_H=0"

./configure --prefix="$PREFIX" --fully-static
make -j$(nproc)
make install
