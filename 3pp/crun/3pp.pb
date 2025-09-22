create {
  platform_re: "linux-.*"
  source {
    git {
      repo: "https://github.com/containers/crun"
    }
    patch_version: "chromium.1"
    patch_dir: "patches"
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
    tool: "tools/autoconf"
    dep: "static_libs/libyajl"
    dep: "static_libs/libseccomp"
  }
}

upload {
  pkg_prefix: "tools"
}
