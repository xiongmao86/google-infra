#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# Try to help libassuan find libgpg-error (already packaged).
export PKG_CONFIG_PATH="${PKG_CONFIG_PATH}:${DEPS_PREFIX}/lib/pkgconfig"

# Point to the hacked-up, relocatable gpg-error-config that we wrote for gpg-error.
export GPG_ERROR_CONFIG="${DEPS_PREFIX}"/bin/gpg-error-config

_CONFIG_ARGS=(
  "--enable-maintainer-mode"
  "--enable-static"
  "--disable-shared"
  "--prefix=${PREFIX}"
  "CFLAGS=-I${DEPS_PREFIX}/include"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

sh autogen.sh
./configure "${_CONFIG_ARGS[@]}"
make -j3
make install

cat src/libassuan-config | awk '/^prefix=/ { print "prefix=$(cd -P \"$(dirname -- \"$0\")\" && cd .. && pwd -P)"; next } 1 { print }' > src/libassuan-config.NEW
rm src/libassuan-config
mv src/libassuan-config.NEW src/libassuan-config
install -c -m 755 src/libassuan-config "$PREFIX"/bin
