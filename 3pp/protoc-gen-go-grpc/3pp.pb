create {
  source {
    git {
      repo: "https://github.com/grpc/grpc-go"
      tag_pattern: "v%s"
      tag_filter_re: "v([0-9]+\\.?)+$"
    }
    patch_version: "chromium.2"
    cpe_base_address: "cpe:/a:grpc:grpc"
  }

  build { tool: "tools/go124" }
}

upload { pkg_prefix: "go/github.com/grpc" }
