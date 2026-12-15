tasks = {
  format-fix = {
    deps = ["~:shell-format-fix"]
    script = "bash .config/golangci/tasks.sh format-fix"
    options = {
      cache = false
    }
  }
}
