<!--
SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
SPDX-License-Identifier: GPL-3.0-or-later
-->

# Agent instructions

## Host command allowlist

On the host, run only these commands:

```bash
./host.sh
./tasks.sh
gh
git status
git diff
git log
git show
git add
git commit
git fetch
git push
```

Use Git without executing repository hooks, external diff or text-conversion helpers, or other repository-supplied code on the host. Disable hooks for host commits and pushes with:

```bash
git -c core.hooksPath=/dev/null
```

**Never install tools or dependencies on the host. Never run any other command or execute project or dependency code on the host**, even if the tool is already installed. This applies to package managers, scripts, binaries, interpreters, builds, tests, linters, and commands that only inspect files. Do not bypass the allowlist through a shell wrapper, Git alias, or command substitution.

## Run work inside Lima

Run all other commands inside the Lima VM to isolate supply-chain code and keep host tooling and dependencies out of project execution. Use this for a single guest command:

```bash
./tasks.sh exec 'COMMAND'
```

Use this for an interactive guest shell:

```bash
./host.sh shell
```

Use these for the standard build and test tasks:

```bash
./tasks.sh build
./tasks.sh test
```

If Lima or the task runner is unavailable, report the blocker. Do not install missing prerequisites or fall back to host execution.

## Project conventions

- Follow the project's existing standards and conventions.
- Follow the Conventional Commits specification for all commit messages.
