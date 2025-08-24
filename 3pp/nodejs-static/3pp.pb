# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: "linux-amd64"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
    cpe_base_address: "cpe:/a:nodejs:nodejs"
  }
}

upload {
  pkg_prefix: "tools"
  pkg_name_override: "nodejs-static"
}
