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
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Identifiers come from fixed lists. Environment values and executable paths
// stay local, including when a user has configured a custom session.
func appendEnvironmentChecks(
	ctx context.Context,
	checks []Check,
) []Check {
	shells := []string{
		bashText,
		zshText,
		fishText,
		"dash",
		"sh",
		"ksh",
		"tcsh",
		"pwsh",
		"cmd.exe",
	}
	checks = append(
		checks,
		Check{"shells", infoText, available(shells)},
		Check{
			"login-shell",
			infoText,
			recognized(
				filepath.Base(os.Getenv("SHELL")),
				shells,
			),
		},
		Check{"current-shell", infoText, currentShell(shells)},
		Check{"desktop-session", infoText, desktopSession()},
		Check{
			"desktop-components",
			infoText,
			available(
				[]string{
					"xdg-open",
					nautilusText,
					"dolphin",
					thunarText2,
					nemoText,
					"pcmanfm",
					"gnome-shell",
					"plasmashell",
					"xfce4-session",
					cinnamonText,
					"sway",
					hyprlandText,
				},
			),
		},
		Check{
			"service-managers",
			infoText,
			available(
				[]string{
					"systemctl",
					"rc-service",
					"sv",
					"s6-svc",
					"launchctl",
					"sc.exe",
				},
			),
		},
		Check{
			"package-managers",
			"info",
			available(
				[]string{
					"apt",
					"dnf",
					"rpm-ostree",
					"pacman",
					"zypper",
					"apk",
					"xbps-install",
					"nix",
					"brew",
					"winget",
				},
			),
		},
	)
	binary, err := os.Executable()

	if err != nil || ctx.Err() != nil {
		return append(
			checks,
			Check{
				installationText,
				Failed,
				"could not identify the running executable",
			},
		)
	}

	if info, err := os.Stat(binary); err != nil || !info.Mode().IsRegular() {
		return append(
			checks,
			Check{
				installationText,
				Failed,
				"running executable is missing or inaccessible",
			},
		)
	}

	return append(
		checks,
		Check{"installation", "ok", "CLI is running from a readable installation"},
	)
}

func available(names []string) string {
	var installed []string

	for _, name := range names {
		if _, err := exec.LookPath(name); err == nil {
			installed = append(
				installed,
				name,
			)
		}
	}

	if len(installed) == 0 {
		return "none detected on PATH"
	}

	return strings.Join(
		installed,
		", ",
	)
}

func recognized(
	value string,
	names []string,
) string {
	for _, name := range names {
		if strings.EqualFold(
			value,
			name,
		) {
			return name
		}
	}

	return unknownText
}

func desktopSession() string {
	names := []string{
		"GNOME",
		"KDE",
		"XFCE",
		"LXQt",
		"LXDE",
		"Cinnamon",
		"X-Cinnamon",
		"MATE",
		"Unity",
		"Sway",
		"Hyprland",
		"Pantheon",
		"COSMIC",
	}
	var detected []string

	for value := range strings.SplitSeq(
		os.Getenv(xdgCurrentDesktopText),
		":",
	) {
		if name := recognized(
			value,
			names,
		); name != unknownText {
			detected = append(
				detected,
				name,
			)
		}
	}

	if os.Getenv(waylandDisplay) != "" {
		detected = append(
			detected,
			"Wayland",
		)
	}

	if os.Getenv(x11Display) != "" {
		detected = append(
			detected,
			"X11",
		)
	}

	if len(detected) == 0 {
		return "unknown"
	}

	return strings.Join(
		detected,
		", ",
	)
}

const (
	hyprlandText          = "Hyprland"
	xdgCurrentDesktopText = "XDG_CURRENT_DESKTOP"
	bashText              = "bash"
	cinnamonText          = "cinnamon"
	fishText              = "fish"
	installationText      = "installation"
	unknownText           = "unknown"
	zshText               = "zsh"
)
