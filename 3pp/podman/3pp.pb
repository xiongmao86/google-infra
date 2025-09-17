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
    tool: "tools/go"
    install: "install.sh"
  }
}

upload {
  pkg_prefix: "tools"
}
