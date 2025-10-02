#!/bin/bash
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

die() {
  printf '%s\n' "$@" 1>&2
  exit 1
}

[[ -d "$HOME"/3pp-package-pool ]] || die 'If you want to use this script, you need ~/3pp-package-pool to store artifacts between runs.'

case "$#" in
  0) die 'please specify a package, for example "tools/cmake"' ;;
  *) : "do nothing"
esac

oldpwd="$PWD"
nominal_self_dir="$(dirname -- "$0")" || die 'failed to determine nominal self dir'
my_basename="$(basename -- "$0")" || die 'failed to get basename'
self="$( cd -P -- "$nominal_self_dir" && printf '%s/%s' "$(pwd -P)" "$my_basename" )" || die 'failed to find self'
selfdir="$(dirname -- "$self")" || die 'cannot find own directory'

cd -P -- "$selfdir" || die 'cannot go to self dir'

cd -P "../go/src/infra/" || die 'cannot go to go root'

# If we make it this far, report the duration unconditionally.
# This thing takes a LONG time to run, even for simple packages.
report_duration() {
  echo "ran in $SECONDS" 1>&2
}
trap report_duration EXIT INT HUP TERM

#TODO(gregorynisbet): Don't hardcode linux-amd64 and detect it instead.
go run "./tools/pkgbuild/cmd/edge" \
  -cipd-package-prefix=infra/3pp \
  -storage-dir="$HOME"/3pp-package-pool \
  -spec-pool="$selfdir" \
  -logging-level=debug \
  "$@" || die 'failed to build or whatever'
