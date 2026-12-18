# Use the terminal interface

Run DiscreetFS without arguments from an interactive terminal.

```bash
discreetfs
```

Use Up and
Down in the sidebar to switch pages. Right or Enter moves into the selected
page. From the mount or preview form and the mount list, Left returns to
the sidebar when you are outside a text field. The footer shows shortcuts for the current screen, and
`q` quits from the sidebar.

On macOS and Windows, the preview builds provide the projection editor and
preview. The mount creation and management steps below apply to Linux.

## Preview or create a mount

Choose **Preview projection** or **Create mount**. Use Tab and Shift+Tab to move between form
controls. Enter starts or finishes editing a text field. While editing, Left and
Right move the cursor. Space cycles through choices such as strategy and access
mode. Choose both strategies to edit the projection root names.

Use Ctrl+D from a path field or Enter on a focused Browse button to open the
directory picker. In the picker, Enter or Right opens a highlighted directory,
Left goes up a level, Space selects the current directory, and Esc returns to
the form.

Activate the form's confirmation control to preview the tree or review the
mount configuration. For a mount, choose foreground or background before
confirming the review. A foreground mount takes over the terminal while
serving. A background mount can continue after you leave the TUI.

In **Create mount**, press Ctrl+S to fill in an unused mount point outside the source directory. Create that directory before mounting. Press Ctrl+T to review
a temporary read-only mount that creates and cleans up its own mount point.

## Manage active mounts

In **Manage mounts**, use Up and Down to select a mount, Enter to inspect, `r`
to refresh the list, `l` to reload the selected projection, or `u` to open
unmount confirmation. Wide layouts show the list beside selection details.
Narrow layouts identify the active section in the header.

Use the [mount guide](mounting.md) for path requirements and recovery, or the
[CLI reference](../reference/cli.md) to manage mounts from scripts.

## Profiles, diagnostics, and sharing

In **Manage mounts**, press `o` to open the selected mount in your file
manager, `t` to open a terminal there, or `d` to diagnose it. Choose **Doctor** in the sidebar to run
general checks, or press `c` there to select a shell and install completion.

Choose **Profiles** to list saved profiles. Press `d` to duplicate the
selection, `i` to import JSON with optional path overrides, `x` to export,
or uppercase `X` to export with identifying values hidden. Press `n` to rename
the selection, `a` to review mounting all saved profiles in the background,
or `m` to review one mount. Enter `safe` for a read-only foreground mount at
the saved target, or `temporary` for a read-only mount with its own target.

Use `v` to list projected paths for an original file or directory, `b` for
the reverse translation, and `c` to copy an absolute projected path. Use the
index shown by `v` when a source path appears in both projection views.

Press F1 to look up error codes and recovery steps offline.

Press Ctrl+R to hide sensitive data in the TUI before sharing your screen.
Press it again to resume editing and browsing. An external file manager
shows the real mount path.
