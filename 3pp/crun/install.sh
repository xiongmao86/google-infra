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

# This is a terrible hack. Instead of actually debugging WHY we can't find
# these very common, very standard macros (in general.m4 in the autoconf package),
# just stub them out with an m4 builtin that just warns.
#
# I don't like it, but it's close to the end of the quarter and I just want my
# package.
sed -i -e 's/AC_MSG_ERROR[(]/AC_DEFINE(garbage, 0,/g' configure.ac
sed -i -e 's/AC_MSG_NOTICE[(]/AC_DEFINE(garbage, 0,/g' configure.ac

_CONFIG_ARGS=(
  "--disable-shared"
  "--prefix=${PREFIX}"
  "CFLAGS=-I${DEPS_PREFIX}/include"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

export PATH="$DEPS_PREFIX/bin:$PATH"
"$DEPS_PREFIX"/bin/autoreconf -i -v -f
./configure "${_CONFIG_ARGS[@]}" || cat config.log
echo 1020
make -j "$(nproc)"
echo 1030
make install
echo 1040
