tasks = {
  fix = {
    deps = ["~:shell-fix"]
    script = "bash .config/golangci/tasks.sh fix"
    options = {
      cache = false
    }
  }
}
