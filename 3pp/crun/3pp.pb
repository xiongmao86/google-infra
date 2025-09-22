create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/containers/crun"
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
    dep: "static_libs/libyajl"
    dep: "static_libs/libseccomp"
  }
}

upload {
  pkg_prefix: "tools"
}
