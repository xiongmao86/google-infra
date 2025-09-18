#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# output on test machine (with redactions).
# Note that it contains 'libseccomp'.
# I can't tell whether this is a problem or not.
#
# sh:2 $ ldd ./runc | awk '{print $1}' | tr '[0-9]' '#'
# linux-vdso.so.#
# libseccomp.so.#
# libc.so.#
# /lib##/ld-linux-x##-##.so.#
#
# Interesting flag choices.
#
# -a -- always rebuild everything, ignore the cache. (This is fine, the build is fast anyway)
# -x -- extremely verbose output. It's possible that our version of runc isn't self-contained enough
#       and we need to modify the build in some way to make it actually do what we want. `-x` lets
#       us see what commands are actually run, which gives us a chance to modify the build.
#
#  Never mind. -a -x is unreadably verbose. Don't do it.
#
# -ldflags '-linkmode external -extldflags -static' comes from https://stackoverflow.com/a/38900253

export CGO_CFLAGS="-I$DEPS_PREFIX/include"
export CGO_LDFLAGS="-L$DEPS_PREFIX/lib -Wl,--start-group -lc -lpthread -lresolv -Wl,--end-group"

# If you don't set CGO_ENABLED=1 here, this is what you get.
# """-buildmode=pie requires external (cgo) linking, but cgo is not enabled"""
# It is okay though. We check at the end that the whole thing is statically linked.
# This might bite us on alpine-based containers.
export CGO_ENABLED=1
go build -ldflags "-linkmode external -extldflags -static"  -trimpath "-buildmode=pie" -tags "seccomp urfave_cli_no_docs" -o runc .

# Test the binary.
./runc --version

# Test that it is statically linked.
ldd ./runc | grep -q 'not a dynamic'

# install the binary
cp ./runc "$PREFIX"/bin/runc
