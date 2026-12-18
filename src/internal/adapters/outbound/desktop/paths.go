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
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
)

func OpenTerminal(
	ctx context.Context,
	active inbound.MountQueries,
	target string,
) error {
	item, err := openTarget(
		ctx,
		active,
		target,
	)

	if err != nil {
		return err
	}

	for _, terminal := range []struct {
		name string
		args []string
	}{
		{xdgTerminalExecText, []string{"--dir=" + item.Target}},
		{konsoleCommand, []string{"--workdir", item.Target}},
		{gnomeTerminalText, []string{"--working-directory=" + item.Target}},
		{xTerminalEmulatorText, nil},
		{xtermText, nil},
	} {
		executable, err := exec.LookPath(terminal.name)

		if err != nil {
			continue
		}

		// #nosec G204 -- The terminal is selected from fixed desktop commands.
		command := exec.CommandContext(
			ctx,
			executable,
			terminal.args...,
		)
		command.Dir = item.Target

		if err := command.Start(); err != nil {
			continue
		}

		// Reap the terminal launcher asynchronously. Some terminals stay attached
		// until their window closes.
		go func() {
			//nolint:errcheck // A detached GUI can exit after the caller has returned.
			_ = command.Wait()
		}()
		return nil
	}

	if err := ctx.Err(); err != nil {
		return err
	}

	return errors.New("install a supported graphical terminal and try again")
}

func CopyPath(
	ctx context.Context,
	path string,
) error {
	type clipboardTool struct {
		name string
		args []string
	}
	var tools []clipboardTool

	switch runtime.GOOS {
	case "darwin":
		tools = append(
			tools,
			clipboardTool{"pbcopy", nil},
		)
	case "windows":
		tools = append(
			tools,
			clipboardTool{"clip", nil},
		)
	default:
		if os.Getenv(waylandDisplay) != "" {
			tools = append(
				tools,
				clipboardTool{"wl-copy", nil},
			)
		}

		if os.Getenv(x11Display) != "" {
			tools = append(
				tools,
				clipboardTool{"xclip", []string{"-selection", "clipboard"}},
			)
		}
	}

	for _, tool := range tools {
		executable, err := exec.LookPath(tool.name)

		if err != nil {
			continue
		}

		// #nosec G204 -- The path is passed through standard input to a fixed clipboard
		// helper.
		command := exec.CommandContext(
			ctx,
			executable,
			tool.args...,
		)
		command.Stdin = strings.NewReader(path)

		if err := command.Run(); err == nil {
			return nil
		}
	}

	return errors.New("clipboard unavailable. Check the desktop session and clipboard helper")
}
