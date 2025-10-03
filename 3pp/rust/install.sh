#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# This thing will bootstrap itself from the internet,
# annoyingly, by fetching a rust binary and using that to build rust.
#
# Theoretically you can bootstrap rust from an old rust compiler
# written in OCaml ... and I've heard rumors about a minimal one
# written in C++, but \shruggie .
./configure
make -j"$(nproc || echo 3)"
make install
