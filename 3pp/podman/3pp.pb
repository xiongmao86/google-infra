create {
  source {
    git {
      repo: "https://github.com/containers/podman"
    }
  }
}

# No Mac, because of `dyld: Symbol not found: _SecTrustCopyCertificateChain`.
# Note sure what that means or how to fix it.
create {
  platform_re: "linux-.*"
  build {
    tool: "tools/go"
    install: "install.sh"
  }
}

upload {
  pkg_prefix: "tools"
  pkg_name_override: "podman"
}
