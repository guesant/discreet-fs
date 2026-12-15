# Linux FUSE adapter behavior

The [FUSE adapter](https://github.com/guesant/discreet-fs/tree/main/src/internal/adapters/outbound/fusefs) binds a
projection tree to Linux. Synthetic nodes implement prefix lookup and
directory listing. Terminal nodes use Go-FUSE loopback operations against the
original directories, where source permissions and native symlink behavior
still matter. The mount enables kernel default permission checks and uses
the FUSE read-only option when requested.

```mermaid
flowchart TD
    App["File manager, editor, or terminal"] <--> Kernel["Linux VFS and FUSE"]
    Kernel <--> Adapter["Go-FUSE adapter"]
    Adapter --> Synthetic["Synthetic nodes"]
    Synthetic --> Tree["Current projection tree"]
    Adapter --> Terminal["Terminal loopback nodes"]
    Terminal <--> Source["Original files and directories"]
```

Keep atomic rename and hard-link operations within the same projected
terminal. Across terminals, a tool may need to copy and delete as it would
across filesystem boundaries. Synthetic nodes reject operations such as
removing or renaming virtual directories. A recursive tool can still reach
and modify source files on a writable mount.

## Identity and refresh

The combined projection uses separate internal loopback identities for aliases
and translates reported inode numbers to a shared visible identity. The adapter
uses zero entry, attribute, and negative cache timeouts and enables direct I/O
for applicable combined file opens to reduce stale data across aliases. Kernel,
application, and mmap compatibility still require testing.

Source changes trigger rebuilds through fsnotify and a periodic poll. A refresh
publishes a valid tree as a snapshot and prunes obsolete cached entries. A
failed rebuild retains the last valid tree and exposes stale status. CLI
inspection and explicit reload use mount metadata and control attributes.

The adapter rechecks and locks the mount point during initialization.
See [Mount lifecycle](../concepts/mount-lifecycle.md) for process ownership
and [Mount management](../guides/mounting.md) for recovery.
