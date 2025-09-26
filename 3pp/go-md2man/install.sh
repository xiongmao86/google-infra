#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

make

mkdir -p "$PREFIX"/bin
install -c -m 755 ./bin/go-md2man "$PREFIX"/bin/go-md2man
