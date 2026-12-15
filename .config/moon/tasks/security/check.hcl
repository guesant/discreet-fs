tasks = {
  security-check = {
    script = "bash .config/quality/check.sh security"
    options = {
      cache = false
    }
  }
}
