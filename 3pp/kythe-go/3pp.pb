# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "mac-.*|linux-amd64"
  source {
    git {
      repo: "https://github.com/kythe/kythe.git"
      tag_pattern: "v%s"
    }
  }
  build {
    dep: "static_libs/libleveldb"
    dep: "tools/brotli"
    tool: "tools/flex"
    tool: "tools/go124"
  }
}

upload { pkg_prefix: "tools" }
