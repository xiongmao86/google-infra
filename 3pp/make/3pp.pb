create {
  platform_re: "linux-amd64"
  source {
    url {
      download_url: "http://ftp.gnu.org/gnu/make/make-4.4.tar.gz"
      version: "4.4"
    }
    cpe_base_address: "cpe:/a:gnu:make"
    unpack_archive: true
  }
}

upload { pkg_prefix: "tools" }
