#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"

# For the epoch, the podman make file expects to be in a git repo so let's make a fake one.
git init -C .
git commit --allow-empty -C . -m 'Fake commit'

make
