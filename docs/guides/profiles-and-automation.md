# Reuse profiles and automate mounts

Save a profile when you want to reuse the same source, target, projection, and
access mode. Profiles are available in the macOS and Windows previews. The
mount and systemd examples below apply to Linux. Choose foreground or
background at each mount request.

1. Save a read-only profile for both projection strategies.

   ```bash
   discreetfs profile save presentation ~/Projects ~/Workspace \
     --strategy both --read-only
   ```

2. List saved profiles and inspect the settings for `presentation`.

   ```bash
   discreetfs profile list
   discreetfs profile show presentation
   ```

3. With the source and empty target in place, mount from the profile.

   ```bash
   discreetfs mount --profile presentation --background
   ```

4. Unmount the projection when you finish. The profile is available for your next mount.

   ```bash
   discreetfs unmount ~/Workspace
   ```

See [Configuration](../reference/configuration.md) for profile names and
storage. Remove the profile with the following command.

```bash
discreetfs profile delete presentation
```

## Supervise a mount with systemd

See [Linux desktop integrations](native-integrations.md) for generated user
services and per-profile automatic mounting.

For a systemd user service, set `ExecStart` to your executable's absolute path
and use the profile saved for that user. This sample service section uses a
foreground mount so systemd supervises the process serving FUSE.

```ini
[Service]
Type=simple
ExecStart=%h/.local/bin/discreetfs mount --profile presentation --foreground
KillSignal=SIGTERM
```

The CLI prints `Mount ready` after FUSE starts serving. With `Type=simple`,
systemd may report the service started before that point. Before stopping the
service, close files and leave directories inside the mount.

Scripts can call `tree`, `paths`, `validate`, `list`, and `inspect` for
structured results. See the [CLI reference](../reference/cli.md) for JSON
formats and exit behavior. Treat captured output as potentially sensitive.

## Transfer profiles

Use `discreetfs profile duplicate FROM TO` to start with a copy of an
existing configuration. Export with `discreetfs profile export NAME
--output FILE` and import on the destination machine with `discreetfs
profile import FILE`. Supply `--name`, `--source`, or `--target` to change
values during import. The directories can be created later, before mounting.
Exported profiles contain real paths. Use `--redact` for sharing a copy
that omits identifying values.
