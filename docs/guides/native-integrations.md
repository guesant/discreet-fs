# Use Linux desktop integrations

Use the first command in each pair to preview changes. Add the consent flag
to apply them. Keep portable executables at the registered path while their
integrations are installed.

## Application menu and shortcuts

DEB and RPM packages include the launcher, its icon and the **List active
mounts** and **Run DiscreetFS diagnostics** actions. To register a portable
installation for your user:

```sh
discreetfs desktop generate launcher
discreetfs desktop install launcher
discreetfs desktop install launcher --apply
discreetfs desktop install icon
discreetfs desktop install icon --apply
discreetfs desktop status launcher
discreetfs desktop status icon
```

Use a saved profile to create a mount shortcut or an absolute mount target to
open the mount management screen. The shortcut is placed in your XDG desktop
directory. Some desktops ask you to trust a new shortcut before launching it.

```sh
discreetfs desktop install shortcut --profile presentation
discreetfs desktop install shortcut --profile presentation --apply
discreetfs desktop install shortcut --target /absolute/mountpoint
discreetfs desktop install shortcut --target /absolute/mountpoint --apply
discreetfs desktop status shortcut --profile presentation
discreetfs desktop remove shortcut --profile presentation
discreetfs desktop remove shortcut --profile presentation --apply
```

Use the same entry and options with status and removal. DiscreetFS checks the
registered files and preserves entries whose contents have changed. For an
older portable launcher, preview and apply removal before installing the
launcher with quick actions.

## File manager actions

Choose the entry for your file manager with desktop install, desktop status,
and desktop remove. Preview installation and removal before applying either.

| Entry | Where to find it |
| --- | --- |
| dolphin | DiscreetFS submenu on a local directory in KDE Frameworks 6. Konsole is required. Use **Manage DiscreetFS mount** on an active mount point. |
| thunar | **Mount with DiscreetFS** in the directory context menu. Close Thunar's custom-actions editor before applying changes and reopen Thunar if it has cached the menu. |
| nemo | **Mount with DiscreetFS** in the local directory context menu. |
| nautilus | **Scripts → Mount with DiscreetFS** when one local directory is selected. |

The mount action opens the terminal interface with the selected directory
filled in. Thunar, Nemo, and Nautilus need a supported graphical terminal.

## Start a mount with your user session

Given a saved profile called presentation:

```sh
discreetfs systemd generate presentation --restart-policy on-failure
discreetfs systemd install presentation --restart-policy on-failure
discreetfs systemd install presentation --restart-policy on-failure --apply
discreetfs systemd enable presentation
discreetfs systemd enable presentation --apply
discreetfs systemd start presentation --apply
discreetfs systemd status presentation
discreetfs systemd logs presentation
```

Generation writes the unit to standard output. Installation places it in the
systemd user configuration. Enabling mounts the profile when the user manager
next starts, typically at login. Starting it separately mounts now. The unit
reads the saved profile each time it starts. When linger is already enabled,
the user manager may start before login.

The default restart policy is **no**. Choose **on-failure** to retry after
process failures. To change the policy of an installed unit, remove it and
install it again with the desired policy. Re-enable it if it should run at
login.

Use systemd restart with the profile to remount now. Use systemd disable to
turn off future automatic starts and systemd stop to unmount now. Close files
and leave directories inside the mount before stopping or restarting. Use
systemd remove before deleting the profile. Each of these commands previews
the requested operation by default and requires the apply flag to change
the service.

## Start the terminal interface with the graphical session

```sh
discreetfs desktop install autostart
discreetfs desktop install autostart --apply
discreetfs desktop status autostart
discreetfs desktop settings startup
discreetfs desktop settings startup --apply
```

The XDG autostart entry launches the DiscreetFS interface in a terminal when
the graphical session starts. Use the systemd profile service for unattended
mounts. The settings command can also open a supported desktop's search
settings with the search panel. Remove the autostart entry with desktop
remove autostart and the apply flag.

## Exclude a source directory

```sh
discreetfs privacy detect
discreetfs privacy exclude baloo --profile presentation
discreetfs privacy exclude baloo --profile presentation --apply
discreetfs privacy status baloo --profile presentation
discreetfs privacy restore baloo --profile presentation --apply
```

Pass an absolute source directory after the provider name to work without a
saved profile. Baloo adds the source to its excluded folders. LocalSearch adds
a marker to the source when the current GNOME settings recognize it. For zoxide
choose `--shell bash`, `zsh`, `fish` or `powershell`, then open a fresh shell.
Bash uses `~/.bashrc`. If your interactive login shell uses a separate startup
file, make sure that file sources `~/.bashrc`.

Exclusions apply to future indexing or navigation logging. Use the separate
cleanup command to review references already stored by a supported provider.
Use `--redact` to share a summary without paths or cleanup confirmation codes.

## Discover and audit privacy surfaces

```sh
discreetfs privacy applications
discreetfs privacy coverage --json
discreetfs privacy audit /home/me/PrivateSource
```

Coverage reports preventive exclusions and existing history independently.
**Verified** means DiscreetFS recognized the local interface or store.
**Pending** means there is an app or store to review and further verification is
required. **Unavailable** means there is no usable interface or store in this
environment. **Unsupported** means DiscreetFS has no operation for that capability.
Audit both source and mount paths separately when both appear in applications.

| Provider | Preventive exclusion | Existing references |
| --- | --- | --- |
| Baloo | Managed excluded folder. | Index cleanup is unsupported. |
| LocalSearch | Managed marker recognized by the current GSettings schema. | Index cleanup is unsupported. |
| plocate | Proposed `PRUNEPATHS` value for the administrator to review in `/etc/updatedb.conf`. Existing entries are preserved in the proposed value. | Index cleanup is unsupported. |
| FSearch | Managed full-path folder exclusion for native FSearch 0.2.3 with an existing compatible configuration. Close FSearch before applying. For other versions, use database preferences. If FSearch rewrites the managed entry, restore through preferences. | Index cleanup is unsupported. |
| Recoll | Managed marker when the active `recoll.conf` explicitly sets a supported global `nowalkfn`. Otherwise, use Recoll's Skipped paths preference. | Index cleanup is unsupported. |
| zoxide | Managed shell setting. | Review using `query --list --all`. Remove a chosen record using zoxide's own `remove` command. |
| Autojump | Unsupported. | Preview and clean `autojump.txt` or, separately, `autojump.txt.bak`. |
| GTK RecentManager and KDE KRecentDocument | Unsupported. | Preview and clean local file references in the shared XBEL store. Legacy KDE `RecentDocuments` entries and KActivities require separate review. |

See the [LocalSearch indexing guide](https://gnome.pages.gitlab.gnome.org/localsearch/indexed-data.html),
[plocate configuration manual](https://manpages.debian.org/trixie/plocate/updatedb.conf.5.en.html),
[FSearch 0.2.3 configuration source](https://github.com/cboxdoerfer/fsearch/blob/0.2.3/src/fsearch_config.c),
and [Recoll user manual](https://www.recoll.org/usermanual/recoll_user_manual.pdf).

## Review and remove existing references

```sh
discreetfs privacy cleanup gtk-recent /home/me/PrivateSource
discreetfs privacy cleanup gtk-recent /home/me/PrivateSource --confirm CODE
```

Choose the exact path of a single document or a directory to include references
beneath it. Paths are matched by component without resolving filesystem aliases.
The preview lists each selected reference. The confirmation code applies to
that provider, path and store snapshot. If the store changes, review a new
preview. Close apps and pause shell hooks that write the selected history
before applying. GTK and KDE's current KRecentDocument use
`$XDG_DATA_HOME/recently-used.xbel`, so cleanup affects the shared entries.
Autojump writes a separate backup, which can be inspected using
`autojump-backup`. Filesystem backups and other histories can retain references.

See [GTK RecentManager](https://docs.gtk.org/gtk4/class.RecentManager.html),
[KDE's recent document implementation](https://github.com/KDE/kio/blob/master/src/core/krecentdocument.cpp),
[Autojump's history format](https://github.com/wting/autojump/blob/master/bin/autojump_data.py),
and [zoxide's command reference](https://github.com/ajeetdsouza/zoxide/blob/main/man/man1/zoxide-query.1).

## Prepare a source and try the workflow

```sh
discreetfs privacy prepare /home/me/PrivateSource --provider localsearch
discreetfs privacy prepare /home/me/PrivateSource --provider localsearch --apply
discreetfs privacy template readonly /home/me/PrivateSource /home/me/View > privacy.json
discreetfs profile import privacy.json
discreetfs privacy demo
discreetfs privacy tutorial
```

Preparation creates a missing source under an existing parent with mode
`0700` and applies the explicitly selected managed exclusions. Existing
directory permissions are preserved. Multiple providers can be selected.
Results can be partial if a provider fails after creation or after another
provider succeeds. Use `privacy coverage` for recommendations based on detected
components. The template also supports `writable`. The demo and tutorial
create disposable directories containing fictional files.

In the TUI, use **Profiles** to manage the systemd service and source exclusions
for the selected profile. Under **Doctor**, use the desktop integrations form
to manage user desktop entries.
