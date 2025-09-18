#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# This package's build script expects to run out of a git repository.
# Make an empty one to placate it.
git init -C .
git commit --allow-empty -m 'hi'

make static
