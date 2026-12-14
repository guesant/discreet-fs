tasks = {
  verify = {
    deps = ["~:license-check"]
    script = "go mod verify"
    env = {
      GOTOOLCHAIN = "local"
    }
    options = {
      cache = false
    }
  }
}
