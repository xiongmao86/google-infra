#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

_CONFIG_ARGS=(
  "--enable-maintainer-mode"
  "--enable-static"
  "--disable-shared"
  "--prefix=${PREFIX}"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

sh autogen.sh
./configure "${_CONFIG_ARGS[@]}" || cat config.log
make -j"$(nproc || echo 3)"
make install

# Install a gpg-error-config script that is relocatable.
# This thing works by computing the "prefix" relative to where it is installed.
if test -a "$prefix/bin/gpg-error-config"; then
  exit 10
fi
cat src/gpg-error-config | awk '/^prefix=/ { print "prefix=$(cd -P \"$(dirname -- \"$0\")\" && cd .. && pwd -P)"; next } 1 { print }' > src/gpg-error-config.NEW
rm src/gpg-error-config
mv src/gpg-error-config.NEW src/gpg-error-config
install -c -m 755 src/gpg-error-config "$PREFIX"/bin

# Test it, just to make sure.
("$PREFIX"/bin/gpg-error-config || true) 2>&1 | grep -q '^Options'
