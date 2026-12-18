# Manage and troubleshoot mounts

This guide covers mounting with the current Linux adapter. Start with an existing source directory and an accessible, empty mount point.
Paths are made absolute and symlinks are resolved. The two canonical paths
must differ and neither may contain the other. Use
[`validate`](../reference/cli.md#mount-and-manage-projections) to check paths
and projection configuration before mounting.

## Mount and inspect a workspace

This example assumes `~/Projects` exists and `~/Workspace` is empty.

1. Mount both projections read-only under the custom names `Short` and `Full`.

   ```bash
   discreetfs mount ~/Projects ~/Workspace --strategy both \
     --compact-name Short --expanded-name Full --background --read-only
   ```

2. List active mounts and check that the target appears.

   ```bash
   discreetfs list
   ```

3. Inspect the target to see its access mode, state, and available configuration.

   ```bash
   discreetfs inspect ~/Workspace
   ```

4. Unmount the projection when you finish browsing.

   ```bash
   discreetfs unmount ~/Workspace
   ```

Choose `--foreground` instead to keep the mount attached to the invoking
process. See the [mount lifecycle](../concepts/mount-lifecycle.md) for process
ownership and readiness.

## Refresh or recover a mount

- **Startup fails.** Check that `/dev/fuse` and `fusermount3` are available,
  then check the canonical source and target paths and preview the projection.
  A successful preview or validation does not establish that the environment
  allows FUSE mounting.
- **Names changed or the projection is stale.** Mounts try to refresh after
  source changes. Request an immediate rebuild.

  ```bash
  discreetfs reload ~/Workspace
  ```

  If the new tree is invalid, the last valid snapshot remains
  published. An entry in that snapshot can still refer to a source that has
  since moved or disappeared.
- **Unmount is busy.** Close open files and leave the mount directory in any
  shells, then retry the unmount.

  ```bash
  discreetfs unmount ~/Workspace
  ```

- **Worker disconnected.** List mounts and look for a disconnected entry.

  ```bash
  discreetfs list
  ```

  Unmount the confirmed mount point with DiscreetFS or the native Linux helper.

  ```bash
  discreetfs unmount ~/Workspace
  ```

  ```bash
  fusermount3 -u ~/Workspace
  ```

## Open or diagnose a managed mount

Run `discreetfs open TARGET` from a graphical Linux session to open an
active mount. Run `discreetfs doctor` to check the local FUSE setup, or
`discreetfs doctor TARGET` to check a specific managed mount.
