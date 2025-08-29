create {
  platform_re: "linux-armv6l|linux-mips.*|linux-riscv.*|mac-.*|windows-.*"
  unsupported: true
}

create {
  platform_re: "linux-amd64"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
    cpe_base_address: "cpe:/a:nodejs:nodejs"
  }
  build {
    install: "install.sh"
  }
}

upload {
  pkg_prefix: "tools"
}
