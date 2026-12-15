<!--
SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
SPDX-License-Identifier: GPL-3.0-or-later
-->

# Agent instructions

## Host command allowlist

On the host, run only `./dev-host.sh`, `gh`, and the following Git commands for repository bookkeeping and synchronization: `git status`, `git diff`, `git log`, `git show`, `git add`, `git commit`, `git fetch`, and `git push`. Use Git without executing repository hooks, external diff or text-conversion helpers, or other repository-supplied code on the host. Disable hooks for host commits and pushes with `git -c core.hooksPath=/dev/null`.

**Never install tools or dependencies on the host. Never run any other command or execute project or dependency code on the host**, even if the tool is already installed. This applies to package managers, scripts, binaries, interpreters, builds, tests, linters, and commands that only inspect files. Do not bypass the allowlist through a shell wrapper, Git alias, or command substitution.

## Run work inside Lima

Run all other commands inside the Lima VM to isolate supply-chain code and keep host tooling and dependencies out of project execution. Use `./dev-host.sh exec 'COMMAND'` for a single guest command or `./dev-host.sh shell` for an interactive guest shell. Use `./dev-host.sh build` and `./dev-host.sh test` for the standard build and test tasks.

If Lima or `./dev-host.sh` is unavailable, report the blocker. Do not install missing prerequisites or fall back to host execution.

## Project conventions

- Follow the project's existing standards and conventions.
- Follow the Conventional Commits specification for all commit messages.
