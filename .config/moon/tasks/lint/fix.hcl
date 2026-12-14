tasks = {
  lint-fix = {
    script = "bash .config/golangci/tasks.sh lint-fix"
    options = {
      cache = false
    }
  }
}
