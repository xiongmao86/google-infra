# TODO(gregorynisbet): Make cross-compilation work here (for arm specifically)
#                      we need to build mkheader and some other
#                      C programs and run them on the host platform.
#                      It should not be that difficult to just invoke
#                      gcc on these targets manually, build them, and then
#                      invoke the main autotest build.
#                      Make is timestamp based, so building the binaries
#                      that expect to run on the host platform manually
#                      should cause the rest of the build to honor them.

create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "https://www.gnupg.org/ftp/gcrypt/libgpg-error/libgpg-error-1.55.tar.bz2"
      version: "1.55"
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
  }
}

upload { pkg_prefix: "static_libs" }
