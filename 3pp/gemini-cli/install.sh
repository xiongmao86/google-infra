#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x

PREFIX="$1"
DEPS_PREFIX="$2"

npm install --prefix "$PREFIX" @google/gemini-cli
