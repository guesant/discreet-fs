# Quality checks, CI, and dependencies

After [starting the development VM](README.md), run the tasks below from the host by replacing `TASK` with a name from the table. The script prepares the guest
before each task.

```bash
./dev-host.sh cmd:TASK
```

For the check and workflow lint tasks, set `ZIZMOR_GITHUB_TOKEN` or authenticate
on the host.

```bash
gh auth login
```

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

[GolangCI-Lint](https://github.com/guesant/discreet-fs/tree/main/.config/golangci) runs gofumpt, goimports, and golines
in that order. Imports are grouped into standard, external, and project
packages. Golines targets 100 columns with eight-column tabs, and `lll`
reports residual long lines. The repository's [gostyle formatter](https://github.com/guesant/discreet-fs/tree/main/.tools/gostyle)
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

[GitHub Actions](https://github.com/guesant/discreet-fs/blob/main/.github/workflows/ci.yaml) runs five required matrix jobs
inside Lima for build, quality checks, Go tests, verification, and vulnerability
scanning. `ci-gate` reports their aggregate result. The separate
module tidy job is advisory and appears in the gate summary. Run the same
check locally.

```bash
./dev-host.sh cmd:mod-tidy
```

If enforcing required checks in a repository ruleset, use the `ci-gate` name.

GitHub Code Scanning receives the full SARIF reports on pushes to `main`, including
reports with zero findings. Keep the tool names and analysis categories stable
across runs so GitHub can mark findings missing from the latest analysis as
fixed. A missing or invalid report fails the upload job. When changing report
producers, update the expected report list in the workflow and verify that the
new analysis still matches the existing category.

[Renovate](https://github.com/guesant/discreet-fs/blob/main/.github/renovate.json) tracks Go modules and toolchain pins,
Mise tools and lockfile, GitHub Actions and runner labels, and the Lima Ubuntu
release. The configuration allows pull request automerge for patch updates to
Go dependencies, subject to GitHub checks and repository policy. The remaining
updates require review. For Lima, Mise, and Moon bootstrap updates, review the
tag and SHA-256 for the exact archive together. APT packages follow their
Ubuntu channels and hosted runner image revisions follow GitHub's rollout.
When updating the guest release, confirm that the pinned Lima version has the
matching Ubuntu template.

### Run Renovate

The [Renovate workflow](https://github.com/guesant/discreet-fs/blob/main/.github/workflows/renovate.yml) runs daily at
09:23 UTC and can be started manually from GitHub Actions.

1. Under **Settings → Environments**, configure the `renovate` environment.
   Allow only the default branch to deploy and leave required reviewers unset
   so the scheduled run can start automatically.
2. Create a fine-grained PAT with no expiration under the `guesant` account.
   Under **Only select repositories**, select `discreet-fs`. Grant **Read and
   write** for **Commit statuses**, **Contents**, **Issues**, **Pull requests**,
   and **Workflows**, plus **Read-only** for **Dependabot alerts**. GitHub grants
   **Metadata** automatically. See the [Renovate permissions reference](https://docs.renovatebot.com/modules/platform/github/#running-using-a-fine-grained-token).
3. Save the PAT as the `RENOVATE_TOKEN` secret in the `renovate` environment.
   Replace this same secret when rotating the token. Pull requests opened by
   the workflow are attributed to the token owner's GitHub account.
4. Run **Renovate** from the default branch with **dry_run** enabled and
   inspect the log. Then run with **dry_run** disabled and check for the
   **Dependency Dashboard** issue and any eligible update pull requests.
