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

package completion

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"unicode/utf8"
)

func ZoxideBlock(
	ctx context.Context,
	shell,
	key,
	action,
	script string,
	apply bool,
) (string, error) {
	path, err := shellStartup(
		ctx,
		shell,
	)

	if err != nil {
		return "", err
	}

	data, mode, err := readStartup(path)

	if err != nil {
		return "", err
	}

	source := string(data)
	newline := startupNewline(source)

	begin := "# >>> DiscreetFS zoxide " + key + " >>>" + newline
	end := "# <<< DiscreetFS zoxide " + key + " <<<" + newline
	block := begin + strings.ReplaceAll(
		script,
		"\n",
		newline,
	) + end
	start, stop, err := zoxideBlockBounds(
		source,
		begin,
		end,
	)

	if err != nil {
		return "", err
	}

	present := start >= 0

	if action == "status" {
		if present {
			return "Managed zoxide block installed.", nil
		}

		return zoxideBlockAbsent, nil
	}

	if present && source[start:stop+len(end)] != block {
		return "", errors.New(zoxideBlockModified)
	}

	switch action {
	case "exclude":
		if present {
			return "Managed zoxide block already installed.", nil
		}

		if !apply {
			return fmt.Sprintf(
				"Append to %q:\n%s",
				path,
				block,
			), nil
		}

		if source != "" && !strings.HasSuffix(
			source,
			"\n",
		) {
			source += newline
		}

		return "Installed. Start a new shell.", replace(
			path,
			source+block,
			mode,
		)
	case "restore":
		if !present {
			return zoxideBlockAbsent, nil
		}

		if !apply {
			return fmt.Sprintf(
				"Remove from %q:\n%s",
				path,
				block,
			), nil
		}

		return "Removed. Start a new shell.", replace(
			path,
			source[:start]+source[stop+len(end):],
			mode,
		)
	default:
		return "", errors.New("unknown zoxide operation")
	}
}

func shellStartup(
	ctx context.Context,
	shell string,
) (string, error) {
	home, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}

	var path string

	switch shell {
	case bashShell:
		path = filepath.Join(
			home,
			bashStartupFile,
		)
	case zshShell:
		dir := os.Getenv(zshConfigEnv)

		if !filepath.IsAbs(dir) {
			dir = home
		}

		path = filepath.Join(
			dir,
			zshStartupFile,
		)
	case fishShell:
		dir := os.Getenv(configHomeEnv)

		if !filepath.IsAbs(dir) {
			dir = filepath.Join(
				home,
				defaultConfigHome,
			)
		}

		path = filepath.Join(
			dir,
			fishShell,
			"config.fish",
		)
	case powerShellName:
		path, err = powerShellProfile(ctx)

		if err != nil {
			return "", err
		}
	default:
		return "", errors.New("unsupported shell")
	}

	return path, nil
}

func readStartup(path string) ([]byte, os.FileMode, error) {
	mode := os.FileMode(privateFileMode)
	info, err := os.Lstat(path)

	if err == nil {
		if !info.Mode().IsRegular() || info.Size() > 1<<20 {
			return nil, 0, errors.New("select a regular shell startup file under 1 MiB")
		}

		mode = info.Mode().Perm()
	} else if !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return nil, 0, err
	}

	// #nosec G304 -- The selected shell startup file was checked above.
	data, err := os.ReadFile(path)

	if err != nil && !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return nil, 0, err
	}

	if !utf8.Valid(data) || strings.ContainsRune(
		string(data),
		0,
	) {
		return nil, 0, errors.New("use a UTF-8 startup file")
	}

	return data, mode, nil
}

const (
	bashStartupFile     = ".bashrc"
	zshShell            = "zsh"
	zshConfigEnv        = "ZDOTDIR"
	zshStartupFile      = ".zshrc"
	configHomeEnv       = "XDG_CONFIG_HOME"
	defaultConfigHome   = ".config"
	powerShellName      = "powershell"
	zoxideBlockAbsent   = "No managed zoxide block."
	zoxideBlockModified = "review the modified zoxide block"
)

func zoxideBlockBounds(
	source,
	begin,
	end string,
) (int, int, error) {
	start, stop := strings.Index(
		source,
		begin,
	), strings.Index(
		source,
		end,
	)
	present := start >= 0

	if present != (stop >= 0) || (present && (stop < start || strings.Count(
		source,
		begin,
	)+strings.Count(
		source,
		end,
	) != 2 || (start > 0 && source[start-1] != '\n') || source[stop-1] != '\n')) {
		return 0, 0, errors.New("repair the malformed managed zoxide block")
	}

	return start, stop, nil
}

func startupNewline(source string) string {
	if strings.Contains(
		source,
		"\r\n",
	) {
		return "\r\n"
	}

	return "\n"
}
