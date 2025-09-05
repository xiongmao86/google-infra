# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "mac-.*|linux-amd64"
  source {
    git {
      repo: "https://github.com/google/brotli.git"
      tag_pattern: "v%s"
      tag_filter_re: "v[0-9.]*$"  # Ignore rc releases
    }
    cpe_base_address: "cpe:/a:google:brotli"
  }

  build {
    tool: "tools/cmake3"
  }
}

upload {
  pkg_prefix: "tools"
}
