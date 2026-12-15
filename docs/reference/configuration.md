# Configuration and profiles

A mount profile stores a name and a configuration with absolute source and
target paths, projection options, and read-only status. The execution mode
is selected on each mount. Saving checks the profile name and projection
options. Mounting performs path and projection validation.

Names have 1–64 ASCII letters, digits, hyphens, or underscores and start with
a letter or digit. Profiles are stored as `NAME.json` under
`$XDG_CONFIG_HOME/discreetfs/profiles/`. Saving an existing name replaces it
via a temporary file and rename. The adapter creates new profile directories
with mode `0700` and new profile files with mode `0600`. Profiles contain
real paths, so review them before sharing output or backups.

The [XDG path resolver](https://github.com/guesant/discreet-fs/blob/main/src/internal/adapters/outbound/config/xdg.go)
uses an absolute XDG base directory when set and appends `discreetfs`.

| Variable | Fallback base if unset or relative | Use |
| --- | --- | --- |
| `XDG_CONFIG_HOME` | `~/.config` | Saved profiles. |
| `XDG_STATE_HOME` | `~/.local/state` | Resolved location. |
| `XDG_CACHE_HOME` | `~/.cache` | Resolved location. |
| `XDG_RUNTIME_DIR` | Unavailable | Resolved location when absolute. |

Path resolution creates no directories. The profile store uses the configuration
location. The Linux backend uses the system mount table for mount discovery.

See [Profiles and automation](../guides/profiles-and-automation.md) for examples.
