tasks = {
  clean = {
    script = "bash .config/lima/guest-clean.sh && mkdir -p .cache/moon"
    options = {
      cache = false
      runInCI = false
    }
  }
}
