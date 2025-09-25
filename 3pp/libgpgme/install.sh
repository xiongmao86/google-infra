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
  "CPPFLAGS=-I${DEPS_PREFIX}/include"
  "CFLAGS=-I${DEPS_PREFIX}/include"
  "LDFLAGS=-L${DEPS_PREFIX}/lib"
)

# This is an absurd hack to avoid the following error:
#
# GNUPGHOME=/b/s/w/ir/cache/pkgbuild/temp/libgpgme-0qvm90v4e6c56vvbr7q52i9bm4-1675319942/gpgme-2.0.1/tests/gpg LC_ALL=C GPG_AGENT_INFO= top_srcdir=../.. gpgconf --kill all
# echo disable-scdaemon >> ./gpg-agent.conf
# gpgconf: invalid option "--kill"
# make[3]: [gpg-sample.stamp] Error 2 (ignored)
# /usr/bin/mkdir -p ./private-keys-v1.d
# for k in [[redacted keys]]; do \
#   cp ./$k private-keys-v1.d/$k.key; \
# done
#
# I think the root cause here is some kind of version skew between gpgconf and the other packages,
# but it is hard to say for sure.
rm -rf ./tests
mkdir -p ./tests
echo 'all:' > ./tests/Makefile

# Try to help libassuan find libgpg-error (already packaged).
export PKG_CONFIG_PATH="${PKG_CONFIG_PATH}:${DEPS_PREFIX}/lib/pkgconfig"

# Point to the hacked-up, relocatable gpg-error-config that we wrote for gpg-error.
export GPG_ERROR_CONFIG="${DEPS_PREFIX}"/bin/gpg-error-config

# Point to the hacked-up, relocatable libassuan-config that we wrote for libassuan.
export LIBASSUAN_CONFIG="${DEPS_PREFIX}"/bin/libassuan-config

if [[ -n "${CROSS_TRIPLE}" ]]; then
  _CONFIG_ARGS=( "${_CONFIG_ARGS[@]}" "--host=${CROSS_TRIPLE}" )
fi

sh autogen.sh
./configure "${_CONFIG_ARGS[@]}"
make -j"$(nproc || echo 3)"
make install
