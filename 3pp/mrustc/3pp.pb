# Copyright 2024 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/thepowersgang/mrustc"
      tag_pattern: "v%s"
    }
  }
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/sed"
    tool: "tools/cmake"
    dep: "static_libs/zlib"
  }
}

upload { pkg_prefix: "tools" }
