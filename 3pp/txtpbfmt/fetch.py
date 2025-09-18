#!/usr/bin/env python3
# Copyright 2023 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

import argparse
import json
import os
import urllib.request

_PROJECT_NAME = 'protocolbuffers/txtpbfmt'
_ARCHIVE_URL = 'https://github.com/{}/archive/{}.tar.gz'


def do_latest():
  data = urllib.request.urlopen(
      'https://chromium.googlesource.com/external/github.com/protocolbuffers/txtpbfmt.git/+log?format=JSON'
  ).read()[len(')]}\''):]
  print(json.loads(data)['log'][0]['commit'])


def get_download_url(sha):
  partial_manifest = {
      'url': [_ARCHIVE_URL.format(_PROJECT_NAME, sha)],
      'ext': '.tar.gz',
  }
  print(json.dumps(partial_manifest))


def main():
  ap = argparse.ArgumentParser()
  sub = ap.add_subparsers(dest='action', required=True)

  latest = sub.add_parser("latest")
  latest.set_defaults(func=do_latest)

  download = sub.add_parser("get_url")
  download.set_defaults(
      func=lambda: get_download_url(os.environ['_3PP_VERSION']))

  opts = ap.parse_args()
  opts.func()


if __name__ == '__main__':
  main()
