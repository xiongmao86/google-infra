create {
  platform_re: "linux-.*"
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
