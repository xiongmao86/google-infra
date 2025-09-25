create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "https://www.gnupg.org/ftp/gcrypt/libksba/libksba-1.6.7.tar.bz2"
      version: "1.6.7"
    }
    unpack_archive: true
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
    dep: "static_libs/libgpg-error"
  }
}

upload { pkg_prefix: "static_libs" }
