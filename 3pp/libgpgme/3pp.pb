create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "https://www.gnupg.org/ftp/gcrypt/gpgme/gpgme-2.0.1.tar.bz2"
      version: "2.0.1"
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
  }
}

upload { pkg_prefix: "static_libs" }
