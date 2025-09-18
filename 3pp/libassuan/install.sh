#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX=$1
DEPS_PREFIX=$2

echo FIND DEPS PREFIX
find $DEPS_PREFIX
echo FIND HERE
find .

sh autogen.sh
./configure \
	--enable-maintainer-mode \
        --disable-shared \
        --enable-static \
        --host="$CROSS_TRIPLE" \
        --prefix="$PREFIX" \
        --with-libgpg-error-prefix="$DEPS_PREFIX" \
make
make install
popd
