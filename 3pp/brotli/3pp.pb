create {
  platform_re: "linux-.*"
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
