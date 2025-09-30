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
  "--with-npth-prefix=${DEPS_PREFIX}"
  "--with-libgcrypt-prefix=${DEPS_PREFIX}"
  "--with-libksba-prefix=${DEPS_PREFIX}"
  "CPPFLAGS=-I${DEPS_PREFIX}/include"
  "CFLAGS=-I${DEPS_PREFIX}/include"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

# Try to help libassuan find libgpg-error (already packaged).
export PKG_CONFIG_PATH="${PKG_CONFIG_PATH}:${DEPS_PREFIX}/lib/pkgconfig"

# Point to the hacked-up, relocatable gpg-error-config that we wrote for gpg-error.
export GPG_ERROR_CONFIG="${DEPS_PREFIX}"/bin/gpg-error-config
test -f "$GPG_ERROR_CONFIG"
test -x "$GPG_ERROR_CONFIG"

# Point to the hacked-up, relocatable libassuan-config that we wrote for libassuan.
export LIBASSUAN_CONFIG="${DEPS_PREFIX}"/bin/libassuan-config
test -f "$LIBASSUAN_CONFIG"
test -x "$LIBASSUAN_CONFIG"

# Point to the hacked-up, relocatable kbsa-config that we wrote for ksba.
export KSBA_CONFIG="${DEPS_PREFIX}"/bin/ksba-config
test -f "$KSBA_CONFIG"
test -x "$KSBA_CONFIG"

# Point to the hacked-up, relocatable npth-config that we wrote for npth.
export NPTH_CONFIG="${DEPS_PREFIX}"/bin/npth-config
test -f "$NPTH_CONFIG"
test -x "$NPTH_CONFIG"

# Point to the hacked-up, relocatable libgcrypt-config that we wrote for libgcrypt.
export LIBGCRYPT_CONFIG="${DEPS_PREFIX}"/bin/libgcrypt-config
test -f "$LIBGCRYPT_CONFIG"
test -x "$LIBGCRUPT_CONFIG"


if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

sh autogen.sh
./configure "${_CONFIG_ARGS[@]}"
make -j"$(nproc || echo 3)"
make install
