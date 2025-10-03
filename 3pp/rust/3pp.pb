create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/rust-lang/rust.git"
      tag_pattern: "v%s"
    }
  }
}

create {
  platform_re: "linux-amd64"
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/texinfo"
    tool: "tools/sed"
    tool: "tools/python"
  }
}

upload { pkg_prefix: "tools" }
