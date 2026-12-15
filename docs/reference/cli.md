# CLI reference

Prefix each command below with `discreetfs`. With no arguments, the executable
opens the [terminal interface](../guides/terminal-interface.md) when both input
and output are interactive terminals. Use `--help` or `help COMMAND` for
command-specific help. `hello` prints a greeting.

Results go to stdout and diagnostics go to stderr. Success returns `0`.
Invalid invocations classified as usage errors return `2`, including unknown
commands and missing required arguments. Operational failures return `1`.

## Projection options

| Option | Values and defaults |
| --- | --- |
| `--strategy` | `compact` (default), `expanded`, or `both`. |
| `--compact-name NAME` | Combined projection only. Defaults to `Compact`. |
| `--expanded-name NAME` | Combined projection only. Defaults to `Expanded`. |

Explicit name arguments must be nonempty and the two root names must be
distinct. Each must be a valid UTF-8 directory component of at most 255 bytes
and cannot contain slash or NUL or equal `.` or `..`. See
[Projection strategies](../concepts/projections.md) for path examples.

## Preview and resolve projections

| Command | Result | JSON with `--json` |
| --- | --- | --- |
| `discover SOURCE` | Immediate eligible directory names, one per line. | Array of strings. |
| `tree SOURCE` | Virtual directory tree. | Root node with `name` and optional `source` and `children` fields. |
| `paths SOURCE DIRECTORY` | Relative projected paths for the exact original name, one per line. | Array of strings. |
| `resolve SOURCE VIRTUAL_PATH` | Absolute source path for a path relative to the projection root. | JSON string. |

`tree`, `paths`, and `resolve` accept projection options. With `both`,
include the corresponding root name at the start of the virtual path for
`resolve`. The path must reach a terminal directory. Resolution maps a path
lexically and can return a descendant path that does not exist. Use JSON for
parsing names with control characters, which text output escapes.

## Mount and manage projections

These commands are available on Linux. The macOS and Windows previews
provide discovery, projection previews, path resolution, and profile commands.

| Command | Behavior |
| --- | --- |
| `mount SOURCE TARGET` | Mount with projection options and optional `--read-only`. Writable by default. |
| `mount --profile NAME` | Use saved paths and options. Omit positional arguments, projection overrides, and `--read-only`. |
| `validate SOURCE TARGET` | Check paths and build the projection without mounting. Accepts projection options and `--read-only`. Prints JSON with `source`, `target`, `projection`, and `readOnly`. |
| `list [--json]` | List managed mounts by target. Text shows target, access mode, and state. |
| `inspect TARGET [--json]` | Show target, mount ID, access mode, state, and available configuration and refresh status. |
| `reload TARGET` | Request an immediate refresh of a managed projection. |
| `unmount TARGET` | Unmount the specified managed filesystem. |
| `unmount --all` | Attempt to unmount every managed projection in the current mount table. |

For either `mount` form, select exactly one of `--foreground` or
`--background`. Those flags have no default mode. A successful mount prints
`Mount ready`. `list --json` returns an array of mount
objects, and `inspect --json` returns one object. Fields are `id`, `target`,
`readOnly`, and `state` (`mounted` or `disconnected`), plus optional
`config` and `projectionStale`. The configuration may include the execution
`mode`. On Linux, a native alternative for a confirmed mount point is
`fusermount3 -u TARGET`.

See [Mount management](../guides/mounting.md) for source and target requirements
and recovery steps.

## Profiles and shell completion

- `profile save NAME SOURCE TARGET` saves or replaces a profile. Accepts
  projection options and `--read-only`.
- `profile list [--json]` lists names as lines or a JSON array.
- `profile show NAME` prints the saved profile as JSON.
- `profile delete NAME` removes a saved profile.
- `completion SHELL` generates a script for `bash`, `zsh`, `fish`, or
  `powershell`. See `completion SHELL --help` for shell-specific options and
  loading instructions.

See [Configuration](configuration.md) for profile validation and storage.
