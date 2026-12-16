tasks = {
  lint-check = {
    deps = ["~:shell-lint", "~:shell-style"]
    script = "bash .config/golangci/tasks.sh lint-check"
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
