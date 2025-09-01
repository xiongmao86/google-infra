create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/kythe/kythe.git"
      tag_pattern: "v%s"
    }
  }
  build {
    install: "install.sh"
    tool: "tools/flex"
    tool: "tools/bazel_bootstrap@2@7.1.0.1" # Kythe maximum supported version 7.1.0 of bazel
    external_dep: "chromium/third_party/jdk@2@jdk-11.0.17+8.fb2337e598"
  }
}

upload {
  universal: true
  pkg_prefix: "tools"
}
