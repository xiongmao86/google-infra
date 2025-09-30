create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "https://www.gnupg.org/ftp/gcrypt/gnupg/gnupg-2.4.8.tar.bz2"
      version: "2.4.8"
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
    dep:  "static_libs/libgpg-error"
    dep:  "static_libs/libassuan"
    dep:  "static_libs/libgcrypt"
    dep:  "static_libs/npth"
    dep:  "static_libs/libksba"
  }
}

upload { pkg_prefix: "static_libs" }