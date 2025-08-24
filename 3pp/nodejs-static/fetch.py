#!/usr/bin/env python3
# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import ssl
import sys
import urllib.request
import re

import certifi

BASE_URL = 'https://unofficial-builds.nodejs.org/download/release'

# Make sure up-to-date root certificates are used.
urllib.request.install_opener(
    urllib.request.build_opener(
        urllib.request.HTTPSHandler(
            context=ssl.create_default_context(cafile=certifi.where()))))


def do_latest():
  with urllib.request.urlopen(BASE_URL) as resp:
    content = resp.read().decode('utf-8')
  versions = re.findall(r'v(\d+\.\d+\.\d+)/', content)
  versions.sort(key=lambda s: list(map(int, s.split('.'))), reverse=True)
  print(versions[0])


def get_download_url(version, platform):
  targ_os, targ_arch = platform.split('-')
  ext = '.tar.gz'
  fragment = 'node-v%s-%s-%s-static' % (version, targ_os, targ_arch)
  download_url = '%s/v%s/%s%s' % (BASE_URL, version, fragment, ext)
  partial_manifest = {
      'url': [download_url],
      'ext': ext,
  }
  print(json.dumps(partial_manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers(dest='action', required=True)

  latest = sub.add_parser("latest")
  latest.set_defaults(func=lambda _opts: do_latest())

  download = sub.add_parser("get_url")
  download.set_defaults(func=lambda opts: get_download_url(
      os.environ['_3PP_VERSION'], os.environ['_3PP_PLATFORM']))

  opts = ap.parse_args()
  return opts.func(opts)


if __name__ == '__main__':
  sys.exit(main())
