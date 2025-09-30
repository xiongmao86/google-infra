#!/bin/bash
# Copyright 2021 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

# Get latest release tag following GitHub redirect
github_latest_release() {
  basename "$(curl --silent --location --head -o /dev/null -w '%{url_effective}' "https://github.com/$1/releases/latest")"
}

CMD="$1"

latest_tflint=$(github_latest_release terraform-linters/tflint)
latest_tflint_gcp=$(github_latest_release terraform-linters/tflint-ruleset-google)

if [[ "${CMD}" == "latest" ]]; then
   echo "${latest_tflint}_${latest_tflint_gcp}"
   exit 0
fi

if [[ "${CMD}" = "get_url" ]]; then
  echo "{\"url\" : ["
  echo "  \"https://github.com/terraform-linters/tflint/archive/refs/tags/${latest_tflint}.tar.gz\","
  echo "  \"https://github.com/terraform-linters/tflint-ruleset-google/archive/refs/tags/${latest_tflint_gcp}.tar.gz\""
  echo " ],"
  echo " \"ext\" : \".tar.gz\""
  echo "}"
  exit 0
fi
