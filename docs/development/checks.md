# Quality checks, CI, and dependencies

Run checks in the [development environment](README.md). Invoke tasks as
`mise exec -- moon run discreetfs:TASK`.

| Task | Scope |
| --- | --- |
| `check` | Go and shell formatting and linting, workflow linting, and shell tests. |
| `fix` | Apply supported Go and shell fixes and run the configured validation. |
| `format-check`, `format-fix` | Check or apply Go and shell formatting. |
| `lint-check`, `lint-fix` | Report lint findings, or apply supported Go lint fixes and report remaining findings. |
| `shell-format-check`, `shell-format-fix`, `shell-lint`, `shell-test` | Focus on shell formatting, linting, or checks of the shell quality scripts. |
| `workflow-lint` | Run the repository's Actionlint and Zizmor checks. |
| `security-check` | Query the Go vulnerability database via govulncheck. |
| `verify` | Run the license check and verify Go module checksums. |
| `license-apply`, `license-check` | Add missing notices using Addlicense and repository scripts, or check notices and run REUSE lint. |

## Formatting and static analysis

[GolangCI-Lint](../../.config/golangci/) runs gofumpt, goimports, and golines
in that order. Imports are grouped into standard, external, and project
packages. Golines targets 100 columns with eight-column tabs, and `lll`
reports residual long lines. The repository's [gostyle formatter](../../tools/gostyle/)
expands lists of two or more arguments or parameters and separates control
statements from neighboring statements. Use trailing commas for multiline
lists, including multiline generic instantiations. Changes around explicit
line directives may require manual adjustment to preserve source mappings.
The function-length policy allows 160 physical lines and 50 statements.
Check and fix share configurations. Generated Go files, vendor, build, and
cache directories are excluded.

Gosec runs during Go lint. Narrow exceptions in source cover opening
user-selected mount directories for checking and locking, launching the
current executable with the internal worker argument, and passing a verified
target to `fusermount3` after its option terminator. Review those justifications
if the related code changes. Shell checks use shfmt with the repository's
two-space style and ShellCheck's optional checks.

## CI and dependency updates

[GitHub Actions](../../.github/workflows/ci.yaml) runs five required matrix jobs
inside Lima for build, quality checks, Go tests, verification, and vulnerability
scanning. `ci-gate` reports their aggregate result. The separate
`go mod tidy -diff` job is advisory and appears in the gate summary.
If enforcing required checks in a repository ruleset, use the `ci-gate` name.

[Renovate](../../.github/renovate.json) tracks Go modules and toolchain pins,
Mise tools and lockfile, GitHub Actions and runner labels, and the Lima Ubuntu
release. The configuration allows pull request automerge for patch updates to
Go dependencies, subject to GitHub checks and repository policy. The remaining
updates require review. For Lima, Mise, and Moon bootstrap updates, review the
tag and SHA-256 for the exact archive together. APT packages follow their
Ubuntu channels and hosted runner image revisions follow GitHub's rollout.
When updating the guest release, confirm that the pinned Lima version has the
matching Ubuntu template.
