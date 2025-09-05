# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "mac-.*|linux-amd64"
  source {
    git {
      repo: "https://github.com/google/leveldb.git"
      fixed_commit: "578eeb702ec0fbb6b9780f3d4147b1076630d633"
    }
  }

  build {
    tool: "tools/cmake3"
  }
}

upload {
  pkg_prefix: "static_libs"
}
