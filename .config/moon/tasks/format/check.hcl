tasks = {
  repository-format-check = {
    script = "bash .config/quality/check.sh format-check"
    options = {
      cache = false
    }
  }
  format-check = {
    deps = ["~:shell-format-check", "~:repository-format-check"]
    script = "bash .config/golangci/tasks.sh format-check"
    inputs = [
      "**/*.go",
      "go.mod",
      "go.sum",
      ".config/golangci/**",
      ".config/mise/config.toml",
      ".config/lima/provision/toolchain.sh",
      ".config/moon/tasks/**/*.hcl",
    ]
  }
}
