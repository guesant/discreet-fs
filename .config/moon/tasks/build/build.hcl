tasks = {
  build = {
    script = "mkdir -p .build && go build -o .build/discreetfs ./src/cmd/discreetfs"
    env = {
      GOTOOLCHAIN = "local"
    }
    inputs = [
      "src/**/*.go",
      "go.mod",
      "go.sum",
      ".config/mise/config.toml",
    ]
    outputs = [".build/discreetfs"]
  }
}
