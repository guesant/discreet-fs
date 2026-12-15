tasks = {
  lint-fix = {
    deps = ["~:shell-lint"]
    script = "bash .config/golangci/tasks.sh lint-fix"
    options = {
      cache = false
    }
  }
}
