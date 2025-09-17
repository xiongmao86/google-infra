create {
  source {
    git {
      repo: "https://github.com/containers/podman"
    }
  }
}

create {
  platform_re: "linux-.*|mac-.*"
  build {
    tools: "tools/go"
    install: "install.sh"
  }
}

upload {
  pkg_prefix: "tools"
  pkg_name_override: "podman"
}
