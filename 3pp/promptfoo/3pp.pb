create {
  platform_re: ".*-amd64"
  source {
    script { name: "fetch.py" }
    unpack_archive: true
  }
  build {
    tool: "tools/nodejs"
    install: "install.sh"
    no_docker_env: true
  }
}

upload {
  pkg_prefix: "npm"
}
