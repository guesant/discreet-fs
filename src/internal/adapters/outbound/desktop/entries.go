// SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
// SPDX-License-Identifier: GPL-3.0-or-later
//
// This program is free software: you can redistribute it and/or modify
// it under the terms of the GNU General Public License as published by
// the Free Software Foundation, either version 3 of the License, or
// (at your option) any later version.
//
// This program is distributed in the hope that it will be useful,
// but WITHOUT ANY WARRANTY; without even the implied warranty of
// MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
// GNU General Public License for more details.
//
// You should have received a copy of the GNU General Public License
// along with this program.  If not, see <https://www.gnu.org/licenses/>.

package desktop

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type EntryOptions struct {
	Profile string
	Target  string
	Apply   bool
}

const iconName = "io.github.guesant.discreetfs"

//go:embed io.github.guesant.discreetfs.svg
var integrationIcon string

func Desktop(
	ctx context.Context,
	action,
	item string,
	options EntryOptions,
) (string, error) {
	if runtime.GOOS != linuxPlatform {
		return "", errors.New("desktop integrations require Linux")
	}

	switch action {
	case generateText, statusAction:
		options.Apply = false
	case installAction, removeAction:
	default:
		return "", errors.New("select generate, install, status or remove")
	}

	if item != shortcutText && (options.Profile != "" || options.Target != "") {
		return "", errors.New("profile and target are only available for shortcuts")
	}

	data, err := xdg(
		"XDG_DATA_HOME",
		".local/share",
	)

	if err != nil {
		return "", err
	}

	config, err := xdg(
		xdgConfigHomeText,
		configText,
	)

	if err != nil {
		return "", err
	}

	binary, err := executable()

	if err != nil {
		return "", err
	}

	path, body, mode, err := desktopEntry(
		ctx,
		item,
		data,
		config,
		binary,
		options,
	)

	if err != nil {
		return "", err
	}

	if action == generateText {
		return body, nil
	}

	if options.Apply {
		unlock, err := lockNative()

		if err != nil {
			return "", err
		}

		defer unlock()
	}

	if item == thunarText2 {
		return editThunar(
			action,
			path,
			body,
			options.Apply,
		)
	}

	if action == installAction && options.Apply && item == dolphinEntry {
		if _, err := exec.LookPath(konsoleCommand); err != nil {
			return "", errors.New("make Konsole available on PATH")
		}
	}

	return manageDesktopFile(
		action,
		path,
		body,
		mode,
		options.Apply,
		item,
	)
}

func desktopEntry(
	ctx context.Context,
	item,
	data,
	config,
	binary string,
	options EntryOptions,
) (string, string, os.FileMode, error) {
	command := desktopArg(binary)
	mode := os.FileMode(desktopEntryMode)

	switch item {
	case launcherText:
		return filepath.Join(
			data,
			"applications",
			desktopID,
		), managed + launcher(command), mode, nil
	case "icon":
		path := filepath.Join(
			data,
			"icons",
			"hicolor",
			"scalable",
			"apps",
			iconName+".svg",
		)
		return path, integrationIcon, mode, nil
	case autostartText:
		path := filepath.Join(
			config,
			"autostart",
			desktopID,
		)
		return path, managed + applicationEntry(
			discreetfsText2,
			command,
		), mode, nil
	case "shortcut":
		id, body, err := shortcut(
			command,
			options,
		)

		if err != nil {
			return "", "", 0, err
		}

		dir, err := desktopDirectory(ctx)
		return filepath.Join(
			dir,
			id+".desktop",
		), body, desktopExecutableMode, err
	case dolphinEntry:
		return filepath.Join(
			data,
			"kio",
			"servicemenus",
			desktopID,
		), managed + dolphin(command), desktopExecutableMode, nil
	case "thunar":
		return filepath.Join(
			config,
			thunarText,
			ucaXMLText,
		), thunarAction(binary), mode, nil
	case nemoText:
		path := filepath.Join(
			data,
			"nemo",
			actionsText,
			iconName+".nemo_action",
		)
		nemoCommand := strings.NewReplacer(
			"\\",
			"\\\\",
			"\t",
			"\\t",
			"%",
			"%%",
		).Replace(shellArg(binary))
		body := fmt.Sprintf(
			"[Nemo Action]\nName=Mount with DiscreetFS\nExec=%s desktop folder -- "+
				"%%F\nSelection=s\nExtensions=dir;\nUriScheme=file\n",
			nemoCommand,
		)
		return path, managed + body, mode, nil
	case nautilusText:
		path := filepath.Join(
			data,
			"nautilus",
			"scripts",
			mountWithDiscreetfsText,
		)
		body := "#!/bin/sh\n" +
			managed + "[ -n \"$NAUTILUS_SCRIPT_SELECTED_FILE_PATHS\" ] && [ \"$#\" " +
			"-eq 1 ] || exit 1\n" +
			"exec " + shellArg(binary) + " desktop folder -- \"$1\"\n"
		return path, body, desktopExecutableMode, nil
	default:
		return "", "", 0, errors.New(
			"select launcher, icon, autostart, shortcut, dolphin, thunar, nemo or " +
				"nautilus",
		)
	}
}

func applicationEntry(
	name,
	command string,
) string {
	return fmt.Sprintf(
		"[Desktop Entry]\nType=Application\nName=%s\nExec=%s\nTerminal=true\nIcon=%s\n",
		name,
		command,
		iconName,
	)
}

func launcher(command string) string {
	return applicationEntry(
		"DiscreetFS",
		command,
	) + fmt.Sprintf(
		`Categories=Utility;
Actions=Mounts;Doctor;

[Desktop Action Doctor]
Name=Run DiscreetFS diagnostics
Exec=%s desktop report doctor

[Desktop Action Mounts]
Name=List active mounts
Exec=%s desktop report list
`,
		command,
		command,
	)
}

func dolphin(command string) string {
	return fmt.Sprintf(
		`[Desktop Entry]
Type=Service
MimeType=inode/directory;
X-KDE-Protocol=file
X-KDE-RequiredNumberOfUrls=1
X-KDE-Submenu=DiscreetFS
Actions=mount;manage;

[Desktop Action mount]
Name=Mount with DiscreetFS
Exec=konsole -e %s --mount-source %%f

[Desktop Action manage]
Name=Manage DiscreetFS mount
Exec=konsole --noclose -e %s --manage-target %%f
`,
		command,
		command,
	)
}

func shortcut(
	command string,
	options EntryOptions,
) (string, string, error) {
	switch {
	case options.Profile != "" && options.Target == "":
		profile := options.Profile

		if err := mount.ValidateProfileName(profile); err != nil {
			return "", "", err
		}

		return "discreetfs-profile-" + profile, managed +
			applicationEntry(
				"Mount DiscreetFS profile "+profile,
				command+" mount --profile "+desktopArg(profile),
			), nil
	case options.Profile == "" && filepath.IsAbs(options.Target) && !strings.ContainsAny(
		options.Target,
		"\r\n",
	):
		target := filepath.Clean(options.Target)
		sum := sha256.Sum256([]byte(target))
		name := strings.NewReplacer(
			"\\",
			"\\\\",
			"\t",
			"\\t",
		).Replace(filepath.Base(target))
		return fmt.Sprintf(
				"discreetfs-mount-%x",
				sum[:12],
			), managed +
				applicationEntry(
					"Manage DiscreetFS mount ("+name+")",
					command+" --manage-target "+desktopArg(target),
				), nil
	default:
		return "", "", errors.New(
			"provide one profile or an absolute target without line breaks",
		)
	}
}

func shellArg(value string) string {
	return "'" + strings.ReplaceAll(
		value,
		"'",
		"'\\''",
	) + "'"
}

func desktopDirectory(ctx context.Context) (string, error) {
	output, err := exec.CommandContext(
		ctx,
		"xdg-user-dir",
		"DESKTOP",
	).Output()
	dir := strings.TrimSuffix(
		string(output),
		"\n",
	)

	if err == nil && filepath.IsAbs(dir) {
		home, err := os.UserHomeDir()

		if err != nil {
			return "", err
		}

		if filepath.Clean(dir) == filepath.Clean(home) {
			return "", errors.New("the XDG desktop directory is disabled")
		}

		return dir, nil
	}

	return xdg(
		"",
		"Desktop",
	)
}

func manageDesktopFile(
	action,
	path,
	body string,
	mode os.FileMode,
	apply bool,
	item string,
) (string, error) {
	current, err := owned(path)
	missing := errors.Is(
		err,
		os.ErrNotExist,
	)

	if err != nil && !missing {
		return "", err
	}

	exact := string(current) == body || (item == "launcher" && legacyLauncher(
		string(current),
		body,
	))

	switch action {
	case installAction:
		return installDesktopEntry(
			path,
			body,
			string(current),
			mode,
			missing,
			apply,
		)
	case statusAction:
		if missing {
			return noUserEntryInstalledText, nil
		}

		if !exact {
			return "Installed with different settings: " + path, nil
		}

		return checkDesktopFile(
			path,
			string(current),
			mode,
		)
	case removeAction:
		if missing {
			return "No user entry installed.", nil
		}

		if !exact {
			return "", errors.New("review and remove the modified entry manually")
		}

		if !apply {
			return fmt.Sprintf(
				"Remove %s\n\n%s",
				path,
				current,
			), nil
		}

		return "Removed " + path, removeExact(
			path,
			string(current),
		)
	}

	return "", errors.New("unknown desktop operation")
}

func legacyLauncher(
	current,
	body string,
) bool {
	main, _, _ := strings.Cut(
		body,
		"Actions=Mounts;Doctor;\n",
	)
	return current == strings.Replace(
		main,
		"Icon="+iconName,
		"Icon=utilities-terminal",
		1,
	)
}

func checkDesktopFile(
	path,
	body string,
	mode os.FileMode,
) (string, error) {
	data, err := owned(path)

	if err != nil {
		return "", err
	}

	info, err := os.Lstat(path)

	if err != nil {
		return "", err
	}

	if string(data) != body || info.Mode().Perm() != mode {
		return "", fmt.Errorf(
			"verify the contents and permissions of %s",
			path,
		)
	}

	return "Installed: " + path, nil
}

func removeExact(
	path,
	body string,
) error {
	data, err := owned(path)

	if err != nil {
		return err
	}

	if string(data) != body {
		return errors.New("integration changed before removal")
	}

	return os.Remove(path)
}

const (
	configText               = ".config"
	discreetfsText2          = "DiscreetFS"
	mountWithDiscreetfsText  = "Mount with DiscreetFS"
	noUserEntryInstalledText = "No user entry installed."
	thunarText               = "Thunar"
	xdgConfigHomeText        = "XDG_CONFIG_HOME"
	actionsText              = "actions"
	autostartText            = "autostart"
	generateText             = "generate"
	launcherText             = "launcher"
	nautilusText             = "nautilus"
	nemoText                 = "nemo"
	shortcutText             = "shortcut"
	thunarText2              = "thunar"
	ucaXMLText               = "uca.xml"
)

const desktopExecutableMode = 0o755

func installDesktopEntry(
	path,
	body,
	current string,
	mode os.FileMode,
	missing,
	apply bool,
) (string, error) {
	if !missing && current != body {
		return "", errors.New("review and remove the existing entry before installing")
	}

	if !apply {
		return fmt.Sprintf(
			"Install %s\n\n%s",
			path,
			body,
		), nil
	}

	if err := installFile(
		path,
		body,
		mode,
	); err != nil {
		return "", err
	}

	return checkDesktopFile(
		path,
		body,
		mode,
	)
}
