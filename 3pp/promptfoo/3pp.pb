# Copyright 2025 The Chromium Authors
# Use of this source code is governed by a BSD-style license that can be
# found in the LICENSE file.

create {
  platform_re: ".*-amd64"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
  }
  build {
    tool: "tools/nodejs-static"
    install: "install.sh"
    no_docker_env: true
  }
}

upload {
  pkg_prefix: "npm"
}
