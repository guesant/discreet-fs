# CLI reference

With no arguments, DiscreetFS opens the
[terminal interface](../guides/terminal-interface.md) when input and output
are interactive terminals.

```bash
discreetfs
```

Run either help form for command-specific help. Replace `COMMAND` with a
subcommand name.

```bash
discreetfs COMMAND --help
discreetfs help COMMAND
```

To print a greeting, run the following.

```bash
discreetfs hello
```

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

Add `--json` to any of the following commands for JSON output.

- Immediate eligible directory names, one per line.
  JSON output is an array of strings.

  ```bash
  discreetfs discover SOURCE
  ```

- Virtual directory tree. JSON output has a root node with
  `name` and optional `source` and `children` fields.

  ```bash
  discreetfs tree SOURCE
  ```

- Relative projected paths for the exact original name, one per line.
  JSON output is an array of strings.

  ```bash
  discreetfs paths SOURCE DIRECTORY
  ```

- Absolute source path for a path relative to the projection root. JSON output is a string.

  ```bash
  discreetfs resolve SOURCE VIRTUAL_PATH
  ```

`tree`, `paths`, and `resolve` accept projection options. With `both`,
include the corresponding root name at the start of the virtual path for
`resolve`. The path must reach a terminal directory. Resolution maps a path
lexically and can return a descendant path that does not exist. Use JSON for
parsing names with control characters, which text output escapes.

## Mount and manage projections

These commands are available on Linux. The macOS and Windows previews
provide discovery, projection previews, path resolution, and profile commands.

- Mount with projection options and optional `--read-only`. Writable by default.

  ```bash
  discreetfs mount SOURCE TARGET --foreground
  ```

- Use saved paths and options. Omit positional arguments, projection overrides, and `--read-only`.

  ```bash
  discreetfs mount --profile NAME --foreground
  ```

- Check paths and build the projection without mounting. Accepts
  projection options and `--read-only`. Prints JSON with `source`, `target`,
  `projection`, and `readOnly`.

  ```bash
  discreetfs validate SOURCE TARGET
  ```

- List managed mounts by target. Text shows target, access mode, and state.

  ```bash
  discreetfs list
  discreetfs list --json
  ```

- Show target, mount ID, access mode, state, and available configuration and refresh status.

  ```bash
  discreetfs inspect TARGET
  discreetfs inspect TARGET --json
  ```

- Request an immediate refresh of a managed projection.

  ```bash
  discreetfs reload TARGET
  ```

- Unmount the specified managed filesystem.

  ```bash
  discreetfs unmount TARGET
  ```

- Attempt to unmount every managed projection in the current mount table.

  ```bash
  discreetfs unmount --all
  ```

For either mount form, replace `--foreground` with `--background` to run
in the background. A mode is required. A successful mount prints
`Mount ready`. With `--json`, the list command returns an array of mount
objects and the inspect command returns one object. Fields are `id`, `target`,
`readOnly`, and `state` (`mounted` or `disconnected`), plus optional
`config` and `projectionStale`. The configuration may include the execution
`mode`. On Linux, a native alternative for a confirmed mount point is

```bash
fusermount3 -u TARGET
```

See [Mount management](../guides/mounting.md) for source and target requirements
and recovery steps.

## Profiles and shell completion

- Save or replace a profile. Accepts projection options and `--read-only`.

  ```bash
  discreetfs profile save NAME SOURCE TARGET
  ```

- List profile names as lines or a JSON array.

  ```bash
  discreetfs profile list
  discreetfs profile list --json
  ```

- Show a saved profile as JSON.

  ```bash
  discreetfs profile show NAME
  ```

- Delete a saved profile.

  ```bash
  discreetfs profile delete NAME
  ```

- Generate shell completion or display shell-specific setup help. Replace
  `SHELL` with `bash`, `zsh`, `fish`, or `powershell`.

  ```bash
  discreetfs completion SHELL
  discreetfs completion SHELL --help
  ```

See [Configuration](configuration.md) for profile validation and storage.
