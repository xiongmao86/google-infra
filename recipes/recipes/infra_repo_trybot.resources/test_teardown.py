#!/usr/bin/env python3

# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.
"""Clean up after the tests have run.

This script runs on Windows after go tests run to remove files with long paths
from the cache.

The presence of long paths >260 chars causes future runs of the swarming bot to
fail to validate named caches from previous runs, which means that
`go test ./...` in future runs ultimate has to do more work to set up the
environment correctly.

NOTE THAT IF YOU ARE GOING TO MODIFY THIS FILE, YOU MUST CHECK IT WITH A LINTING
TOOL. SEE THE FOLLOWING CLs FOR AN EXAMPLE OF WHAT CAN HAPPEN IF YOU DON'T:

https://chromium-review.googlesource.com/c/infra/infra/+/6869170
https://chromium-review.googlesource.com/c/infra/infra/+/6876461
"""

import os
import pathlib
import shutil
import subprocess
import sys

# The real limit is 260 on Windows, shave some bytes off out of an abundance of
# caution.
MAXIMUM_GO_MOD_PATH_LENGTH = 255

PACKAGE_REMOVAL_PATTERNS = [
    "*",
    # If we need to constrain the behavior of this thing in order to make it
    # more predictable, uncomment these lines.
    # "*/testcontainers/*",
]


def _remove_windows_long_path(the_path):
  assert isinstance(the_path,
                    str), "the_path must be str not %s" % type(the_path)
  # Python's bad raw strings strike again!
  assert the_path.startswith(r"\\?" + "\\")
  shutil.rmtree(the_path)


def _clean_long_go_mod_paths():
  """Remove long paths in the go mod cache directory, on Windows only."""
  # assert sys.platform == "win32", ("non-windows platform %s" % sys.platform)

  # Note: you need the rstrip here! go always
  # prints a trailing newline regardless of whether the output is a TTY or not.
  modcache = subprocess.check_output(["go", "env", "GOMODCACHE"],
                                     encoding="utf-8")
  modcache = modcache.rstrip()
  modcache = os.path.abspath(modcache)
  if "infra" not in modcache:
    print(("modcache directory does not contain magic string \"infra\". " +
           "Cowardly refusing to do anything."),
          file=sys.stderr)
    return
  base_path = pathlib.Path(modcache)
  for pattern in PACKAGE_REMOVAL_PATTERNS:
    for the_file in base_path.rglob(pattern):
      the_path = str(the_file)
      if len(the_path) > MAXIMUM_GO_MOD_PATH_LENGTH:
        print(
            "DEFENSIVELY CLEANING LONG WINDOWS PATH %s" % the_path,
            file=sys.stderr)
        _remove_windows_long_path(r"\\?" + "\\" + the_path)


def main(_):
  _clean_long_go_mod_paths()


if __name__ == "__main__":
  sys.exit(main(sys.argv[1:]))
