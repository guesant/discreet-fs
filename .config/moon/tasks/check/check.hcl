tasks = {
  check = {
    deps = ["~:repository-quality", "~:workflow-lint", "~:shell-format-check", "~:shell-lint", "~:shell-test"]
    script = "bash .config/golangci/tasks.sh check"
    options = {
      cache = false
    }
  }
  repository-quality = {
    script = "bash .config/quality/check.sh quality"
    options = {
      cache = false
    }
  }
  workflow-lint = {
    script = "mise exec -- bash .config/github/workflow-lint.sh"
    options = {
      cache = false
    }
  }
  shell-format-check = {
    script = "mise exec -- bash .config/shell/quality.sh format-check"
    options = {
      cache = false
    }
  }
  shell-format-fix = {
    script = "mise exec -- bash .config/shell/quality.sh format-fix"
    options = {
      cache = false
    }
  }
  shell-lint = {
    script = "mise exec -- bash .config/shell/quality.sh lint-check"
    options = {
      cache = false
    }
  }
  shell-fix = {
    script = "mise exec -- bash .config/shell/quality.sh fix"
    options = {
      cache = false
    }
  }
  shell-test = {
    script = "mise exec -- bash .config/shell/quality-test.sh"
    options = {
      cache = false
    }
  }
}
