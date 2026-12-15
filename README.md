# DiscreetFS

[![License](https://img.shields.io/badge/License-GPL--3.0--or--later-2563eb?style=for-the-badge&labelColor=0b1120&logo=gnu&logoColor=white)](LICENSE)
[![Sponsor](https://img.shields.io/badge/Sponsor_This_Project-GitHub_Sponsors-ea4aaa?style=for-the-badge&labelColor=0b1120&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/guesant)

![Language](https://img.shields.io/badge/Language-Go-00ADD8?style=flat-square&labelColor=0b1120&logo=go&logoColor=white)
![Platform](https://img.shields.io/badge/Platform-Linux-475569?style=flat-square&labelColor=0b1120&logo=linux&logoColor=white)
![Filesystem](https://img.shields.io/badge/Filesystem-FUSE-475569?style=flat-square&labelColor=0b1120)
![Architecture](https://img.shields.io/badge/Architecture-Hexagonal-475569?style=flat-square&labelColor=0b1120)
![CQRS](https://img.shields.io/badge/Pattern-CQRS-475569?style=flat-square&labelColor=0b1120)
![Execution](https://img.shields.io/badge/Execution-Daemonless-475569?style=flat-square&labelColor=0b1120)
![Status](https://img.shields.io/badge/Status-CLI%20%2F%20TUI-2563eb?style=flat-square&labelColor=0b1120)
[![Made in Brazil](https://img.shields.io/badge/Made_in-%F0%9F%87%A7%F0%9F%87%B7%20Brazil-009440?style=flat-square&labelColor=0b1120)](https://en.wikipedia.org/wiki/Brazil)

**Browse your projects without exposing all of them.**

DiscreetFS is a FUSE-based virtual filesystem written in Go that organizes existing directories into prefix trees to reduce accidental disclosure of project, client and organization names.

It provides alternative filesystem views without moving, renaming or duplicating source files. Optional desktop privacy integrations aim to reduce the exposure of original paths through search indexes, recent file lists and directory histories.

**Status:** CLI and TUI filesystem workflows are available on Linux. The graphical interface and desktop privacy integrations are planned.

## TL;DR

- Navigate through directory prefixes instead of exposing every workspace name at once.
- Choose between compact and fully expanded prefix trees.
- Preserve original directory names at the end of each virtual path.
- Access the same files through multiple projections without duplication.
- Continue using conventional file managers, terminals, editors and IDEs.
- Exclude directories from supported search indexes and clean related history entries.
- Manage mounts through a CLI, interactive TUI and future graphical interface.
- Run independent FUSE mounts without a centralized daemon.
- Free software under GPL-3.0-or-later.

### Before and after

Without DiscreetFS:

```text
Projects/
├── Amber/
├── Amble/
├── Cedar/
├── Cinder/
└── Quartz/
```

With DiscreetFS:

```text
Workspace/
├── A/
├── C/
└── Q/
```

Opening the A directory progressively reveals the shared prefixes.

```text
Workspace/
└── A/
    └── M/
        └── B/
            ├── E/
            │   └── Amber/
            └── L/
                └── Amble/
```

The original directory structure remains unchanged. Operations within projected directories access the original files.

**If this project addresses a problem you experience, please consider [sponsoring its development](https://github.com/sponsors/guesant). Financial support helps sustain independent free software development, testing and long-term maintenance.**

## Quick navigation

| Looking for | Go to |
|---|---|
| How do I use it? | [Quick start](#quick-start) |
| What problem does this solve? | [Motivation](#motivation) |
| Is this useful for me? | [Use cases](#use-cases) |
| How are directories organized? | [Projection strategies](#projection-strategies) |
| How do mounts work? | [Mount lifecycle](#mount-lifecycle) |
| Is there an interactive interface? | [User interfaces](#user-interfaces) |
| What commands are available? | [Command reference](#command-reference) |
| Can I exclude folders from recent files and search? | [Privacy Integration](#privacy-integration) |
| How is the software designed? | [Architecture](#architecture) |
| Which technologies are used? | [Technology stack](#technology-stack) |
| What are the limitations? | [Privacy and limitations](#privacy-and-limitations) |
| What is planned? | [Roadmap](#roadmap) |
| How can I contribute? | [Support the project](#support-the-project) |
| How is the software licensed? | [License](#license) |

## Quick start

### Development environment

The executable provides the mount, preview, profile and management commands
described below. Start it without arguments from a terminal to open the TUI.

From the checkout root on a Linux x86-64 host with Lima 2.3 and QEMU installed:

```bash
limactl start --name=discreetfs-dev-mise --mount-only="$PWD:w" ./.config/lima/ubuntu.yaml
limactl shell discreetfs-dev-mise
```

On NixOS, use `nix shell nixpkgs#qemu` first if QEMU is outside your PATH.
Run all dependency, build, test and application commands inside the Lima guest.
The host only needs Lima and QEMU. From the shared checkout in the guest:

```bash
mise install
moon run discreetfs:check
moon run discreetfs:verify
moon run discreetfs:build
.build/discreetfs --help
.build/discreetfs
```

Lima provisions Mise and Moon. Mise installs Go, GolangCI-Lint, govulncheck,
addlicense and REUSE using the versions pinned in `.config/mise/config.toml`.
Tool configuration lives under `.config/`. Lima's Ubuntu template references
separate provisioning and readiness scripts, and Moon reads its workspace and
tasks from `.config/moon/`.
Moon's cache is stored in `.cache/moon/` through a relative symlink.
The TUI uses a workspace sidebar and shows the current shortcuts in the footer.
Wide terminals show active mounts alongside details for the current selection.
On narrow terminals, the current section appears in the header.
Use the up and down arrows in the sidebar to switch pages. Right moves into
the active page, and Left returns to the sidebar. In a form, Tab and Shift+Tab
move between controls. Enter starts and finishes editing a text field. While
editing, Left and Right move the text cursor. Space cycles through options.
Enter opens a focused Browse button or submits a focused Confirm button.
Ctrl+D also opens the picker from a path field. In the picker, Enter opens a
directory and Space selects the current directory. Esc goes back, and `q`
quits from the sidebar.

To add missing GPL notices to Go files and shell scripts, run
`moon run discreetfs:license-apply` inside Lima. Run
`moon run discreetfs:license-check` to check the complete notices
and the repository's REUSE metadata without editing files. The
`discreetfs:verify` task also verifies Go module checksums.

| Run inside Lima | Scope |
| --- | --- |
| `moon run discreetfs:format-check` | Report formatting changes as a diff. |
| `moon run discreetfs:format-fix` | Apply and verify Go formatting. |
| `moon run discreetfs:lint-check` | Report Go lint and static analysis findings. |
| `moon run discreetfs:lint-fix` | Apply supported lint fixes and report remaining findings. |
| `moon run discreetfs:check` | Run both checks. Use this command in CI. |
| `moon run discreetfs:fix` | Format, apply lint fixes, format again and validate. |
| `moon run discreetfs:security-check` | Scan the module for known vulnerabilities using the Go vulnerability database. |

The format and lint tasks also cover repository Shell scripts. The format
tasks use the Mise-pinned `shfmt` and the two-space style in `.editorconfig`.
The lint tasks run ShellCheck with all optional checks enabled. Use
`moon run discreetfs:shell-format-check`, `discreetfs:shell-format-fix` or
`discreetfs:shell-lint` to work on Shell scripts alone.

Renovate tracks Go modules and the Go toolchain, Mise tools and their lockfile,
GitHub Actions commit SHAs, runner versions, and the Ubuntu release used by
Lima. The bootstrap scripts keep the Lima, Mise, and Moon release tags next
to their artifact SHA-256 values. Their download URLs are derived from the
tags. Renovate offers a release only when GitHub provides a SHA-256 for the
exact archive used by the bootstrap. Review the tag and checksum together in
each update.

APT packages follow their Ubuntu release channels. The actual image revision
behind a hosted GitHub runner label is managed by GitHub. For an Ubuntu guest
update, verify that the pinned Lima release provides the proposed template.

GolangCI-Lint runs gofumpt, goimports and golines in that order. Imports are
grouped into standard, external and project packages. Golines targets 100 columns and preserves comments and struct tags. Both Golines
and `lll` count a tab as eight columns. `lll` reports residual long lines for
manual correction, including comments, directives, imports and indivisible
literals.

The repository formatter places each argument or value parameter on its own
line in lists of two or more. Multiline comma-separated lists end with a
trailing comma and their own closing-delimiter line. Grouped declarations
follow Go grammar. A single bracketed operand without a comma can be indexing
or generic instantiation. For a multiline generic instantiation, include a
trailing comma to make its intent explicit.

Control statements are separated from adjacent statements, including
assignments followed by error checks. The formatter restores this separation
after the native tools normalize whitespace. Formatting around explicit
line directives can require manual changes to preserve source mappings.
The function-length linter allows 160 physical lines for the expanded layout
and retains its 50-statement limit. Format and lint each use one
configuration under `.config/golangci/` for both checking and fixing.
The lint policy is adapted from maratori's Golden Config. Both scopes exclude
vendored files, build and cache directories, and Go files with the standard
generated-code marker. Gosec checks source code for insecure patterns during lint.
Govulncheck queries current vulnerability data and reports findings for manual
review.

The source documents four narrow gosec exceptions. The FUSE adapters open
the user-selected mount directory for validation and locking. The process
adapter launches the current executable with a fixed worker argument, and the
unmount adapter passes the verified mount point after `fusermount3`'s option
terminator.

Mount points must already exist, be empty and be outside the source directory.
The source directory must also be outside the mount point. Privacy examples
illustrate planned integrations.

### Open the interactive interface

```bash
discreetfs
```

Running DiscreetFS without arguments opens the TUI.

### Mount a compact projection

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy compact \
    --background
```

### Mount an expanded projection

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy expanded \
    --background
```

### Mount both projections

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy both \
    --background
```

### Preview without mounting

```bash
discreetfs tree ~/Projects --strategy both
```

### Audit source directory privacy

```bash
discreetfs privacy audit ~/Projects
```

### Preview privacy exclusions

```bash
discreetfs privacy exclude ~/Projects --dry-run
```

### Apply supported privacy exclusions

```bash
discreetfs privacy exclude ~/Projects
```

### List active mounts

```bash
discreetfs list
```

### Unmount

```bash
discreetfs unmount ~/Workspace
```

Every mount requires an explicit foreground or background execution mode.

### Continuous integration

GitHub Actions runs build, lint, formatting, Go tests, license and module
verification, and the vulnerability scan in Lima. The final `ci-gate` job
requires all six checks to succeed. The `go mod tidy -diff` advisory reports
dependency manifest drift in its job log and the gate summary.

After the workflow first runs on GitHub, configure `ci-gate` as the required
status check for `main` in the repository ruleset or branch protection.
Install the Renovate GitHub App for this repository to activate
`.github/renovate.json`. Renovate can merge patch updates to Go module
dependencies after the required gate passes. Other dependency and tool
updates require manual review. Update the pinned Mise and Moon release URLs
and SHA-256 checksums together in the Lima provisioning script.

## Motivation

Developers, consultants and other professionals often maintain multiple projects, clients, organizations and personal workspaces on the same computer.

Opening a file manager or file selection dialog during a meeting, presentation or screen recording can inadvertently expose unrelated directory names.

Recent file lists, search indexes, application histories and directory navigation tools may expose additional information about personal and professional activities.

DiscreetFS applies progressive disclosure to filesystem navigation. Directory names become visible gradually rather than being presented together in a single directory listing.

The objective is to reduce unnecessary visual exposure without requiring users to reorganize their files or abandon their existing tools.

## Use cases

### Screen sharing

As a developer sharing my screen during a meeting, I want to access a specific project without exposing unrelated projects, employers or organizations.

### Working with multiple clients

As an independent consultant, I want to access a client workspace without inadvertently revealing the identities of other clients or business partners.

### Recording and livestreaming

As a content creator or educator, I want to navigate my filesystem during recordings, tutorials and livestreams without exposing unrelated personal or professional activities.

### Confidential projects

As a contributor to unpublished or confidential projects, I want to reduce the accidental disclosure of project and organization names.

### Personal and professional separation

As someone who maintains personal projects, professional work and independent collaborations on the same computer, I want to navigate between these contexts without displaying all of them simultaneously.

### Preserving existing files

As a user with an established directory structure, I want alternative filesystem views without moving, renaming, duplicating or reorganizing my original files.

### Using existing tools

As a developer, I want to continue using my preferred file manager, terminal, editor, IDE and development tools without requiring application-specific filesystem integrations.

### Controlling information exposure

As a privacy-conscious user, I want to determine how much information becomes visible at each level of filesystem navigation.

### Recent files and search results

As a user concerned about accidental disclosure, I want to reduce the appearance of original workspace paths in recent file lists, desktop search results and directory navigation histories.

### Selective privacy configuration

As a user, I want to exclude specific directories from supported tracking mechanisms without disabling useful desktop features or deleting unrelated history.

### Automated environments

As a developer or system administrator, I want to manage mounts and privacy integrations through predictable commands that can be used in scripts and declarative system configurations.

## Projection strategies

DiscreetFS projects existing directories into virtual hierarchies using a prefix tree, also known as a trie.

```mermaid
flowchart TD
    Source["Source directories"] --> Discovery["Directory discovery"]
    Discovery --> Trie["Prefix tree"]
    Trie --> SUP["Shortest Unique Prefix"]
    Trie --> Full["Full name decomposition"]
    SUP --> Compact["Compact projection"]
    Full --> Expanded["Expanded projection"]
    Compact --> Mount["FUSE mount"]
    Expanded --> Mount
```

| Strategy | Description |
|---|---|
| Compact | Decompose names up to the shortest distinguishing prefix. |
| Expanded | Decompose every character of each directory name. |
| Both | Expose both projections within the same mount. |

Both strategies preserve the original directory name as the terminal entry.

Consider the following source directory:

```text
Projects/
├── Amber/
├── Amble/
├── Cedar/
├── Cinder/
└── Quartz/
```

### Compact

The Compact strategy uses the Shortest Unique Prefix (SUP) algorithm to determine the minimum prefix required to distinguish each directory from the other source directories.

Each character of the resulting prefix is represented as a separate virtual directory.

The original directory name is preserved as the terminal entry.

```text
Workspace/
├── A/
│   └── M/
│       └── B/
│           ├── E/
│           │   └── Amber/
│           └── L/
│               └── Amble/
├── C/
│   ├── E/
│   │   └── Cedar/
│   └── I/
│       └── Cinder/
└── Q/
    └── Quartz/
```

This strategy reduces navigation depth while limiting accidental disclosure of unrelated directory names.

Virtual paths may change when source directories are added, removed or renamed.

#### Shortest Unique Prefix algorithm

```mermaid
flowchart TD
    Start["Source directory name"] --> Normalize["Normalize prefix characters"]
    Normalize --> First["Start with the first character"]
    First --> Check{"Is the prefix unique?"}
    Check -->|Yes| Build["Build virtual prefix directories"]
    Check -->|No| Remaining{"More characters available?"}
    Remaining -->|Yes| Extend["Append the next character"]
    Extend --> Check
    Remaining -->|No| Fallback["Use the complete name as prefix"]
    Fallback --> Build
    Build --> Terminal["Append the original directory name"]
    Terminal --> Validate["Validate the resulting virtual path"]
```

#### Shortest Unique Prefix fallback

Some directory names may be complete prefixes of other directory names.

```text
Projects/
├── Amber/
├── AmberLabs/
└── AmberWorks/
```

Amber does not have a strictly unique prefix.

In this case, the Compact strategy uses the complete directory name as the prefix.

```text
Workspace/
└── A/
    └── M/
        └── B/
            └── E/
                └── R/
                    ├── Amber/
                    ├── L/
                    │   └── AmberLabs/
                    └── W/
                        └── AmberWorks/
```

Other naming conflicts must be detected and handled explicitly.

### Expanded

The Expanded strategy decomposes every character of a directory name into a separate virtual directory.

The original directory name is preserved as the terminal entry, providing access to the underlying source directory.

```text
Workspace/
├── A/
│   └── M/
│       └── B/
│           ├── E/
│           │   └── R/
│           │       └── Amber/
│           └── L/
│               └── E/
│                   └── Amble/
├── C/
│   ├── E/
│   │   └── D/
│   │       └── A/
│   │           └── R/
│   │               └── Cedar/
│   └── I/
│       └── N/
│           └── D/
│               └── E/
│                   └── R/
│                       └── Cinder/
└── Q/
    └── U/
        └── A/
            └── R/
                └── T/
                    └── Z/
                        └── Quartz/
```

This strategy provides deeper progressive disclosure and more predictable virtual paths.

Unlike Compact, the decomposition of a directory name does not depend on the names of neighboring directories.

### Combined projection

Both strategies can be exposed simultaneously within the same mount.

```text
Workspace/
├── Compact/
│   ├── A/M/B/E/Amber/
│   ├── A/M/B/L/Amble/
│   ├── C/E/Cedar/
│   ├── C/I/Cinder/
│   └── Q/Quartz/
└── Expanded/
    ├── A/M/B/E/R/Amber/
    ├── A/M/B/L/E/Amble/
    ├── C/E/D/A/R/Cedar/
    ├── C/I/N/D/E/R/Cinder/
    └── Q/U/A/R/T/Z/Quartz/
```

Both projections reference the same underlying files and directories.

```mermaid
flowchart TD
    Mount["Workspace mount"]
    Mount --> Compact["Compact"]
    Mount --> Expanded["Expanded"]
    Compact --> CP["A/M/B/E/Amber"]
    Expanded --> EP["A/M/B/E/R/Amber"]
    CP <-->|"Filesystem operations"| Source["Projects/Amber"]
    EP <-->|"Filesystem operations"| Source
    Source --> Files["Original files"]
```

Changes performed through either projection affect the original files. No additional copies are created.

### Custom projection names

When both strategies are enabled, users can customize the names of their respective root directories.

| Strategy | Default name | Customization option |
|---|---|---|
| Compact | Compact | --compact-name |
| Expanded | Expanded | --expanded-name |

For example:

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy both \
    --compact-name Short \
    --expanded-name Full \
    --background
```

Result:

```text
Workspace/
├── Short/
│   ├── A/
│   ├── C/
│   └── Q/
└── Full/
    ├── A/
    ├── C/
    └── Q/
```

Each name can be configured independently.

Unspecified names retain their default values. Invalid or conflicting names must result in an error.

Custom projection names affect only the virtual filesystem. The default strategy
is Compact when a command omits `--strategy`.

### Strategy comparison

| Characteristic | Compact | Expanded |
|---|---|---|
| Technical approach | Shortest Unique Prefix | Full name decomposition |
| Navigation depth | Minimum distinguishing prefix | Complete directory name |
| Original terminal name | Preserved | Preserved |
| Progressive disclosure | Yes | Yes |
| Depends on neighboring names | Yes | No |
| Stable paths when adding directories | Not guaranteed | Subject to collision handling |
| File duplication | No | No |
| Access to original files | Yes | Yes |
| Combined mounting | Supported | Supported |

### Path examples

| Source | Compact | Expanded |
|---|---|---|
| Amber | A/M/B/E/Amber | A/M/B/E/R/Amber |
| Amble | A/M/B/L/Amble | A/M/B/L/E/Amble |
| Cedar | C/E/Cedar | C/E/D/A/R/Cedar |
| Cinder | C/I/Cinder | C/I/N/D/E/R/Cinder |
| Quartz | Q/Quartz | Q/U/A/R/T/Z/Quartz |

### Directory scope

Projection strategies apply to the immediate subdirectories of the selected source directory.

Once a projected source directory is reached, its internal filesystem structure remains unchanged.

Original directory:

```text
Projects/
└── Amber/
    ├── backend/
    ├── frontend/
    └── README.md
```

Expanded projection:

```text
Workspace/
└── A/
    └── M/
        └── B/
            └── E/
                └── R/
                    └── Amber/
                        ├── backend/
                        ├── frontend/
                        └── README.md
```

The terminal directory provides access to the original files.

### Naming and collision handling

The projection system must account for:

- Case-sensitive source directory names.
- Unicode characters and normalization.
- Spaces, numbers and special characters.
- Names that are complete prefixes of other names.
- Conflicts between synthetic and terminal directory entries.
- Conflicts between custom projection names.
- Directory and path length limitations.

Naming conflicts must not silently hide source directories or overwrite existing files.

Prefix segments use uppercase NFC-normalized Unicode characters. A dot prefix
segment is encoded as `%2E` because `.` is reserved in Linux path lookup. Terminal
entries preserve the original name. Discovery includes immediate real directories,
including hidden ones. Symbolic links inside a projected directory retain native
symlink behavior. A conflict during automatic refresh leaves the last valid
projection available. Run `discreetfs reload TARGET` to check the refresh explicitly.

Use directories within the same projected terminal for atomic rename and hard
link operations. Moving between terminals may require copying and deleting via
the calling tool, as it does across filesystem boundaries.

## Objectives

- Reduce accidental visual disclosure during filesystem navigation.
- Organize directories into virtual prefix trees.
- Support Compact, Expanded and combined projections.
- Support customizable projection names.
- Preserve the original directory structure.
- Provide transparent access to existing files.
- Support writable and read-only mounts.
- Support multiple independent mounts.
- Provide CLI, TUI and graphical interfaces.
- Support foreground and background execution.
- Support automation and external service managers.
- Integrate with supported desktop privacy mechanisms.
- Support selective history cleanup.
- Support reversible privacy configuration changes.
- Operate without a centralized daemon.
- Remain independent of external services.

## Mount lifecycle

Each FUSE mount requires a running process to handle filesystem requests.

DiscreetFS will support independent mount processes without requiring a centralized daemon.

### Foreground

The mounting process remains in the foreground until the filesystem is unmounted.

This mode supports debugging, development and integration with service managers such as systemd.

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy compact \
    --foreground
```

```mermaid
flowchart TD
    Terminal["Terminal or service manager"] --> Process["DiscreetFS foreground process"]
    Process <-->|"FUSE requests"| Kernel["Linux kernel"]
    Kernel <--> Mount["Virtual filesystem"]
    Process <-->|"Filesystem operations"| Source["Source directory"]
    Unmount["Unmount request"] --> Process
    Process --> Exit["Process exits"]
```

### Background

The command starts an independent process responsible for the mount and returns after confirming successful initialization.

The filesystem remains mounted independently of the original command and terminal.

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy compact \
    --background
```

```mermaid
sequenceDiagram
    actor User
    participant CLI as DiscreetFS CLI
    participant Worker as Mount worker
    participant Kernel as Linux FUSE

    User->>CLI: Mount in background
    CLI->>CLI: Validate configuration
    CLI->>Worker: Start independent process
    Worker->>Kernel: Initialize mount

    alt Mount succeeds
        Kernel-->>Worker: Initialization successful
        Worker-->>CLI: Mount ready
        CLI-->>User: Success and exit
        Note over Worker,Kernel: Worker continues serving requests
    else Initialization fails
        Kernel-->>Worker: Error
        Worker-->>CLI: Report failure and exit
        CLI-->>User: Nonzero exit status
    end
```

Mount initialization failures and startup timeouts must be reported through appropriate error messages and exit statuses.

### Execution mode selection

There is no default execution mode.

Exactly one execution mode must be explicitly selected.

| Foreground | Background | Result |
|---|---|---|
| No | No | Error |
| Yes | No | Foreground |
| No | Yes | Background |
| Yes | Yes | Error |

Invalid combinations must result in a nonzero exit status.

This requirement also applies to mounts initiated through interactive interfaces.

### Independent mount processes

```mermaid
flowchart TD
    UI["CLI / TUI / GUI"]

    UI --> WorkerA["Mount process A"]
    UI --> WorkerB["Mount process B"]
    UI --> WorkerC["Mount process C"]

    WorkerA --> MountA["~/Workspace"]
    WorkerB --> MountB["~/Presentation"]
    WorkerC --> MountC["~/Personal"]

    MountA --> SourceA["Source directory A"]
    MountB --> SourceB["Source directory B"]
    MountC --> SourceC["Source directory C"]
```

Each mount has an independent runtime lifecycle.

Closing a management interface must not terminate mounts running independently in the background.

Native operating system mechanisms should be used for mount discovery and unmounting wherever possible.

The project will avoid unnecessary process registries, databases and persistent management services.

### Mount states

```mermaid
stateDiagram-v2
    [*] --> Validating
    Validating --> Starting: Valid configuration
    Validating --> Failed: Invalid configuration
    Starting --> Mounted: Initialization successful
    Starting --> Failed: Initialization error
    Mounted --> Unmounting: Unmount requested
    Mounted --> Disconnected: Unexpected worker failure
    Unmounting --> Mounted: Unmount failed
    Unmounting --> Stopped: Unmount successful
    Disconnected --> Stopped: Stale mount removed
    Failed --> [*]
    Stopped --> [*]
```

Unexpected process termination may leave a disconnected FUSE mount. DiscreetFS must provide appropriate diagnostics and support recovery through native unmounting mechanisms.

## User interfaces

DiscreetFS aims to provide three complementary interfaces.

| Interface | Technology | Purpose |
|---|---|---|
| CLI | Cobra and pflag | Commands, scripting and automation. |
| TUI | Charmbracelet | Interactive terminal configuration and management. |
| GUI | Fyne | Graphical configuration and desktop integration. |

```mermaid
flowchart TD
    CLI["CLI<br/>Cobra and pflag"]
    TUI["TUI<br/>Charmbracelet"]
    GUI["GUI<br/>Fyne"]

    CLI --> Core["Shared application core"]
    TUI --> Core
    GUI --> Core

    Core --> Projection["Projection management"]
    Core --> Mount["Mount management"]
    Core --> Privacy["Privacy Integration"]
    Core --> Config["Configuration"]
```

All interfaces will share the same application core, commands, queries, validation rules and mount management logic.

### Command-line interface

The CLI supports:

- Explicit arguments and options.
- Predictable exit codes.
- Shell completion.
- Structured output.
- Non-interactive execution.
- Integration with scripts and service managers.

### Terminal user interface

Running DiscreetFS without arguments opens the TUI.

```bash
discreetfs
```

The TUI supports these filesystem workflows:

- Selecting source directories and mount points.
- Selecting projection strategies.
- Customizing projection names.
- Previewing virtual directory hierarchies.
- Selecting foreground or background execution.
- Configuring mount permissions.
- Reviewing mount configurations.
- Listing and inspecting active mounts.
- Reloading or unmounting filesystems.

Planned privacy workflows include:

- Detecting privacy providers.
- Auditing directories.
- Reviewing and applying privacy configurations.

```mermaid
flowchart TD
    Start["discreetfs"] --> Menu["Main menu"]

    Menu --> New["Create mount"]
    Menu --> Manage["Manage mounts"]
    Menu --> Preview["Preview projection"]
    Menu --> Exit["Exit"]

    New --> Source["Select source and target"]
    Source --> Strategy["Select projection strategy"]
    Strategy --> Both{"Both strategies?"}
    Both -->|Yes| Names["Configure projection names"]
    Both -->|No| Mode["Select execution mode"]
    Names --> Mode
    Mode --> Access["Configure access mode"]
    Access --> Review["Review configuration"]
    Review --> Confirm{"Confirm mount?"}
    Confirm -->|Yes| Mount["Create mount"]
    Confirm -->|No| Menu
```

Running without arguments requires an interactive terminal.

Non-interactive commands must not silently open the TUI or request interactive input.

### Graphical user interface

A graphical interface using [Fyne](https://github.com/fyne-io/fyne) is planned for a future release.

Planned capabilities include:

- Graphical mount creation and configuration.
- Directory selection.
- Interactive projection previews.
- Active mount management.
- Reusable mount configurations.
- Privacy audits.
- Privacy provider configuration.
- Desktop notifications.
- System tray integration where supported.

The GUI is intended to be distributed separately to keep graphical dependencies optional for terminal and headless environments.

## Command reference

### Filesystem commands

| Command | Purpose |
|---|---|
| discreetfs | Open the TUI. |
| discreetfs mount | Create a mount. |
| discreetfs unmount | Unmount a filesystem. |
| discreetfs list | List active mounts. |
| discreetfs inspect | Inspect a mount. |
| discreetfs tree | Preview a projection. |
| discreetfs reload | Rebuild a mounted projection immediately. |
| discreetfs discover | List immediate source directories. |
| discreetfs resolve | Translate a virtual path to its source path. |
| discreetfs paths | Find virtual paths for an original directory name. |
| discreetfs validate | Check mount configuration without mounting. |
| discreetfs profile | Save, list, show or delete reusable mount configurations. |
| discreetfs completion | Generate shell completion scripts. |

### Mount options

| Option | Purpose |
|---|---|
| --strategy compact | Use the Shortest Unique Prefix strategy. |
| --strategy expanded | Use full name decomposition. |
| --strategy both | Expose both projections. |
| --compact-name | Customize the Compact projection root. |
| --expanded-name | Customize the Expanded projection root. |
| --foreground | Run the mount in the foreground. |
| --background | Run the mount in the background. |
| --read-only | Prevent write operations through the mount. |

### Mount with custom projection names

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy both \
    --compact-name Short \
    --expanded-name Full \
    --background
```

Custom projection names are only applicable when both strategies are enabled.

### Read-only mount

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy both \
    --read-only \
    --background
```

### Projection previews

```bash
discreetfs tree ~/Projects --strategy compact

discreetfs tree ~/Projects --strategy expanded

discreetfs tree ~/Projects --strategy both
```

Custom projection names can also be used in previews.

### Resolve and validate projections

```bash
discreetfs discover ~/Projects
discreetfs paths ~/Projects Amber --strategy both --json
discreetfs resolve ~/Projects A/M/B/E/Amber/file.txt
discreetfs validate ~/Projects ~/Workspace --strategy both --read-only
discreetfs reload ~/Workspace
```

### Reuse a mount configuration

```bash
discreetfs profile save presentation ~/Projects ~/Workspace --strategy both --read-only
discreetfs profile list
discreetfs profile show presentation
discreetfs mount --profile presentation --background
discreetfs profile delete presentation
```

Profiles use private JSON files under `$XDG_CONFIG_HOME/discreetfs/profiles`.
Saving an existing name replaces that profile. Choose the execution mode each
time you mount. The remaining mount settings come from the selected profile.

### Run under a service manager

Use the foreground mode so the service manager can supervise the FUSE process.
For example, a systemd user unit can use the following service configuration.

```ini
[Service]
Type=simple
ExecStart=/absolute/path/to/discreetfs mount --profile presentation --foreground
KillSignal=SIGTERM
```

The CLI prints `Mount ready` after FUSE is serving the mount. SIGTERM and Ctrl+C
request a normal unmount. Close open files or leave the mount directory before
stopping the service so a busy mount can be released.

### List active mounts

```bash
discreetfs list
```

### Structured JSON output

```bash
discreetfs list --json
```

### Inspect a mount

```bash
discreetfs inspect ~/Workspace
```

### Unmount a filesystem

```bash
discreetfs unmount ~/Workspace
```

### Unmount all managed mounts

```bash
discreetfs unmount --all
```

### Native unmounting

```bash
fusermount3 -u ~/Workspace
```

### Shell completion

```bash
discreetfs completion bash
discreetfs completion zsh
discreetfs completion fish
```

## Privacy Integration

Organizing directories into prefix trees addresses only one source of accidental disclosure.

Desktop environments and applications may independently record, index and display original filesystem paths.

Privacy Integration is an optional module intended to help users identify and reduce these additional sources of exposure.

It will remain usable independently of FUSE mounting.

### Overview

| Operation | Purpose |
|---|---|
| Detect | Identify available privacy providers. |
| Audit | Identify potential exposure and existing records. |
| Exclude | Configure supported tracking exclusions. |
| Cleanup | Remove existing related history entries. |
| Preview | Review changes without applying them. |
| Restore | Restore managed configuration changes. |
| Prepare | Prepare a source directory for discreet navigation. |

Exclusion and cleanup are separate operations.

Removing existing records does not necessarily prevent new records from being created. Excluding a directory from search indexing does not necessarily prevent applications from adding it to recent file lists.

### Source and target privacy

The source directory and virtual mount point must be treated independently.

```mermaid
flowchart TD
    Source["Physical source directory<br/>~/.local/share/workspaces"]
    FUSE["DiscreetFS FUSE projection"]
    Target["Virtual filesystem<br/>~/Workspace"]
    Privacy["Privacy Integration"]
    Index["Desktop search indexes"]
    History["Recent files and activity history"]
    Apps["File managers, terminals and IDEs"]

    Source <--> FUSE
    FUSE <--> Target
    Apps --> Target

    Privacy -->|"Source privacy policy"| Source
    Privacy -->|"Optional target privacy policy"| Target

    Privacy -->|"Supported exclusions"| Index
    Privacy -->|"Supported exclusions and cleanup"| History
```

Users may want to exclude the original source directory from supported search indexes and history mechanisms while retaining normal desktop functionality for the virtual filesystem.

Alternatively, both paths may receive privacy configurations.

### Tracking mechanisms

Privacy Integration will consider the following mechanisms:

| Mechanism | Examples |
|---|---|
| Filesystem indexing | KDE Baloo, GNOME LocalSearch |
| Recent file tracking | GTK RecentManager, KDE KRecentDocument |
| Desktop activity tracking | KDE Activity Manager |
| Directory navigation history | zoxide |
| File manager history | Dolphin, Nautilus |
| File selection history | GTK and Qt file dialogs |
| Application history | Editors and IDEs |
| Shell history | Bash, Zsh, Fish |
| Thumbnail caches | Desktop thumbnail providers |
| Bookmarks | File manager places and favorites |

Support will depend on the capabilities and interfaces provided by each component.

### Privacy providers

Each supported desktop component will be represented by an independent privacy provider.

```mermaid
flowchart TD
    Module["Privacy Integration"]
    Module --> KDE["KDE providers"]
    Module --> GNOME["GNOME / GTK providers"]
    Module --> Other["Other providers"]

    KDE --> Baloo["Baloo"]
    KDE --> Activities["KActivityManager"]
    KDE --> Recent["KRecentDocument"]

    GNOME --> Search["LocalSearch"]
    GNOME --> GTK["GTK RecentManager"]

    Other --> Zoxide["zoxide"]
    Other --> Thumbnails["Thumbnail caches"]
    Other --> Applications["Application-specific providers"]
```

Initial integrations will focus on Linux desktop environments and commonly used navigation tools.

| Provider | Planned integration |
|---|---|
| KDE Baloo | Directory exclusions and indexing configuration. |
| KDE Activity Manager | Selective removal of resource activity records. |
| KDE KRecentDocument | Selective removal of recent document entries. |
| GNOME LocalSearch | Directory exclusions and indexing configuration. |
| GTK RecentManager | Selective removal of recent file entries. |
| zoxide | Directory exclusions and history cleanup. |
| XDG thumbnail providers | Selective thumbnail cache cleanup. |

Additional providers may be introduced for file managers, desktop environments, shells, editors and IDEs.

Providers will declare their supported capabilities independently.

Unavailable or unsupported capabilities must be reported explicitly rather than treated as successful operations.

### Privacy operation lifecycle

```mermaid
flowchart TD
    Request["Privacy operation requested"] --> Detect["Detect available providers"]
    Detect --> Capabilities["Inspect provider capabilities"]
    Capabilities --> Audit["Inspect selected paths"]
    Audit --> Plan["Generate operation plan"]
    Plan --> DryRun{"Preview only?"}
    DryRun -->|Yes| Report["Return proposed changes"]
    DryRun -->|No| Auth{"Explicit authorization?"}
    Auth -->|No| Cancel["Cancel without changes"]
    Auth -->|Yes| Execute["Execute supported operations"]
    Execute --> Verify["Verify results where possible"]
    Verify --> Results["Report successes, failures and unsupported operations"]
```

### Detect available providers

```bash
discreetfs privacy detect
```

Detection must not depend exclusively on the currently active desktop environment.

Applications from different desktop environments may coexist on the same system.

### Audit a directory

```bash
discreetfs privacy audit ~/Projects
```

The audit operation must not modify system configuration or remove history entries.

### Preview privacy exclusions

```bash
discreetfs privacy exclude ~/Projects --dry-run
```

The preview should identify supported providers, proposed configuration changes and unsupported operations.

### Apply privacy exclusions

```bash
discreetfs privacy exclude ~/Projects
```

Exclusions will only be applied to mechanisms that provide an appropriate exclusion capability.

Existing unrelated configuration must be preserved.

### Clean existing history

```bash
discreetfs privacy cleanup ~/Projects
```

Cleanup operations must be limited to records associated with the selected directory.

Unrelated history must remain unchanged.

### Select specific providers

```bash
discreetfs privacy cleanup ~/Projects \
    --provider gtk \
    --provider kde-activities
```

### Restore privacy settings

```bash
discreetfs privacy restore ~/Projects
```

Restoration will apply to reversible configuration changes previously managed by DiscreetFS.

Existing user configuration and subsequent external changes must be respected.

Restoration will not recover history records that have already been deleted.

### Prepare a source directory

```bash
discreetfs privacy prepare ~/.local/share/workspaces
```

The preparation helper may assist with:

- Creating a dedicated source directory.
- Configuring directory permissions.
- Detecting available privacy providers.
- Applying supported search indexing exclusions.
- Applying supported history exclusions.
- Creating supported directory exclusion markers.
- Removing related history entries when explicitly requested.
- Reporting unsupported privacy mechanisms.

Directory permissions do not prevent applications running under the same user account from accessing or recording filesystem paths.

### Integration with mounting

Privacy operations may also be requested explicitly during mount initialization.

```bash
discreetfs mount ~/Projects ~/Workspace \
    --strategy both \
    --background \
    --exclude-source-from-indexing \
    --cleanup-source-history
```

Planned options include:

| Option | Purpose |
|---|---|
| --exclude-source-from-indexing | Exclude the source from supported search indexes. |
| --exclude-source-from-history | Configure supported source history exclusions. |
| --cleanup-source-history | Remove existing source history entries. |
| --exclude-target-from-indexing | Exclude the mount from supported search indexes. |
| --exclude-target-from-history | Configure supported mount history exclusions. |
| --cleanup-target-history | Remove existing mount history entries. |

Mounting a filesystem must not modify desktop privacy settings unless explicitly requested.

Privacy configuration changes may remain effective after a filesystem is unmounted.

Their lifecycle will be managed separately from the mount itself.

### Interactive privacy management

The TUI and future GUI will provide interactive access to Privacy Integration.

Users will be able to:

- Detect available providers.
- Inspect provider capabilities.
- Audit source directories and mount points.
- Select individual providers.
- Review proposed changes.
- Configure supported exclusions.
- Authorize selective history cleanup.
- Restore previously managed settings.
- Inspect operation results and limitations.

### Declarative environments

Privacy Integration should accommodate declaratively managed systems, including NixOS and Home Manager.

Configuration files managed by external tools must not be silently overwritten.

Where direct modification is inappropriate, DiscreetFS should provide configuration recommendations or compatible declarative configuration fragments.

### Privacy Integration principles

- Explicit user authorization.
- Selective and directory-scoped operations.
- Reversible configuration changes where possible.
- Preservation of unrelated history.
- Provider-specific capability detection.
- Least privilege.
- Local execution.
- Transparent operation results.
- Compatibility with declarative environments.
- No continuous background history cleanup by default.

## Architecture

DiscreetFS will follow Hexagonal Architecture, also known as Ports and Adapters, combined with Command Query Responsibility Segregation (CQRS).

The project will be organized as a modular monolith with independent runtime processes for each mounted filesystem.

Domain and application logic will remain independent of user interfaces, operating system integrations and filesystem libraries.

### Architectural overview

```mermaid
flowchart TD
    subgraph InboundAdapters["Inbound adapters"]
        CLI["CLI"]
        TUI["TUI"]
        GUI["GUI"]
    end

    subgraph Core["Application core"]
        direction TB

        subgraph InboundPorts["Inbound ports"]
            CommandPort["Command contracts"]
            QueryPort["Query contracts"]
        end

        subgraph Application["Application layer"]
            Commands["Command handlers"]
            Queries["Query handlers"]
        end

        subgraph Domain["Domain layer"]
            Trie["Trie"]
            Projection["Projection strategies"]
            Mount["Mount specifications"]
            Privacy["Privacy policies"]
        end

        subgraph OutboundPorts["Outbound ports"]
            FilesystemPort["Filesystem ports"]
            ProcessPort["Process ports"]
            PrivacyPort["Privacy ports"]
            ConfigPort["Configuration ports"]
        end

        CommandPort --> Commands
        QueryPort --> Queries
        Commands --> Domain
        Queries --> Domain
        Commands --> OutboundPorts
        Queries --> OutboundPorts
    end

    subgraph OutboundAdapters["Outbound adapters"]
        FUSE["Go-FUSE"]
        OS["Linux APIs"]
        Providers["Privacy providers"]
        Config["Local configuration"]
    end

    CLI --> InboundPorts
    TUI --> InboundPorts
    GUI --> InboundPorts

    FilesystemPort -.->|implemented by| FUSE
    ProcessPort -.->|implemented by| OS
    PrivacyPort -.->|implemented by| Providers
    ConfigPort -.->|implemented by| Config
```

Outbound ports are defined by the application core and implemented by infrastructure adapters.

### Architectural layers

| Layer | Responsibility |
|---|---|
| Domain | Domain models, projection strategies, prefix trees, mount specifications and privacy policies. |
| Application | Commands, queries, use cases and orchestration. |
| Inbound ports | Contracts exposed by application use cases. |
| Outbound ports | Contracts required for interaction with external resources. |
| Inbound adapters | CLI, TUI, GUI and incoming filesystem operations. |
| Outbound adapters | Filesystem mounting, physical filesystem access, process management and privacy integrations. |
| Bootstrap | Dependency composition and application initialization. |

### Domain

The domain will represent the fundamental concepts of DiscreetFS without depending on specific frameworks or infrastructure libraries.

| Concept | Responsibility |
|---|---|
| Source directory | Represent a directory selected for projection. |
| Virtual path | Represent a projected filesystem path. |
| Trie | Represent and resolve prefix trees. |
| Projection strategy | Determine directory name decomposition. |
| Projection | Represent a virtual directory hierarchy. |
| Projection names | Represent configurable projection root names. |
| Mount specification | Represent mount configuration. |
| Execution mode | Represent foreground or background execution. |
| Access mode | Represent writable or read-only access. |
| Mount profile | Represent a reusable mount configuration. |
| Privacy policy | Represent requested privacy behavior. |
| Provider capabilities | Represent supported privacy operations. |
| Privacy audit | Represent findings and limitations associated with a directory. |

### Application

The application layer will coordinate domain logic and external resources through explicit use cases.

User interfaces will invoke application use cases rather than directly manipulating FUSE sessions, operating system processes or privacy provider configurations.

Validation rules and application behavior must remain consistent across all interfaces.

### CQRS

Commands represent operations that modify application or external system state.

Queries represent operations that retrieve or evaluate information without intentionally modifying state.

```mermaid
flowchart LR
    UI["CLI / TUI / GUI"]

    UI --> Command["Command"]
    UI --> Query["Query"]

    Command --> CH["Command handler"]
    Query --> QH["Query handler"]

    CH --> Validation["Domain validation"]
    Validation --> Action["State-changing operation"]

    QH --> Read["Read-only operation"]

    Action --> WritePort["Outbound port"]
    Read --> ReadPort["Outbound port"]

    WritePort --> Infrastructure["Infrastructure adapters"]
    ReadPort --> Infrastructure
```

CQRS will be used without requiring separate databases, event sourcing, message brokers or distributed services.

#### Filesystem commands

| Command | Responsibility |
|---|---|
| MountCommand | Create a filesystem mount. |
| UnmountCommand | Unmount a filesystem. |
| UnmountAllCommand | Unmount managed filesystems. |
| ReloadCommand | Refresh an existing projection. |
| SaveProfileCommand | Save a reusable mount configuration. |
| DeleteProfileCommand | Remove a saved mount configuration. |

#### Filesystem queries

| Query | Responsibility |
|---|---|
| ListMountsQuery | List active mounts. |
| InspectMountQuery | Retrieve mount information. |
| PreviewProjectionQuery | Generate a virtual hierarchy preview. |
| ResolvePathQuery | Resolve a virtual path to its source. |
| FindVirtualPathsQuery | Find projected paths for a source directory. |
| DiscoverDirectoriesQuery | Discover available source directories. |
| ValidateMountQuery | Validate a proposed mount configuration. |
| ListProfilesQuery | List saved mount profiles. |
| GetProfileQuery | Retrieve a saved mount profile. |

#### Privacy commands

| Command | Responsibility |
|---|---|
| ExcludePathCommand | Apply supported privacy exclusions. |
| CleanupHistoryCommand | Remove selected history records. |
| RestorePrivacySettingsCommand | Restore managed privacy settings. |
| PrepareSourceDirectoryCommand | Prepare a directory for discreet navigation. |

#### Privacy queries

| Query | Responsibility |
|---|---|
| DetectPrivacyProvidersQuery | Identify available providers. |
| AuditPathPrivacyQuery | Identify potential directory exposure. |
| PreviewPrivacyChangesQuery | Describe proposed privacy changes. |
| GetPrivacyCapabilitiesQuery | Retrieve provider capabilities. |
| ListPrivacyExclusionsQuery | Retrieve existing exclusions. |

Filesystem operations such as reading files, writing files and resolving inodes will not be individually routed through application-level CQRS handlers.

These operations will remain within the filesystem integration layer where appropriate.

### Ports and Adapters

Ports will define explicit contracts between application use cases and external resources.

Adapters will implement these contracts using appropriate libraries, operating system interfaces or desktop integration mechanisms.

#### Inbound adapters

| Adapter | Technology |
|---|---|
| CLI | Cobra and pflag |
| TUI | Bubble Tea, Bubbles, Huh and Lip Gloss |
| GUI | Fyne |
| Filesystem requests | Go-FUSE node interfaces |

#### Outbound ports and adapters

| Port | Planned adapter |
|---|---|
| DirectoryDiscovery | Go standard filesystem APIs |
| FilesystemMount | Go-FUSE |
| MountRegistry | Native Linux mount information |
| ProcessLauncher | Go process execution APIs |
| NativeUnmount | Native FUSE unmounting mechanisms |
| MountProfileRepository | Local configuration storage |
| DirectoryWatcher | fsnotify |
| PrivacyProvider | Desktop-specific integration |
| PrivacyAuditor | Provider-specific inspection |
| PrivacyExcluder | Provider-specific configuration |
| HistoryCleaner | Provider-specific history management |
| PrivacySettingsRestorer | Managed configuration restoration |

Ports should remain focused on the capabilities required by their consumers.

Privacy providers must not be required to implement operations that their underlying systems do not support.

### Dependency rules

```mermaid
flowchart TD
    Bootstrap["Bootstrap"]
    Inbound["Inbound adapters"]
    Outbound["Outbound adapters"]
    Application["Application"]
    Ports["Application ports"]
    Domain["Domain"]

    Bootstrap --> Inbound
    Bootstrap --> Outbound
    Bootstrap --> Application

    Inbound --> Application
    Inbound --> Ports

    Application --> Ports
    Application --> Domain

    Outbound --> Ports
    Outbound --> Domain

    Ports --> Domain
```

Arrows represent source code dependencies.

The domain must not depend on the application layer, user interfaces or infrastructure adapters.

The application layer must not depend on concrete infrastructure implementations.

Dependencies will be composed explicitly through constructors and a dedicated bootstrap layer.

Dependency injection frameworks, mandatory command buses and service locators are not required.

### Mount command execution

```mermaid
sequenceDiagram
    actor User
    participant UI as CLI / TUI / GUI
    participant Handler as Mount command handler
    participant Domain
    participant Discovery as Directory discovery port
    participant Mount as Filesystem mount port

    User->>UI: Request mount
    UI->>Handler: Execute MountCommand
    Handler->>Domain: Validate mount specification
    Domain-->>Handler: Validation result
    Handler->>Discovery: Discover source directories
    Discovery-->>Handler: Source directories
    Handler->>Domain: Construct projection
    Domain-->>Handler: Projection result
    Handler->>Mount: Initialize mount
    Mount-->>Handler: Mount result
    Handler-->>UI: Operation result
    UI-->>User: Report mount status
```

### Projection module

Responsible for:

- Constructing prefix trees.
- Computing shortest unique prefixes.
- Applying complete name decomposition.
- Resolving virtual paths.
- Generating projection previews.
- Validating directory names.
- Detecting naming conflicts.

The projection module will remain independent of Go-FUSE and operating system APIs.

### Filesystem module

Responsible for exposing projected directories through FUSE.

```mermaid
flowchart TD
    Apps["File managers, terminals and IDEs"]
    Kernel["Linux VFS / FUSE"]
    Adapter["Go-FUSE adapter"]
    Synthetic["Synthetic directory nodes"]
    Terminal["Terminal directory nodes"]
    Trie["Virtual prefix tree"]
    Loopback["Loopback filesystem operations"]
    Source["Underlying filesystem"]

    Apps <--> Kernel
    Kernel <--> Adapter
    Adapter --> Synthetic
    Adapter --> Terminal
    Synthetic --> Trie
    Terminal <--> Loopback
    Loopback <--> Source
```

Synthetic directories will represent the virtual prefix hierarchy.

Terminal directories will preserve their original names and provide access to their corresponding source directories.

Operations within projected source directories will be delegated to the underlying filesystem using existing Go-FUSE abstractions where appropriate.

The implementation must account for:

- Filesystem permissions.
- Symbolic links and hard links.
- Concurrent access.
- Inode identity.
- Cache invalidation.
- Consistency between projections.
- Read-only mounts.
- External filesystem changes.
- Mount lifecycle behavior.

Synthetic directories must not be treated as ordinary writable source directories.

### Mount module

Responsible for:

- Mount configuration validation.
- Foreground execution.
- Background process initialization.
- Mount readiness confirmation.
- Mount discovery and inspection.
- Unmounting.
- Process lifecycle management.
- Recovery from failed initialization.

Each mount will have an independent runtime lifecycle.

A centralized management daemon will not be required.

### Privacy module

Responsible for coordinating privacy providers, audits, exclusions, cleanup and restoration.

It will remain independent of FUSE and projection implementation details.

Provider-specific operations will be isolated behind outbound ports.

```mermaid
flowchart TD
    UI["CLI / TUI / GUI"]

    subgraph Application["Privacy application module"]
        Commands["Privacy command handlers"]
        Queries["Privacy query handlers"]
        Policy["Privacy policies"]
        Capabilities["Provider capabilities"]

        Commands --> Policy
        Queries --> Capabilities
        Commands --> Capabilities
    end

    subgraph Ports["Privacy outbound ports"]
        Detect["Provider detection"]
        Audit["Privacy auditing"]
        Exclude["Path exclusion"]
        Cleanup["History cleanup"]
        Restore["Settings restoration"]
    end

    subgraph Adapters["Provider adapters"]
        KDE["KDE"]
        GTK["GTK"]
        GNOME["LocalSearch"]
        Zoxide["zoxide"]
        Other["Additional providers"]
    end

    UI --> Commands
    UI --> Queries

    Commands --> Exclude
    Commands --> Cleanup
    Commands --> Restore

    Queries --> Detect
    Queries --> Audit

    Ports -.->|supported capabilities| Adapters
```

The module will distinguish between unsupported operations, unavailable providers, successful changes, partial failures and operation errors.

### Configuration

Configuration will be shared across application use cases and user interfaces.

Persistent configuration, runtime state and diagnostic information should be stored separately using platform-appropriate conventions.

Linux implementations should follow the XDG Base Directory specification where applicable.

| Location | Purpose |
|---|---|
| XDG_CONFIG_HOME | User configuration and reusable profiles. |
| XDG_STATE_HOME | Managed privacy settings and diagnostic state. |
| XDG_RUNTIME_DIR | Temporary runtime information where required. |
| XDG_CACHE_HOME | Disposable application caches where required. |

Configuration must not require an external database or network service.

Sensitive configuration and diagnostic information should remain local and accessible only to the appropriate user.

The configuration adapter resolves the `discreetfs` subdirectory in each XDG location. Unset and relative values use `~/.config`, `~/.local/state`, and `~/.cache` for configuration, state, and cache respectively. Runtime storage is unavailable unless `XDG_RUNTIME_DIR` is absolute. Resolution leaves directory creation to the operation that needs storage.

### Adding a use case

Use the projection preview query as the starting example. Define the interface consumed by CLI or TUI in application inbound ports, implement the handler in application queries for reads or commands for operations that change state, and wire it in bootstrap. Keep domain rules independent of adapters. When a handler needs an external resource, define the contract under application outbound ports and implement it in an outbound adapter. Configuration stays in the outbound adapter until a use case needs it.

- Keep CLI command registration in the root command. Each command owns its arguments, flags and output in its own file. Give a group of related subcommands its own package when they share logic.
- Keep Bubble Tea startup in the TUI entry point. Each screen owns its state, input handling and rendering. Add a navigation model when a second screen needs routing, and give multi-step workflows their own package when their state and behavior grow.
- Group related commands, queries and ports by capability as they grow, such as mount management or privacy. Both adapters call the same handlers. Bootstrap wires dependencies and leaves validation and orchestration to the handlers.

The CLI writes command results to stdout and diagnostics to stderr. Exit status is `0` for success, `2` for invalid invocation, and `1` for operational failure. Bootstrap uses `log/slog` for operational diagnostics. Log statements should describe the operation and avoid logging paths, directory names, and raw errors that may contain them.

### Repository structure

```text
discreet-fs/
├── src/
│   ├── cmd/
│   │   ├── discreetfs/
│   │   └── discreetfs-gui/
│   └── internal/
│       ├── domain/
│       │   ├── directory/
│       │   ├── trie/
│       │   ├── projection/
│       │   ├── mount/
│       │   └── privacy/
│       ├── application/
│       │   ├── commands/
│       │   │   ├── mount/
│       │   │   └── privacy/
│       │   ├── queries/
│       │   │   ├── mount/
│       │   │   ├── projection/
│       │   │   └── privacy/
│       │   └── ports/
│       │       ├── inbound/
│       │       └── outbound/
│       ├── adapters/
│       │   ├── inbound/
│       │   │   ├── cli/
│       │   │   ├── tui/
│       │   │   ├── gui/
│       │   │   └── fuse/
│       │   └── outbound/
│       │       ├── fuse/
│       │       ├── filesystem/
│       │       ├── process/
│       │       ├── mountinfo/
│       │       ├── config/
│       │       └── privacy/
│       │           ├── kde/
│       │           ├── gtk/
│       │           ├── localsearch/
│       │           ├── zoxide/
│       │           └── thumbnails/
│       └── bootstrap/
├── tests/
│   ├── integration/
│   └── e2e/
├── .github/
├── go.mod
├── go.sum
├── README.md
└── LICENSE
```

The proposed structure may evolve as implementation requirements and module boundaries are validated.

### Testing

Automated tests, including CLI and TUI end-to-end coverage, are planned for v1.
The v0 MVP uses build checks and manual verification inside Lima.

The architecture must support testing domain logic and application use cases independently of FUSE sessions, graphical environments and desktop services.

| Test category | Scope |
|---|---|
| Unit | Domain models, tries, projection strategies and validation. |
| Application | Command handlers, query handlers and use cases. |
| Integration | FUSE, filesystem operations, processes and privacy providers. |
| End-to-end | Complete CLI, TUI and mount management workflows. |
| Compatibility | Desktop environments, file managers, editors and development tools. |
| Performance | Filesystem overhead, metadata operations and concurrent access. |

Testing should cover:

- Prefix tree construction.
- Shortest Unique Prefix computation.
- Full name decomposition.
- Unicode and naming conflicts.
- Mount configuration validation.
- Filesystem operations.
- Concurrent filesystem access.
- Cache consistency between projections.
- Mount lifecycle and process recovery.
- Privacy provider capability detection.
- Selective history cleanup.
- Configuration restoration.
- Compatibility with conventional development tools.

Filesystem tests involving writes and deletions must use isolated test directories.

Privacy Integration tests must avoid modifying real user settings or histories.

## Technology stack

| Component | Technology |
|---|---|
| Language | [Go](https://go.dev/) |
| Filesystem | [go-fuse](https://github.com/hanwen/go-fuse) |
| CLI | [Cobra](https://github.com/spf13/cobra) |
| Flags | [pflag](https://github.com/spf13/pflag) |
| Interactive prompts | [Huh](https://github.com/charmbracelet/huh) |
| TUI framework | [Bubble Tea](https://github.com/charmbracelet/bubbletea) |
| TUI components | [Bubbles](https://github.com/charmbracelet/bubbles) |
| Terminal styling | [Lip Gloss](https://github.com/charmbracelet/lipgloss) |
| GUI | [Fyne](https://github.com/fyne-io/fyne) |
| Logging | [log/slog](https://pkg.go.dev/log/slog) |
| Terminal detection | [golang.org/x/term](https://pkg.go.dev/golang.org/x/term) |
| Table formatting | [text/tabwriter](https://pkg.go.dev/text/tabwriter) |
| Filesystem monitoring | [fsnotify](https://github.com/fsnotify/fsnotify) |
| D-Bus integration | [godbus/dbus](https://github.com/godbus/dbus) |
| System interfaces | [golang.org/x/sys](https://pkg.go.dev/golang.org/x/sys) |
| Data structure | Trie |
| Compact projection algorithm | Shortest Unique Prefix |
| Architecture | Hexagonal Architecture, Ports and Adapters |
| Application pattern | CQRS |
| Deployment model | Daemonless, independent mount processes |

Dependencies will be introduced according to actual implementation requirements.

## Design principles

| Principle | Application |
|---|---|
| Progressive disclosure | Reveal directory information gradually. |
| Visual privacy | Reduce unnecessary exposure of unrelated activities. |
| Data minimization | Present and retain only necessary information. |
| Non-destructive projection | Preserve the original filesystem structure. |
| Explicit user intent | Require authorization for consequential operations. |
| User autonomy | Allow users to configure their own privacy preferences. |
| Separation of concerns | Keep projection, mounting, privacy and interfaces independent. |
| Dependency inversion | Keep application logic independent of infrastructure. |
| Interoperability | Work with conventional filesystem tools. |
| Operational simplicity | Avoid unnecessary services and infrastructure. |
| Local execution | Keep filesystem paths, configuration and privacy audits local. |
| Predictability | Provide explicit behavior and consistent validation. |
| Software freedom | Preserve the freedoms granted by the software license. |
| Technological independence | Avoid mandatory external services and vendor dependencies. |

## Privacy and limitations

DiscreetFS is intended to reduce accidental visual disclosure during filesystem navigation and interaction with supported desktop components.

It does not provide:

- Encryption.
- Anonymization.
- Access control beyond underlying filesystem permissions.
- Sandboxing.
- Filesystem isolation.
- Protection against privileged processes.
- Comprehensive monitoring prevention.
- Guaranteed removal of historical records.

Both projection strategies preserve the original directory name as the terminal entry. They control when directory names become visible rather than permanently concealing them.

Original directories remain accessible through their physical paths.

Directory names may still be exposed through absolute paths, symbolic links, logs, metadata, application histories and other mechanisms.

Directory names may also be reconstructed from their virtual paths.

Custom projection names do not provide additional security or access restrictions.

Privacy integrations depend on the capabilities of each operating system, desktop environment and application.

An indexing exclusion does not necessarily prevent recent file tracking. History cleanup does not necessarily prevent future records from being created.

Write operations performed through writable mounts affect the original files, including modifications and deletions.

Recursive deletion of a synthetic directory may also result in deletion of underlying files if the mount permits writing.

DiscreetFS does not guarantee the confidentiality of files, directory names or workspace identities.

## Roadmap

### Development overview

```mermaid
flowchart TD
    Core["Domain and projection core"]

    Core --> FUSE["FUSE integration"]
    Core --> CLI["Command-line interface"]
    Core --> Privacy["Privacy provider architecture"]

    FUSE --> Lifecycle["Mount lifecycle"]
    Lifecycle --> CLI
    CLI --> TUI["Terminal user interface"]

    Privacy --> Providers["Desktop privacy integrations"]
    Providers --> PrivacyUI["Interactive privacy management"]
    TUI --> PrivacyUI

    PrivacyUI --> GUI["Graphical user interface"]
    Lifecycle --> Quality["Testing and compatibility"]
    Providers --> Quality
    TUI --> Quality

    Quality --> Distribution["Packaging and distribution"]
```

### Core and projection

- [x] Source directory discovery.
- [x] Prefix tree implementation.
- [x] Shortest Unique Prefix algorithm.
- [x] Compact projection.
- [x] Expanded projection.
- [x] Combined projections.
- [x] Custom projection names.
- [x] Unicode and naming conflict handling.
- [x] Projection previews.
- [x] Path resolution.

### Filesystem and mount lifecycle

- [x] Go-FUSE integration.
- [x] Synthetic directories.
- [x] Original terminal directory names.
- [x] Transparent filesystem operations.
- [x] Read-only and writable mounts.
- [x] Foreground execution.
- [x] Background execution.
- [x] Mount readiness confirmation.
- [x] Independent mount management.
- [x] Native mount discovery.
- [x] Native unmounting.
- [x] Filesystem change monitoring.
- [x] Cache consistency between projections.

### Command-line interface

- [x] Cobra command structure.
- [x] Argument and option validation.
- [x] Shell completion.
- [x] Structured JSON output.
- [x] Mount inspection.
- [x] Reusable mount configurations.
- [x] Service manager integration.

### Terminal user interface

- [x] Default interactive entry point.
- [x] Interactive source and target selection.
- [x] Projection configuration.
- [x] Interactive projection previews.
- [x] Mount management.
- [ ] Privacy provider inspection.
- [ ] Privacy configuration assistant.

### Privacy Integration

- [ ] Privacy provider architecture.
- [ ] Provider capability detection.
- [ ] Directory privacy audits.
- [ ] Configuration previews.
- [ ] KDE Baloo integration.
- [ ] KDE Activity Manager integration.
- [ ] KDE recent document integration.
- [ ] GNOME LocalSearch integration.
- [ ] GTK RecentManager integration.
- [ ] zoxide integration.
- [ ] Selective history cleanup.
- [ ] Privacy settings restoration.
- [ ] Source directory preparation.
- [ ] Declarative configuration support.
- [ ] Thumbnail cache integration.
- [ ] Additional application-specific providers.

### Graphical user interface

- [ ] Fyne integration.
- [ ] Graphical mount management.
- [ ] Interactive directory selection.
- [ ] Projection previews.
- [ ] Privacy management.
- [ ] Desktop integration.
- [ ] Independent graphical distribution.

### Distribution and quality

- [ ] Automated unit tests.
- [ ] Application use case tests.
- [ ] Filesystem integration tests.
- [ ] Privacy provider integration tests.
- [ ] End-to-end tests.
- [ ] Performance benchmarks.
- [ ] Compatibility testing.
- [ ] Nix packaging.
- [ ] Home Manager integration.
- [ ] Linux distribution packaging.
- [ ] Automated releases.
- [ ] Technical and user documentation.
- [ ] Evaluation of additional operating systems.

## Project status

**CLI and TUI filesystem workflows are available on Linux.**

The roadmap tracks work on desktop privacy integrations, the graphical interface,
packaging and automated coverage.

Privacy provider support will depend on technical feasibility, available interfaces and compatibility testing.

The architecture and technological decisions may evolve throughout development, research and validation.

## Support the project

[![Sponsor on GitHub](https://img.shields.io/badge/Become_a_Sponsor-GitHub_Sponsors-ea4aaa?style=for-the-badge&labelColor=0b1120&logo=githubsponsors&logoColor=white)](https://github.com/sponsors/guesant)

DiscreetFS is an independent free software project.

Developing a reliable filesystem requires time, research, extensive testing and continuous maintenance. Supporting multiple desktop environments and privacy mechanisms introduces additional compatibility and maintenance requirements.

Financial support helps make this work sustainable.

If you are an individual, organization or company that values privacy, software freedom and independent development, please consider supporting DiscreetFS through a one-time or recurring sponsorship.

### What sponsorship supports

- Core filesystem development.
- Projection algorithms.
- Filesystem reliability and correctness.
- Security research and vulnerability remediation.
- Performance improvements and benchmarks.
- Automated testing and compatibility validation.
- Desktop privacy integrations.
- CLI and TUI development.
- Graphical interface development.
- Linux distribution packaging.
- Evaluation of additional operating systems.
- Documentation and accessibility.
- Long-term maintenance and dependency updates.
- Independent development of free software.

Early sponsorship can help turn this proposal into a reliable, documented and maintained tool.

Recurring sponsorship can provide the stability needed to maintain compatibility, investigate issues and continue development over time.

**If this project addresses a problem you experience, consider helping fund its development.**

Every financial contribution, regardless of its size, helps sustain independent development.

### Other ways to contribute

Financial sponsorship is not the only way to support DiscreetFS.

You can also contribute by:

- Starring the repository.
- Sharing the project with other developers.
- Reporting bugs and compatibility issues.
- Proposing improvements.
- Contributing code and automated tests.
- Improving documentation.
- Testing the software in different environments.
- Researching desktop privacy integrations.
- Contributing distribution packages.

Financial contributions are voluntary.

Access to the software and the freedoms granted by its license do not depend on sponsorship.

## License

DiscreetFS is licensed under the **GNU General Public License, version 3 or later (GPL-3.0-or-later)**.

[![GNU GPLv3](https://www.gnu.org/graphics/gplv3-127x51.png)](https://www.gnu.org/licenses/gpl-3.0.html)

The software may be used, studied, modified and redistributed under the terms of the GNU General Public License.

The software is distributed in the hope that it will be useful, but WITHOUT ANY WARRANTY, without even the implied warranty of MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.

See the [LICENSE](LICENSE) file for the full license terms.

Third-party components remain subject to their respective licenses.
