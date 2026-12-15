# DiscreetFS

**Browse your projects without exposing all of them.**

[![License: GPL-3.0-or-later](https://img.shields.io/badge/License-GPL--3.0--or--later-2563eb?style=flat-square)](LICENSE)
![Platform: Linux](https://img.shields.io/badge/Platform-Linux-475569?style=flat-square&logo=linux)
![Language: Go](https://img.shields.io/badge/Language-Go-00ADD8?style=flat-square&logo=go)
![Filesystem: FUSE](https://img.shields.io/badge/Filesystem-FUSE-475569?style=flat-square)
[![Sponsor on GitHub](https://img.shields.io/badge/Sponsor-GitHub-ea4aaa?style=flat-square&logo=githubsponsors)](https://github.com/sponsors/guesant)
![Made in Brazil](https://img.shields.io/badge/Made_in-Brazil-009440?style=flat-square)

[Documentation](docs/README.md) · [Installation](docs/getting-started/installation.md) ·
[Source code](src/) · [Issues](https://github.com/guesant/discreet-fs/issues) ·
[Roadmap](docs/project/roadmap.md)

DiscreetFS is a libre and open-source virtual filesystem for Linux. It organizes
existing directories into prefix trees so you can open a project during a screen
share without showing every client or workspace. Creating a projection leaves
the source files in place. Use the mounted paths from your file manager,
terminal, or editor.

<img src="docs/assets/branding/discreetfs.png" alt="DiscreetFS mascot, a sloth wearing a fedora and trench coat" width="240">

## Features

- Compact and Expanded projections, available separately or together.
- Read-only or writable access to the same underlying files.
- Command-line and interactive terminal workflows.
- Independent FUSE mounts without a central daemon.

## Example

The Expanded projection replaces the initial list of names with the first level
of a prefix tree.

```text
Projects/             Workspace/
├── Amber/            ├── A/
├── Amble/            ├── C/
├── Cedar/            └── Q/
├── Cinder/
└── Quartz/
```

Inside the mount, Amber opens at `A/M/B/E/R/Amber/`. The Compact projection
uses the Shortest Unique Prefix, so with this same set of names Amber opens at
`A/M/B/E/Amber/`. A combined mount offers both views of the same files.

## Quick start

[Build and install DiscreetFS](docs/getting-started/installation.md) on Linux
with FUSE available. Run these steps in the same terminal.

1. Create two sample project directories and an empty mount point.

   ```bash
   demo=$(mktemp -d)
   mkdir -p "$demo/Projects/Amber" "$demo/Projects/Amble" "$demo/Workspace"
   ```

2. Mount a read-only Compact projection.

   ```bash
   discreetfs mount "$demo/Projects" "$demo/Workspace" \
     --strategy compact --background --read-only
   ```

3. List the mount. The first level contains only `A`, the initial shared by
   Amber and Amble.

   ```bash
   ls "$demo/Workspace"
   ```

4. Unmount the projection when you finish.

   ```bash
   discreetfs unmount "$demo/Workspace"
   ```

Run `discreetfs` by itself in an interactive terminal to open the TUI. The
[quick-start tutorial](docs/getting-started/quick-start.md) also shows how to
preview paths without mounting and how to remove the demo directories.

## Documentation

- **I want to use it**

  [Installation](docs/getting-started/installation.md) · [Quick start](docs/getting-started/quick-start.md) · [Mount management](docs/guides/mounting.md) · [Terminal interface](docs/guides/terminal-interface.md)
- **I want to automate it**

  [Profiles and automation](docs/guides/profiles-and-automation.md) · [Run under systemd](docs/guides/profiles-and-automation.md#supervise-a-mount-with-systemd)
- **I need help**

  [Troubleshoot a mount](docs/guides/mounting.md#refresh-or-recover-a-mount) · [Get support](SUPPORT.md) · [Report a bug](SUPPORT.md#reporting-bugs)
- **I want to understand it**

  [Projection strategies](docs/concepts/projections.md) · [Mount lifecycle](docs/concepts/mount-lifecycle.md)
- **I want technical information**

  [CLI reference](docs/reference/cli.md) · [Configuration](docs/reference/configuration.md) · [Linux and FUSE requirements](docs/getting-started/installation.md#requirements)
- **I want to develop it**

  [Architecture](docs/architecture/README.md) · [Development](docs/development/README.md) · [Testing](docs/development/README.md#test-changes)
- **I want to contribute**

  [Contributing](CONTRIBUTING.md) · [Issues](https://github.com/guesant/discreet-fs/issues) · [Pull requests](https://github.com/guesant/discreet-fs/pulls)
- **I want to evaluate it**

  [Privacy and limitations](docs/concepts/privacy.md) · [Status and roadmap](docs/project/roadmap.md) · [License](LICENSE)
- **I want to report a vulnerability**

  [Security policy and private reporting](SECURITY.md#reporting-a-vulnerability)
- **I want to sponsor the project**

  [Sponsor DiscreetFS on GitHub](https://github.com/sponsors/guesant)

## Project status

The Linux CLI and TUI are available. Desktop Privacy Integration, a graphical
interface, and additional distribution methods are planned. DiscreetFS reduces
accidental visual disclosure. It provides no encryption or additional access
control, and writes through a writable mount affect the originals.

## Community

[Support](SUPPORT.md) covers help and troubleshooting. Use the
[Security policy](SECURITY.md) to report a vulnerability.

## Sponsor

Help sustain independent free software development by
[sponsoring DiscreetFS](https://github.com/sponsors/guesant).

## License

DiscreetFS is licensed under [GPL-3.0-or-later](LICENSE).
