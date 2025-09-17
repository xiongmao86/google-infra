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
  }
}

upload {
  pkg_prefix: "tools"
  pkg_name_override: "podman"
}
