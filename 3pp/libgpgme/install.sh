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
  "--with-libtool-modification=never"
  "--with-libgpg-error-prefix=${DEPS_PREFIX}"
  "--with-libassuan-prefix=${DEPS_PREFIX}"
  "--disable-gpgconf-test"
  "--disable-gpg-test"
  "--disable-gpgsm-test"
  "--disable-g13-test"
  "CPPFLAGS=-I${DEPS_PREFIX}/include"
  "CFLAGS=-I${DEPS_PREFIX}/include"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

sh autogen.sh
./configure "${_CONFIG_ARGS[@]}"
make -j"$(nproc || echo 3)"
make install
