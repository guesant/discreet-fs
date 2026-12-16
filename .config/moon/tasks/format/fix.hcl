tasks = {
  repository-format-fix = {
    deps = ["~:shell-format-fix"]
    script = "bash .config/quality/check.sh format-fix"
    options = {
      cache = false
    }
  }
  format-fix = {
    deps = ["~:repository-format-fix"]
    script = "bash .config/golangci/tasks.sh format-fix"
    options = {
      cache = false
    }
  }
}
