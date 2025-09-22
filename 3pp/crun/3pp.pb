create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/containers/crun"
    }
  }
}

create {
  platform_re: "linux-.*"
  build {
    tool: "tools/automake"
    tool: "tools/libtool"
    tool: "tools/texinfo"
    tool: "tools/sed"
    tool: "tools/gperf"
    # So, making autoconf a dep rather than a tool
    # is a little bit weird, BUT it's platform independent
    # and I have been struggling mightily with AC_MSG_ERROR
    # not being defined. So I am going to place it in the bin
    # directory.
    dep: "tools/autoconf"
    dep: "static_libs/libyajl"
    dep: "static_libs/libseccomp"
  }
}

upload {
  pkg_prefix: "tools"
}
