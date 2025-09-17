create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://gnupg.org/ftp/gcrypt/gpgme/gpgme-2.0.0.tar.bz2"
      version: "2.0.0"
    }
    unpack_archive: true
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
    dep: "static_libs/libassuan"
    dep: "static_libs/libgpgerror"
  }
}

upload { pkg_prefix: "static_libs" }
