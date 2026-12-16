tasks = {
  fix = {
    deps = ["~:repository-format-fix"]
    script = "bash .config/shell/quality.sh lint-check && bash .config/golangci/tasks.sh fix"
    options = {
      cache = false
    }
  }
}
