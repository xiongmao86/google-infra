#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

oldpwd="$PWD"

double_quote=\"
td="$(mktemp -d)"

repo="$(cat ./3pp.pb | grep repo | awk '{print $2}' | tr -d "$double_quote")"

pushd "$td"
git clone --depth 1 "$repo"
pushd "$(find . -mindepth 1 -maxdepth 1 -type d)"
mkdir -p out
bash "$oldpwd"/install.sh "$td"/out /usr
popd
popd
