# Try your first projection

[Install DiscreetFS](installation.md) and choose an existing directory that
contains subdirectories. Use its path as the source in these examples.

```text
discreetfs tree "path/to/Projects" --strategy both
discreetfs paths "path/to/Projects" Amber --strategy both
```

Replace `Amber` with a child directory name from your source. The second
command lists the virtual paths to that directory. You can also open the TUI
and choose **Preview projection**.

## Mount a sample workspace

These Bash steps use the [Linux mounting requirements](installation.md#linux).
Run them in the same terminal so the `demo` variable stays available.

1. Create two sample projects, a test file, and an empty mount point.

   ```bash
   demo=$(mktemp -d)
   mkdir -p "$demo/Projects/Amber" "$demo/Projects/Amble" "$demo/Workspace"
   printf 'Demo file\n' > "$demo/Projects/Amber/notes.txt"
   ```

2. Preview both projections. Amber appears at `Compact/A/M/B/E/Amber/`
   and `Expanded/A/M/B/E/R/Amber/`. Amber and Amble share the first three letters.

   ```bash
   discreetfs tree "$demo/Projects" --strategy both
   ```

3. Mount the default Compact projection in the background with read-only access.

   ```bash
   discreetfs mount "$demo/Projects" "$demo/Workspace" --background --read-only
   ```

4. Read the file through the Compact path. The command prints `Demo file`.

   ```bash
   cat "$demo/Workspace/A/M/B/E/Amber/notes.txt"
   ```

5. Unmount the projection.

   ```bash
   discreetfs unmount "$demo/Workspace"
   ```

6. After unmount succeeds, remove the test file and directories.

   ```bash
   rm -- "$demo/Projects/Amber/notes.txt"
   rmdir -- "$demo/Projects/Amber" "$demo/Projects/Amble" "$demo/Projects" \
     "$demo/Workspace" "$demo"
   ```

For other modes, refresh behavior, or mount errors, see
[Mount management](../guides/mounting.md). To try the interactive workflow,
see [Use the terminal interface](../guides/terminal-interface.md).
