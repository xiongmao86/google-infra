create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/seccomp/libseccomp"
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
    tool: "tools/gperf"
  }
}

upload {
  pkg_prefix: "static_libs"
}
