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

import certifi
import packaging.version

BASE_URL = 'https://nodejs.org/dist'

# Make sure up-to-date root certificates are used.
urllib.request.install_opener(
    urllib.request.build_opener(
        urllib.request.HTTPSHandler(
            context=ssl.create_default_context(cafile=certifi.where()))))


def do_latest():
  data = json.load(urllib.request.urlopen(BASE_URL + '/index.json'))
  max_version, max_string = packaging.version.parse('0'), '0'
  for release in data:
    s = release['version'].lstrip('v')
    v = packaging.version.parse(s)
    if v > max_version:
      max_version = v
      max_string = s

  print(str(max_string))


def get_download_url(version):
  ext = '.tar.gz'
  download_url = ('%(base)s/v%(version)s/node-v%(version)s%(ext)s' % {
      'base': BASE_URL,
      'version': version,
      'ext': ext
  })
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
  download.set_defaults(
      func=lambda opts: get_download_url(os.environ['_3PP_VERSION']))

  opts = ap.parse_args()
  return opts.func(opts)


if __name__ == '__main__':
  sys.exit(main())
