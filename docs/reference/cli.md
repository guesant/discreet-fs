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

## Open, diagnose, and share output

Use `discreetfs open TARGET` on Linux to open a connected DiscreetFS
mount in the desktop file manager. This requires a graphical session and
`xdg-open` from the desktop environment.

Run `discreetfs doctor [TARGET] [--json]` to check the platform, shells,
desktop session and tools, available service and package managers, profile
storage, FUSE and managed mounts. With a target, Doctor also checks for
processes using that mount. Failed checks return status 1. Preview builds
skip mount checks.

Use `discreetfs audit --profile NAME` or
`discreetfs audit --source SOURCE --target TARGET [--read-only]` to check
directory permissions and look for unresolved symbolic links and links
pointing outside the source. Each source scan visits up to 10,000 entries
and skips traversal through links. Add `--json` for structured output.

On Linux, `discreetfs usage TARGET` reports process IDs when visible.
Close files and applications using the mount, then run
`discreetfs unmount TARGET`. Process visibility can be partial and usage
may change after the scan. The kernel can refuse a busy unmount.

`discreetfs recover TARGET` previews cleanup for a disconnected mount or
invalid mounted configuration. Add `--apply` to perform a normal unmount.
To start a background mount after cleanup, add `--profile NAME` with a
saved profile for the same target. A remount failure leaves the target
unmounted.

```bash
discreetfs diagnostics preview
discreetfs diagnostics bundle --output diagnostics.json
discreetfs diagnostics issue --output issue.md
discreetfs setup-dependencies
```

Preview and bundle produce the same redacted JSON format. Add `--target`
or `--profile` to include specific checks. Output files are created with
owner-only permissions on Unix and require an unused filename. Review
the issue draft and fill in reproduction details before posting it.
The dependency assistant prints commands for detected package managers.

Add `--redact` when sharing command output. This replaces paths, directory
names, projected prefixes, and profile names with `[redacted]`. JSON
output retains the same structure. The option affects DiscreetFS output.
The desktop file manager displays the actual mount.

## Profile transfers and automatic completion

```bash
discreetfs profile duplicate FROM TO
discreetfs profile export NAME --output FILE
discreetfs profile import FILE --name NAME --source SOURCE --target TARGET
discreetfs completion install SHELL
```

Export writes to stdout by default. Import accepts `-` for stdin and each
override is optional. Import, duplication, and file export require an
unused destination. Redacted exports are for sharing and cannot be
imported.

Install completion for `bash`, `zsh`, `fish`, or `powershell` and open a
new shell. The installer manages its own block in the user's shell
configuration. PowerShell must be available on PATH to resolve its
profile. For manual installation, use `discreetfs completion SHELL --help`.

## Quick operations and offline help

| Command | Behavior |
| --- | --- |
| `discreetfs open TARGET` | Open an active mount in the default file manager. |
| `discreetfs open-terminal TARGET` | Open a graphical terminal in an active Linux mount. |
| `discreetfs mount SOURCE TARGET --safe` | Mount read-only in the foreground at an existing empty target. |
| `discreetfs mount SOURCE --temporary --safe` | Create a private mount point for a temporary read-only session. |
| `discreetfs mount-all [NAME...]` | Start the selected profiles in the background, or all saved profiles when names are omitted. |
| `discreetfs suggest-mount [NAME]` | Suggest an unused path to create. Use `--source SOURCE` to avoid overlap. |
| `discreetfs profile rename FROM TO` | Preserve the saved configuration under a new, unused name. |
| `discreetfs errors [CODE]` | List error codes or look up recovery steps offline. |
| `discreetfs manual` | Print the bundled roff manual. |

`--temporary` also supports `--profile NAME` and uses its source and
projection settings with a fresh target. The command removes the target after
a normal stop or failed mount. Set `TMPDIR` to choose a separate temporary
parent if the default overlaps the source. Add `--safe` to force read-only access. Press
Ctrl+C to stop a foreground mount. Mounting and validation reject a target
that is already mounted, contains another mount, or is occupied.

`mount-all` continues after individual failures and exits nonzero if any
profile fails. Successful mounts stay active. Add `--read-only` to force
read-only access for every profile. A profile assigned to an installed systemd
user service can be renamed after the service is removed.

On Linux, `open-terminal` uses `xdg-terminal-exec` when available and can
fall back to other graphical terminals.
[Default-terminal launcher options](https://github.com/Vladimir-csp/xdg-terminal-exec/blob/master/xdg-terminal-exec.1.scd)

### Translate and copy paths

```bash
discreetfs translate to-virtual --profile work ORIGINAL_PATH --absolute
discreetfs translate to-original --profile work VIRTUAL_PATH
discreetfs copy-path --profile work ORIGINAL_PATH --index 1
```

Use `translate to-virtual SOURCE ORIGINAL_PATH` for relative virtual paths
without a profile. To obtain absolute paths or copy one, provide `--profile`
or `--target`. A profile lets `to-original` accept a relative virtual path or
an absolute path under its saved mount point. Clipboard commands use a local
helper such as `wl-copy` on Wayland or `xclip` on X11. The index is required
when a path appears in multiple projections.

Use `--redact` to hide identifying values in output. Successful path
translation emits placeholders in this mode. Clipboard copy requires access
to the actual path.

### Read the manual

Use `man discreetfs` after installing a Linux package or
`man -l ./discreetfs.1` from an extracted Linux archive. The executable
includes the same manual for offline use with `discreetfs manual | man -l -`.


## Linux native integrations

Use desktop generate ENTRY to print configuration. Use desktop install ENTRY,
desktop status ENTRY, and desktop remove ENTRY to manage launcher, icon,
shortcut, dolphin, thunar, nemo, nautilus, and autostart. A shortcut takes a
profile or target option. Desktop settings accepts startup or search.

Use systemd generate PROFILE, systemd install PROFILE, systemd status PROFILE,
and systemd logs PROFILE to generate, register, inspect, or read the journal
for a user mount service. Use systemd enable, disable, start, stop, restart,
and remove with the profile name. Generate and install accept the
restart-policy option with no or on-failure.

Add the apply flag to consent to a change or launch a settings panel. See
[Linux desktop integrations](../guides/native-integrations.md) for examples.

### Privacy providers

| Command | Behavior |
| --- | --- |
| `discreetfs privacy applications` | List relevant executables found on PATH. |
| `discreetfs privacy detect` | List providers and their supported operations. |
| `discreetfs privacy coverage [--json]` | Report local capabilities and environment-specific recommendations. |
| `discreetfs privacy audit SOURCE` | Inspect a source path and known exposure surfaces. |
| `discreetfs privacy status PROVIDER SOURCE` | Check the provider's preventive exclusion. |
| `discreetfs privacy exclude PROVIDER SOURCE` | Preview a preventive exclusion. Add `--apply` where supported. |
| `discreetfs privacy restore PROVIDER SOURCE` | Preview removal of a managed exclusion. Add `--apply` where supported. |
| `discreetfs privacy cleanup PROVIDER PATH` | Preview matching history references. Add `--confirm CODE` to apply a reviewed selection where supported. |
| `discreetfs privacy prepare SOURCE` | Preview source creation and exclusions selected with repeatable `--provider` flags. Add `--apply` to perform the preparation. |
| `discreetfs privacy template MODE SOURCE TARGET` | Print a profile for `readonly` or `writable` use. |
| `discreetfs privacy demo` | Create a private, fictional workspace. |
| `discreetfs privacy tutorial` | Walk through the workflow with a fictional workspace. |

See [Linux desktop integrations](../guides/native-integrations.md) for the
supported versions, available operations and examples per provider.
