# Proposed Privacy Integration

Privacy Integration is a proposal for optional desktop integrations that
reduce source or mount path exposure in selected components.
The current CLI and TUI have no provider operations. The public
[privacy limitations](../concepts/privacy.md) apply to current mounts.

## Provider boundaries

An independent application module would expose queries for provider detection,
capability inspection, directory audits, and change previews. Commands would
apply exclusions, clean matching records, and restore reversible settings.
Provider-specific adapters would implement only the operations their desktop
component supports. Detection would check installed or reachable components
because tools from several environments can coexist.

The following candidates illustrate provider operations on Linux.

| Proposed provider | Candidate capability |
| --- | --- |
| KDE Baloo and GNOME LocalSearch | Search index exclusions. |
| KDE Activity Manager and KRecentDocument | Selective activity or recent-document cleanup. |
| GTK RecentManager | Selective recent-file cleanup. |
| zoxide | Directory exclusion or history cleanup where supported. |
| Desktop thumbnail providers | Selective thumbnail cleanup. |

Other candidates include file manager and file dialog histories, bookmarks,
shell histories, and editor or IDE histories. Provider support depends on
available interfaces and compatibility testing. Fyne and D-Bus integrations
are design candidates for future UI or provider work.

## Operations and lifecycle

```mermaid
flowchart TD
    Detect["Detect providers and capabilities"] --> Audit["Audit selected paths"]
    Audit --> Plan["Preview exclusions or cleanup"]
    Plan --> Confirm{"Explicit authorization to apply?"}
    Confirm -->|No| Report["Return plan only"]
    Confirm -->|Yes| Apply["Apply supported changes"]
    Apply --> Verify["Verify and report success, partial failure, or unsupported operation"]
```

The design treats source and target separately. A user could exclude the source
from a selected index while keeping ordinary desktop behavior at the projected
mount. Provider selection would be explicit and actions directory-scoped.
Audits and dry runs leave settings and histories alone. Applying an exclusion
and removing existing records are separate actions. Restore would cover
configuration changes managed by DiscreetFS while respecting subsequent
external changes. Deleted history could not be recovered through restore.

A preparation workflow could create a dedicated source directory with selected
permissions, inspect providers, and suggest exclusions or markers. Mount-time
integration would require explicit requests for source or target indexing
exclusions, history exclusions, or cleanup. Changes could persist beyond
unmount. The design calls for local execution, least privilege, and no
continuous cleanup by default.

Candidate operation names include `detect`, `audit`, `exclude` with a
dry-run switch, `cleanup` with provider selection, `restore`, and
`prepare`. These names describe a proposed interface. TUI and GUI workflows
could expose the same capabilities and show what each provider supports before
any change. For NixOS or Home Manager, offer declarative snippets or
recommendations when an external tool owns the configuration.
