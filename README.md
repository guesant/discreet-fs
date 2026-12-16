<div align="center">

# DiscreetFS

**Browse your projects without exposing all of them.**

[![CI](https://img.shields.io/github/actions/workflow/status/guesant/discreet-fs/ci.yaml?branch=main&style=flat-square&label=CI&labelColor=262431&logo=githubactions&logoColor=white)](https://github.com/guesant/discreet-fs/actions/workflows/ci.yaml)
[![OpenSSF Scorecard](https://api.scorecard.dev/projects/github.com/guesant/discreet-fs/badge)](https://scorecard.dev/viewer/?uri=github.com/guesant/discreet-fs)
[![OpenSSF Best Practices](https://www.bestpractices.dev/projects/18222/badge)](https://www.bestpractices.dev/projects/18222)
[![Renovate](https://img.shields.io/github/actions/workflow/status/guesant/discreet-fs/renovate.yml?branch=main&style=flat-square&label=Renovate&labelColor=262431&logo=renovate&logoColor=white)](https://github.com/guesant/discreet-fs/actions/workflows/renovate.yml)
[![GitHub stars](https://img.shields.io/github/stars/guesant/discreet-fs?style=flat-square&label=Stars&labelColor=262431&logo=github&logoColor=white)](https://github.com/guesant/discreet-fs/stargazers)
[![GitHub forks](https://img.shields.io/github/forks/guesant/discreet-fs?style=flat-square&label=Forks&labelColor=262431&logo=git&logoColor=white)](https://github.com/guesant/discreet-fs/forks)
[![Open issues](https://img.shields.io/github/issues/guesant/discreet-fs?style=flat-square&label=Issues&labelColor=262431&logo=github&logoColor=white)](https://github.com/guesant/discreet-fs/issues)
[![Last Commit](https://img.shields.io/github/last-commit/guesant/discreet-fs/main?style=flat-square&label=Last%20Commit&labelColor=262431&logo=git&logoColor=white)](https://github.com/guesant/discreet-fs/commits/main/)

[![License: GPL-3.0-or-later](https://img.shields.io/badge/License-GPL--3.0--or--later-2563eb?style=flat-square&labelColor=262431&logo=gnu&logoColor=white)](LICENSE)
![Language: Go](https://img.shields.io/badge/Language-Go-00ADD8?style=flat-square&logo=go&labelColor=262431)
[![Sponsor on GitHub](https://img.shields.io/badge/Sponsor-GitHub-ea4aaa?style=flat-square&logo=githubsponsors&labelColor=262431)](https://github.com/sponsors/guesant)
![Made in Brazil](https://img.shields.io/badge/Made_in-Brazil-009440?style=flat-square&labelColor=262431)

[Documentation](docs/README.md) ·
[Installation](docs/getting-started/installation.md) ·
[Source code](src/) ·
[Issues](https://github.com/guesant/discreet-fs/issues) ·
[Roadmap](docs/project/roadmap.md) ·
[Fork it](#raise-your-own-flag)

DiscreetFS is a libre and open-source virtual filesystem. It organizes
existing directories into prefix trees so you can open a project during a screen
share without showing every client or workspace. Creating a projection leaves
the source files in place. Use the mounted paths from your file manager,
terminal, or editor.

<img src="docs/assets/branding/discreetfs.png" alt="DiscreetFS mascot, a sloth wearing a fedora and trench coat" width="240" />

</div>

## Features

- Compact and Expanded projections, available separately or together.
- Read-only or writable access to the same underlying files.
- Command-line and interactive terminal workflows.
- Independent mounts without a central daemon.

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

[Verify the release](docs/security/release-verification.md) and
[install DiscreetFS](docs/getting-started/installation.md), then preview a
directory you want to organize.

```bash
discreetfs tree "path/to/Projects" --strategy both
```

Replace `path/to/Projects` with an existing directory on your system.
Open the TUI from an interactive terminal.

```bash
discreetfs
```

The [quick-start tutorial](docs/getting-started/quick-start.md) walks through
previewing, resolving paths, and mounting on a supported system.

## Documentation

- **I want to use it**

  [Installation](docs/getting-started/installation.md) ·
  [Quick start](docs/getting-started/quick-start.md) ·
  [Mount management](docs/guides/mounting.md) ·
  [Terminal interface](docs/guides/terminal-interface.md)

- **I want to automate it**

  [Profiles and automation](docs/guides/profiles-and-automation.md) ·
  [Run under systemd](docs/guides/profiles-and-automation.md#supervise-a-mount-with-systemd)

- **I need help**

  [Troubleshoot a mount](docs/guides/mounting.md#refresh-or-recover-a-mount) ·
  [Get support](SUPPORT.md) ·
  [Report a bug](SUPPORT.md#reporting-bugs)

- **I want to understand it**

  [Projection strategies](docs/concepts/projections.md) ·
  [Mount lifecycle](docs/concepts/mount-lifecycle.md)

- **I want technical information**

  [CLI reference](docs/reference/cli.md) ·
  [Configuration](docs/reference/configuration.md) ·
  [Platform support](docs/getting-started/installation.md#platform-support)

- **I want to develop it**

  [Architecture](docs/architecture/README.md) ·
  [Development](docs/development/README.md) ·
  [Testing](docs/development/README.md#test-changes)

- **I want to contribute**

  [Contributing](CONTRIBUTING.md) ·
  [Issues](https://github.com/guesant/discreet-fs/issues) ·
  [Pull requests](https://github.com/guesant/discreet-fs/pulls)

- **I want to fork it**

  [Raise your own flag](#raise-your-own-flag) ·
  [Create a fork](https://github.com/guesant/discreet-fs/fork) ·
  [Explore forks](https://github.com/guesant/discreet-fs/forks) ·
  [Source code](src/) ·
  [License](LICENSE)

- **I want to evaluate it**

  [Privacy and limitations](docs/concepts/privacy.md) ·
  [Status and roadmap](docs/project/roadmap.md) ·
  [License](LICENSE)

- **I want to report a vulnerability**

  [Security policy and private reporting](SECURITY.md#reporting-a-vulnerability)

- **I want to sponsor the project**

  [Sponsor DiscreetFS on GitHub](https://github.com/sponsors/guesant)

## Project status

The CLI and TUI are available on Linux, macOS, and Windows. Mounting is
available on Linux today. macOS and Windows provide preview builds, with
mount support planned. See the [roadmap](docs/project/roadmap.md) for project
status.

DiscreetFS reduces accidental visual disclosure. It provides no encryption
or additional access control, and writes through a writable mount affect
the originals.

## Community

Independent software grows through experimentation, collaboration,
knowledge sharing, and different perspectives.

Contributions of all kinds are welcome, including bug reports,
documentation, translations, accessibility improvements, feature proposals,
and code.

See [Contributing](CONTRIBUTING.md) to get involved.
[Support](SUPPORT.md) covers help and troubleshooting.
Use the [Security policy](SECURITY.md) to report a vulnerability.

## Raise your own flag

<div align="center">

**Free software. Independent minds.**

<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/raise-your-own-flag.svg" alt="Raise your own flag" width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/fork-the-source.svg" alt="Fork the source" width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/fork-this.svg" alt="Fork this" width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/proudly-forkable.svg" alt="Proudly forkable" width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/chart-your-own-course.svg" alt="Chart your own course" width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/captain-discreet.svg" alt="Make it your own" width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/fork-hack-repeat.svg" alt="Fork. Hack. Repeat." width="48%" />
</a>
<a href="https://github.com/guesant/discreet-fs/fork">
  <img src="docs/assets/fork-culture/free-to-diverge.svg" alt="Free to diverge" width="48%" />
</a>

</div>

DiscreetFS embraces the spirit of free software, hacker culture,
independent development, and permissionless innovation.

Fork it. Hack it. Study it. Adapt it. Share it.

Build something new, experiment with unconventional ideas, remove features
you dislike, add features you need, or take the project in an entirely
different direction.

Personal modifications, experimental forks, community-maintained versions,
independent derivatives, and even competing implementations are welcome.

A fork does not have to lead to a pull request. Contributions to the original
project are appreciated, but contributing your changes upstream is not
a requirement.

You do not need the maintainer's approval to exercise the freedoms granted
by the GPL. You are free to run, study, modify, and redistribute the software,
including for commercial purposes, subject to the terms of the license.

Software freedom includes the freedom to disagree, experiment, diverge,
and build independently.

<div align="center">

**You don't have to sail under our flag.**

**Raise your own.**

[Create a fork](https://github.com/guesant/discreet-fs/fork) ·
[Explore forks](https://github.com/guesant/discreet-fs/forks) ·
[Explore the source](src/) ·
[Read the license](LICENSE)

</div>

## Sponsor

Help sustain independent free software development by
[sponsoring DiscreetFS](https://github.com/sponsors/guesant).

Sponsorship supports the development and maintenance of free software.
It does not grant exclusive control over the project or restrict the
freedoms of its users.

## License

DiscreetFS is licensed under [GPL-3.0-or-later](LICENSE).

You are free to use, study, modify, and redistribute the software under
the terms of that license.
