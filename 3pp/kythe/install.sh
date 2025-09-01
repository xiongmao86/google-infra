#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

# Bazel requires USER to be set, see this bug:
# https://github.com/bazelbuild/bazel/issues/16500
export USER="unused_placeholder_user"
export JAVA_HOME=$DEPS_PREFIX/current

# The source is the GitHub repo: https://github.com/kythe/kythe
cd kythe
# Build Kythe with Bazel and chromium/third_party/jdk
bazel build //kythe/release
# Kythe release tar.gz is at bazel-bin/kythe/release/kythe-vX.X.X.tar.gz and
# has a top-level directory kythe-vX.X.X which needs to be accounted for
tar -xzf "$(bazel info bazel-bin)/kythe/release/kythe-v$_3PP_VERSION.tar.gz" --strip-components=1 -C "$PREFIX"
