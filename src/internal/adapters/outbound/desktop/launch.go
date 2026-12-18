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
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
)

func FolderAction(
	ctx context.Context,
	source string,
) error {
	if runtime.GOOS != linuxPlatform {
		return errors.New("file manager actions require Linux")
	}

	path, err := filepath.Abs(source)

	if err != nil {
		return err
	}

	info, err := os.Stat(path)

	if err != nil {
		return err
	}

	if !info.IsDir() {
		return errors.New("select one local directory")
	}

	binary, err := executable()

	if err != nil {
		return err
	}

	for _, terminal := range [][]string{
		{xdgTerminalExecText},
		{gnomeTerminalText, "--"},
		{"xfce4-terminal", "-x"},
		{"konsole", "-e"},
		{xTerminalEmulatorText, "-e"},
		{xtermText, "-e"},
	} {
		if resolved, err := exec.LookPath(terminal[0]); err == nil {
			return launchDesktop(
				ctx,
				resolved,
				append(
					terminal[1:],
					binary,
					"--mount-source",
					path,
				)...,
			)
		}
	}

	return errors.New("install a supported graphical terminal")
}

func Settings(
	ctx context.Context,
	panel string,
	apply bool,
) (string, error) {
	if runtime.GOOS != linuxPlatform {
		return "", errors.New("desktop settings require Linux")
	}

	var candidates [][]string

	switch panel {
	case startupText:
		candidates = [][]string{
			{"gnome-session-properties"},
			{systemsettingsText, "kcm_autostart"},
			{xfce4SessionSettingsText},
			{cinnamonSettingsText, "startup"},
		}
	case searchText:
		candidates = [][]string{
			{"gnome-control-center", "search"},
			{systemsettingsText, "kcm_baloofile"},
		}
	default:
		return "", errors.New("select startup or search")
	}

	desktop := strings.ToLower(os.Getenv(xdgCurrentDesktopText))

	for _, candidate := range candidates {
		if !settingsMatch(
			desktop,
			candidate[0],
		) {
			continue
		}

		command, err := exec.LookPath(candidate[0])

		if err != nil {
			continue
		}

		if !apply {
			return "Open " + strings.Join(
				append(
					[]string{command},
					candidate[1:]...,
				),
				" ",
			), nil
		}

		return "Opened " + panel + " settings.", launchDesktop(
			ctx,
			command,
			candidate[1:]...,
		)
	}

	return "", fmt.Errorf(
		"no supported %s settings panel is available",
		panel,
	)
}

func settingsMatch(
	desktop,
	program string,
) bool {
	switch {
	case strings.Contains(
		desktop,
		"kde",
	):
		return program == "systemsettings"
	case strings.Contains(
		desktop,
		"xfce",
	):
		return program == "xfce4-session-settings"
	case strings.Contains(
		desktop,
		cinnamonText,
	):
		return program == "cinnamon-settings"
	case strings.Contains(
		desktop,
		"gnome",
	):
		return strings.HasPrefix(
			program,
			"gnome-",
		)
	default:
		return true
	}
}

func launchDesktop(
	ctx context.Context,
	binary string,
	args ...string,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	// #nosec G204 -- An allowlisted desktop binary receives separate arguments.
	command := exec.CommandContext(
		context.WithoutCancel(ctx),
		binary,
		args...,
	)

	if err := command.Start(); err != nil {
		return err
	}

	go func() {
		//nolint:errcheck // A graphical launcher can outlive the command.
		_ = command.Wait()
	}()
	return nil
}

const (
	cinnamonSettingsText     = "cinnamon-settings"
	gnomeTerminalText        = "gnome-terminal"
	searchText               = "search"
	startupText              = "startup"
	systemsettingsText       = "systemsettings"
	xTerminalEmulatorText    = "x-terminal-emulator"
	xdgTerminalExecText      = "xdg-terminal-exec"
	xfce4SessionSettingsText = "xfce4-session-settings"
	xtermText                = "xterm"
)
