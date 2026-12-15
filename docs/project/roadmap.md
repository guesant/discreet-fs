# Project status and roadmap

DiscreetFS currently provides Linux CLI and TUI workflows for projecting
directories and managing independent FUSE mounts. The repository's documented
distribution path is [a source build](../getting-started/installation.md).

## Available

- Directory discovery, Compact and Expanded projections, combined mounts,
  custom projection root names, previews, validation, and path mapping.
- Writable and read-only FUSE mounts, explicit foreground and background
  execution, readiness checks, Linux mount discovery, native unmounting, and
  automatic or explicit refresh.
- CLI profiles, JSON output, shell completion, and foreground operation under
  an external supervisor. The TUI supports directory selection, previews,
  mount review, and management of active mounts.

The combined FUSE implementation has cache and inode handling for aliases.
Broad compatibility and filesystem correctness still need automated validation.
See [FUSE adapter behavior](../architecture/filesystem.md).

## Planned work

| Area | Work under consideration |
| --- | --- |
| Filesystem and lifecycle | Extend tests for Unicode and path collisions, permissions, links, inode identity, external changes, reconnect and failure handling, and concurrent access across projections. |
| CLI and TUI | Improve workflow coverage, add interactive provider inspection and a privacy configuration assistant as the provider architecture becomes available. |
| Privacy Integration | Design detection, audit, previews, exclusions, selective history and thumbnail cleanup, restoration, source preparation, declarative setup, and desktop adapters. See the [provider proposal](../architecture/privacy-integration.md). |
| Graphical interface | Evaluate Fyne for a separately distributed GUI with directory selection, previews, mount and profile management, privacy management, notifications, and optional tray integration. |
| Distribution and platforms | Evaluate Nix packaging, Home Manager integration, distribution packages, automated releases, and additional operating systems. |
| Quality and security | Expand unit, use-case, filesystem and provider integration, and CLI/TUI end-to-end tests. Measure metadata and concurrent access performance. Validate behavior with desktop environments, file managers, and editors, and continue security review and documentation maintenance. |

Desktop Privacy Integration and the GUI are design-stage work. Additional
operating systems and package formats are outside the current documented support.

## Design priorities

Keep source layout intact when creating projections and reveal directory names
gradually. Make mount execution and consequential changes explicit. Preserve
interoperability with ordinary filesystem tools and keep operation local
without a central daemon or mandatory external service. Use explicit adapter
boundaries and local configuration to keep platform integrations optional.
Minimize sensitive data in diagnostics, favor reversible provider settings, and
preserve user control and the freedoms of the project's license.
