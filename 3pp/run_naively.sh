#!/bin/sh

set -x

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

# Run a build on your current machine with *no* isolation from the
# environment. Don't use docker. Don't use podman. Don't even try to
# parse 3pp.pb correctly, use grep and extract what you want.

# Don't grab dependencies correctly, just use whatever you can find from
# the host system.

export RUNNING_UNDER_RUN_NAIVELY=1

die() {
  1>&2 printf '%s\n' "$@"
  exit 1
}

old_dir="$PWD"

# Without this, Gerrit gets confused about the syntax highlighting of this file.
double_quote=\"

test -f "${old_dir}/3pp.pb" || die 'no 3pp.pb file'
test -f "${old_dir}/install.sh" || die 'no install file'

defd="$(mktemp -d)" || die 'failed to make defensive directory'
td="$(mktemp -d)" || die 'failed to make temporary directory'

cd -P -- "$defd" || die 'failed to go to defensive directory'

download_url="$(cat "${old_dir}"/3pp.pb | grep download_url | awk '{print $2}' | tr -d "$double_quote")"

if test -n "$download_url"; then
  mkdir _wget || die 'failed to make _wget dir'
  (cd _wget && wget "$download_url") || die 'failed to download'
  tarball="$( (cd _wget && command ls -1) )" || die 'failed to get tarball name'
  mv _wget/"$tarball" ./"$tarball" || die 'failed to move tarball'
  rmdir _wget || die 'failed to clean up _wget'
  tar xvf "$tarball" || die 'failed to unpack'
  directory="$( find . -mindepth 1 -maxdepth 1 -type d )" || die 'failed to compute directory'
  cd -P -- "$directory" || die 'failed to cd to directory'
  # unpack into the temporary directory.
  # get deps from the root filesystem lol.
  bash "${old_dir}/install.sh" "$td" / || die 'failed to build'
fi
