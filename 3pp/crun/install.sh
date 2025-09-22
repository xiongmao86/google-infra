#!/bin/bash

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail
PREFIX=$1
DEPS_PREFIX=$2

echo DEPS
find "$DEPS_PREFIX"
# For extra debuggability, show us what files are unpacked where.
echo ME
find .

_CONFIG_ARGS=(
  "--disable-shared"
  "--prefix=${PREFIX}"
  "CFLAGS=-I${DEPS_PREFIX}/include"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

export AUTORECONF="$(which autoreconf)"
export AUTORECONF_DIR="$(dirname "$AUTORECONF")"
export AUTORECONF_GRANDPARENT="$(dirname "$AUTORECONF_DIR")"
export AC_MACRODIR="$AUTORECONF_GRANDPARENT"/share/autoconf
export AUTOCONF="$AUTORECONF_DIR"/autoconf
export AUTOM4TE="$AUTORECONF_DIR"/autom4te
# autom4ke is in another package.
export AUTOMAKE="$(which automake)"
# Libtoolize is in another package.
export LIBTOOLIZE="$(which libtoolize)"
export autom4te_perllibdir="$AUTORECONF_GRANDPARENT/share/autoconf"

echo AUTORECONF_GRANDPARENT
find "$AUTORECONF_GRANDPARENT"

autoreconf -i -v -f
./configure "${_CONFIG_ARGS[@]}" || cat config.log
echo 1020
make -j "$(nproc)"
echo 1030
make install
echo 1040
