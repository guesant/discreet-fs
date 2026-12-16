# Develop DiscreetFS

The repository uses a Debian 13 x86-64 Lima guest to keep local development
and CI aligned. The Linux host needs Lima 2.3 and QEMU. Lima uses the Debian
Generic image to share the checkout with the guest over 9p.

The first start creates a new `discreetfs-dev-debian13` instance. Existing Ubuntu
instances and their disks are kept for rollback.

Run these commands from the checkout on the host.

```bash
./host.sh start
./tasks.sh build
./tasks.sh run --help
./tasks.sh test
```

The guest installs missing pinned tools automatically on start, restart, and
before running commands or opening a shell. To prepare the tools explicitly,
run the following.

```bash
./host.sh setup
```

`run` builds the executable before launching it and forwards arguments to DiscreetFS.

Open an interactive Fish shell in the shared checkout from the host.

```bash
./host.sh shell
```

Inside Fish, run development tools directly. Mise updates the tool
environment as you move between directories. Run `host.sh` outside
the VM. Inside the VM it exits with an error and status 1.

```bash
go version
go test ./...
golangci-lint run
moon run discreetfs:verify
```

Run a single Bash command from the host or from Fish inside the VM.

```bash
./tasks.sh exec 'go version && golangci-lint version'
```

Restart the VM, follow its logs, or stop it when you finish.

```bash
./host.sh restart
./host.sh logs --follow
./host.sh stop
```

The [Lima template](https://github.com/guesant/discreet-fs/blob/main/.config/lima/debian.yaml) provisions system
dependencies, including Fish, and installs Mise and Moon using the version
and digest pins in `.config/lima/toolchain.env`. The [Mise configuration](https://github.com/guesant/discreet-fs/blob/main/.config/mise/config.toml)
and [lockfile](https://github.com/guesant/discreet-fs/blob/main/.config/mise/mise.lock) pin the remaining tools. Moon reads
the [workspace](https://github.com/guesant/discreet-fs/blob/main/.config/moon/workspace.hcl) and task files under
`.config/moon/`. Build output is `.build/discreetfs`.

The root [go.work](https://github.com/guesant/discreet-fs/blob/main/go.work) includes the repository module. Go commands
run from the checkout automatically use this workspace.

## Find and change the implementation

Start at [the executable](https://github.com/guesant/discreet-fs/tree/main/src/cmd/discreetfs) and
[bootstrap wiring](https://github.com/guesant/discreet-fs/tree/main/src/internal/bootstrap) to trace CLI, TUI, and worker
startup. [Architecture](../architecture/README.md) maps the domain, handlers,
ports, and adapters. Quality and formatting tools live under
[.tools](https://github.com/guesant/discreet-fs/tree/main/.tools) and [.config](https://github.com/guesant/discreet-fs/tree/main/.config).

Use the projection preview query as a small example of a use case. Define
the interface consumed by the CLI or TUI in the inbound ports, put the handler
under queries for reads or commands for state changes, and wire it in
bootstrap. Keep pure rules in the domain. For an external resource, define
a capability in the outbound ports and implement it in the matching adapter.
Register CLI commands in the root and keep arguments, flags, and output near
the command. Keep TUI input handling and rendering with the relevant workflow.
Return meaningful diagnostics without including raw paths or errors that
could disclose them.

## Test changes

Run the Go suite, including tests for the repository's `gostyle` formatter.

```bash
./tasks.sh test
```

Build and run the [quick-start walkthrough](../getting-started/quick-start.md)
in the Lima guest to exercise actual FUSE mounting. Use isolated directories for
filesystem tests and isolated configuration for profile tests. For changes
involving both projections, exercise writes and reads through each path and
check the original files. Include mount cleanup when testing failures.

Broader automated tests for projection logic, mount lifecycle, concurrent
access, cache behavior, provider operations, UI workflows, compatibility,
and performance are tracked in the [roadmap](../project/roadmap.md). For
pre-review checks, see [Quality checks and CI](checks.md).

## Maintain the documentation

Keep the root README a landing page. Put details in a canonical topic under
`docs/` and guide readers there from the index or a related page. Update the
relevant topic alongside behavior changes. Verify commands and links, label
proposals explicitly, and consolidate overlapping material before creating a
new page. Put Bash and shell commands in fenced Bash code blocks on their own
lines. Use Mermaid for technical diagrams and plain text for directory trees. Follow the repository's [contribution requirements](https://github.com/guesant/discreet-fs/blob/main/CONTRIBUTING.md)
and [REUSE metadata](https://github.com/guesant/discreet-fs/blob/main/REUSE.toml).
