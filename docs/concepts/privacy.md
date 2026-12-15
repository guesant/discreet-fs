# Privacy and limitations

A projection reduces the number of workspace names shown together in a
directory listing. It can help when screen sharing, recording a tutorial,
opening a client project during a meeting, or navigating personal and work
directories from the same file manager. Use the projected path in the file
manager or file picker you intend to share.

The original name becomes visible at the terminal directory and may be inferred
from its prefix. Original paths remain accessible with their existing
permissions. Symlinks, absolute paths, application histories, bookmarks, logs,
search indexes, metadata, and backups can expose names or contents. Mount
inspection and command output can also include real paths.

DiscreetFS offers no encryption, anonymization, sandbox, filesystem isolation,
or extra access control. A read-only mount restricts writes via that mount.
Other processes with access to the source can still modify it. On a writable
mount, edits and deletions act on the originals. A recursive deletion can remove
files inside projected terminals before failing to remove virtual directories.

The current mount workflow leaves desktop settings alone. Search exclusion and
history cleanup are separate capabilities in the [Privacy Integration proposal](../architecture/privacy-integration.md).
An index exclusion would affect the selected index. Other applications and
history mechanisms could still record or display the path.

For a suspected vulnerability, use the [Security policy](https://github.com/guesant/discreet-fs/blob/main/SECURITY.md).
