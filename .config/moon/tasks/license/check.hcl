tasks = {
  license-check = {
    script = "bash .config/license/headers.sh check && reuse lint"
    options = {
      cache = false
    }
  }
}
