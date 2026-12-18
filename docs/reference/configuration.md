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

## Multiple sources

Import a profile with `discreetfs profile import FILE`. For example:

```json
{
  "name": "work",
  "config": {
    "target": "/home/me/Workspace",
    "projection": {"strategy": "both"},
    "sources": [
      {"path": "/home/me/repos", "selector": "children"},
      {
        "path": "/mnt/team",
        "selector": "glob",
        "pattern": "**/app-*",
        "include": ["active/**"],
        "exclude": ["**/app-archive"],
        "aliases": {"active/app-web": "TeamWeb"},
        "optional": true
      },
      {
        "path": "/home/me/notes",
        "selector": "directory",
        "aliases": {".": "Notes"}
      }
    ]
  }
}
```

Use `source` for a legacy single-root profile or `sources` for a list
of absolute paths. `children` selects immediate subdirectories, `directory`
selects the configured directory, and `glob` matches descendant directory
paths. Use slash-separated patterns. A whole `**` segment spans zero or
more levels. A single `*`, `?`, or character class matches within one
segment. Discovery skips symbolic links below each configured root.

Includes and excludes match paths relative to each source. With no
includes, every selector match is eligible. Excludes take precedence.
Use `.` to match the configured directory with the `directory` selector.
Filters select entire projects. Files and directories inside a projected
project remain accessible through its virtual entry.

Aliases match exact relative paths. The alias supplies both the projected
directory name and the name used to calculate its virtual prefix.
Different projects with the same resulting name cause a collision. Set an
alias on one of the projects to resolve it.

A missing optional source is skipped. Mounted profiles with multiple sources
refresh approximately every two seconds and on `reload`. A failed refresh
keeps the last valid projection and appears in `inspect`.

Preview and validate the configuration before mounting. The discovery and
path commands show how real projects map to the virtual paths.

```bash
discreetfs tree --profile work
discreetfs validate --profile work
discreetfs discover --profile work
discreetfs resolve --profile work VIRTUAL_PATH
discreetfs find --profile work ABSOLUTE_PROJECT_PATH
discreetfs mount --profile work --foreground
```

In the TUI, select the profile and press Enter to preview or m to mount.
