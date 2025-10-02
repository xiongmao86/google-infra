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

url="$(cat ./3pp.pb | grep download_url | awk '{print $2}' | tr -d "$double_quote")"

pushd "$td"
wget "$url"
tar xvf "$(basename "$url")"
pushd "$(find . -mindepth 1 -maxdepth 1 -type d)"
mkdir -p out
bash "$oldpwd"/install.sh "$td"/out /
popd
popd

