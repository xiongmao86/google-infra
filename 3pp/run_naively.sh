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

get_storage_d() {
  if [[ -n "${RUN_NAIVELY_CACHE_DIR}" ]]; then
    printf '%s' "${RUN_NAIVELY_CACHE_DIR}"
    return
  elif [[ -n "${XDG_CACHE_HOME}" ]]; then
    printf '%s/%s' "${XDG_CACHE_HOME}" 'run_naively.d'
    return
  else
    printf '%s' '/tmp/run_naively_storage.d'
    return
  fi
}

storage_d="$(get_storage_d)"
mkdir -p "$get_storage_d" || die "failed to make package pool dir ${package_pool_d}"

case "$#" in
  0) die 'please specify a package, for example "tools/cmake"' ;;
  *) : "do nothing"
esac

nominal_self_dir="$(dirname -- "$0")" || die 'failed to determine nominal self dir'
my_basename="$(basename -- "$0")" || die 'failed to get basename'
self="$( cd -P -- "$nominal_self_dir" && printf '%s/%s' "$(pwd -P)" "$my_basename" )" || die 'failed to find self'
selfdir="$(dirname -- "$self")" || die 'cannot find own directory'

pool_d="$("$selfdir"/temp_3pp.sh "$@")" || die 'failed to make temporary checkout'

cd -P -- "$selfdir" || die 'cannot go to self dir'

cd -P "../go/src/infra/" || die 'cannot go to go root'

# If we make it this far, report the duration unconditionally.
# This thing takes a LONG time to run, even for simple packages.
report_duration() {
  echo "ran in $SECONDS" 1>&2
}
trap report_duration EXIT INT HUP TERM

go run "./tools/pkgbuild/cmd/edge" \
  -cipd-package-prefix=infra/3pp \
  -storage-dir="${package_pool_d}" \
  -spec-pool="$selfdir" \
  -logging-level=debug \
  "$@" || die 'failed to build or whatever'
