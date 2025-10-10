create {
  platform_re: "linux-.*"
  source {
    url {
      download_url: "https://ftpmirror.gnu.org/make/make-4.4.tar.gz"
      version: "4.4"
    }
    cpe_base_address: "cpe:/a:gnu:make"
    unpack_archive: true
  }
}

upload { pkg_prefix: "tools" }
