#!/bin/bash

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

set -e
set -x
set -o pipefail

PREFIX="$1"
DEPS_PREFIX="$2"

cat <<'EOFEOF' > "$PREFIX"/bin/config-mimic
#!/usr/bin/env python3

import argparse

def main():
    parser = argparse.ArgumentParser(description='A script for replacing broken [[library-name]]-config scripts')

    parser.add_argument('--set-prefix', type=str, help='Print the prefix')
    parser.add_argument('--set-exec-prefix', type=str, help='Print the exec-prefix')
    parser.add_argument('--set-version', type=str, help='Print the version')
    parser.add_argument('--set-api-version', type=str, help='Print the api-version')
    parser.add_argument('--set-libs', type=str, help='Print the libs')
    parser.add_argument('--set-cflags', type=str, help='Print the cflags')
    parser.add_argument('--set-host', type=str, help='Print the host')

    parser.add_argument('--prefix', action='store_true', help='Print the prefix')
    parser.add_argument('--exec-prefix', action='store_true', help='Print the exec-prefix')
    parser.add_argument('--version', action='store_true', help='Print the version')
    parser.add_argument('--api-version', action='store_true', help='Print the api-version')
    parser.add_argument('--libs', action='store_true', help='Print the libs')
    parser.add_argument('--cflags', action='store_true', help='Print the cflags')
    parser.add_argument('--host', action='store_true', help='Print the host')

    args = parser.parse_args()

    if args.prefix:
       print(args.set_prefix)
    elif args.exec_prefix:
       print(args.set_exec_prefix)
    elif args.version:
       print(args.set_version)
    elif args.api_version:
       print(args.set_api_version)
    elif args.libs:
       print(args.set_libs)
    elif args.cflags:
       print(args.set_cflags)
    elif args.host:
       print(args.set_host)


if __name__ == '__main__':
    main()
EOFEOF

chmod +x "$PREFIX"/bin/config-mimic

test "$("$PREFIX"/bin/config-mimic --set-version=4 --version)" = 4
