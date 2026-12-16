# DiscreetFS documentation

DiscreetFS organizes existing directories into virtual prefix trees.

## Use DiscreetFS

- [Install DiscreetFS](getting-started/installation.md) and check feature availability for your platform.
- [Try your first projection](getting-started/quick-start.md) with an existing directory or a sample workspace.
- [Manage and troubleshoot mounts](guides/mounting.md), including refresh and recovery.
- [Use the terminal interface](guides/terminal-interface.md) to preview, create, and manage mounts.
- [Reuse profiles and automate mounts](guides/profiles-and-automation.md).

## Understand and evaluate DiscreetFS

- [Projection strategies](concepts/projections.md) explains when to use Compact, Expanded, or both.
- [Mount lifecycle](concepts/mount-lifecycle.md) explains foreground and background processes.
- [Privacy and limitations](concepts/privacy.md) explains what a projection exposes and what writable mounts can change.
- [Project status and roadmap](project/roadmap.md) tracks available workflows and planned work.

## Release security

- [Verify release assets](security/release-verification.md) with signed checksums and attestations.
- [Release supply chain](security/supply-chain.md) describes the process and repository setup.
- [Reproduce Go binaries](security/reproducible-builds.md) with separate clean builds.

## Look up technical details

- [CLI reference](reference/cli.md) covers commands, flags, and output formats.
- [Configuration reference](reference/configuration.md) covers profiles and XDG storage.

## Develop DiscreetFS

- [Architecture](architecture/README.md) explains domain boundaries, application commands and queries, and adapter wiring.
- [Projection algorithm](architecture/projection.md) covers Shortest Unique Prefix, normalization, and collisions.
- [Linux filesystem adapter](architecture/filesystem.md) covers inode identity, cache behavior, and refresh.
- [Proposed Privacy Integration](architecture/privacy-integration.md) describes provider and operation design.
- [Development workflow](development/README.md) covers Lima, builds, testing, and adding use cases.
- [Quality checks and CI](development/checks.md) covers formatting, linting, licensing, and dependency updates.

## Contribute or get help

Use [Contributing](https://github.com/guesant/discreet-fs/blob/main/CONTRIBUTING.md) for project requirements, [Support](https://github.com/guesant/discreet-fs/blob/main/SUPPORT.md)
for help, and the [Security policy](https://github.com/guesant/discreet-fs/blob/main/SECURITY.md) for vulnerability reporting.
