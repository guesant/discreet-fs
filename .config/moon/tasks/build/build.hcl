tasks = {
  build = {
    script = "mkdir -p .build/bin && go build -o .build/bin/discreetfs ./src/cmd/discreetfs"
    env = {
      GOTOOLCHAIN = "local"
    }
    inputs = [
      "src/**/*.go",
      "src/**/*.1",
      "go.mod",
      "go.sum",
      ".config/mise/config.toml",
    ]
    outputs = [".build/bin/discreetfs"]
  }
}
