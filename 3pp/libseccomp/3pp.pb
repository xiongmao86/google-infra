create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/seccomp/libseccomp"
      tag_pattern: "v%s"
    }
  }
}

create {
  platform_re: "linux-.*"
  build {
    tool: "tools/autoconf"
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/texinfo"
    tool: "tools/sed"
    tool: "tools/gperf"
  }
}

upload {
  pkg_prefix: "static_libs"
}
