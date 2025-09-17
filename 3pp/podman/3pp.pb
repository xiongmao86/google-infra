create {
  platform_re: "linux-amd64"
  source {
    git {
      repo: "https://github.com/containers/podman"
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
    tool: "tools/go"
    tool: "tools/git"
    dep:  "static_libs/libseccomp"
    dep:  "tools/runc"
    dep:  "static_libs/libassuan"
    dep:  "static_libs/libgpg-error"
    dep:  "static_libs/sqlite"
    dep:  "static_libs/libgpgme"
    install: "install.sh"
  }
}

upload {
  pkg_prefix: "tools"
}
