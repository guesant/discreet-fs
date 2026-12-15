# DiscreetFS architecture

DiscreetFS uses Hexagonal Architecture, also called Ports and Adapters. The
Go executable contains the CLI, TUI, and application core. A background
mount runs the same executable in an independent worker process.

```mermaid
flowchart TD
    Bootstrap["Bootstrap"] --> UI["CLI and TUI adapters"]
    Bootstrap --> App["Application handlers"]
    Bootstrap --> Adapters["Outbound adapters"]
    UI --> Inbound["Inbound ports"]
    App -. implements .-> Inbound
    App --> Domain["Domain"]
    App --> Outbound["Outbound ports"]
    Inbound --> Domain
    Outbound --> Domain
    Adapters -. implement .-> Outbound
    Adapters --> Domain
```

Arrows show dependencies and interface implementation. [Bootstrap](https://github.com/guesant/discreet-fs/tree/main/src/internal/bootstrap)
composes concrete handlers and adapters for the CLI and worker. The TUI uses
the same filesystem use cases as the CLI. The application depends on
[port contracts](https://github.com/guesant/discreet-fs/tree/main/src/internal/application/ports) for I/O. The
[domain](https://github.com/guesant/discreet-fs/tree/main/src/internal/domain) contains projection options, trees, tries,
mount configuration, and profile naming rules. It is independent of FUSE,
process launching, local configuration files, and UI packages.

## Commands and queries

The repository uses CQRS to organize application operations by intent. It uses
direct handler calls and explicit constructor wiring.

- [Commands](https://github.com/guesant/discreet-fs/tree/main/src/internal/application/commands) start and serve mounts,
  reload projections, unmount, and change stored profiles.
- [Queries](https://github.com/guesant/discreet-fs/tree/main/src/internal/application/queries) preview and resolve
  projections, validate mount inputs, read active mount metadata, and read
  profiles. They may inspect local state without creating a mount or profile.

## System boundaries

| Adapter | Responsibility |
| --- | --- |
| [Filesystem](https://github.com/guesant/discreet-fs/tree/main/src/internal/adapters/outbound/filesystem) | Discover real child directories and canonicalize and validate mount paths. |
| [Mount backend](filesystem.md) | Publish a projection and serve filesystem requests. The current Linux backend uses Go-FUSE. |
| [Process](https://github.com/guesant/discreet-fs/tree/main/src/internal/adapters/outbound/process) | Launch an independent worker and confirm readiness. |
| [Mount information](https://github.com/guesant/discreet-fs/tree/main/src/internal/adapters/outbound/mountinfo) | Read the Linux mount table, inspect mount metadata, request refresh, and invoke native unmounting. |
| [Configuration](../reference/configuration.md) | Resolve XDG directories and persist local profiles. |

Cobra and pflag define the command interface. The TUI uses Bubble Tea, Bubbles,
and Lip Gloss. On Linux, the mount backend uses Go-FUSE for filesystem
integration, fsnotify for source changes, and system interfaces for mount
discovery. The
[dependency manifest](https://github.com/guesant/discreet-fs/blob/main/go.mod) is the source for the current stack.
The [Privacy Integration design](privacy-integration.md) describes a proposed
extension with its own application and provider boundaries.
