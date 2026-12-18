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
	"bytes"
	"context"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"
)

const (
	bashShell            = "bash"
	fishShell            = "fish"
	privateFileMode      = 0o600
	privateDirectoryMode = 0o700
)

const (
	begin = "# >>> DiscreetFS completion >>>"
	end   = "# <<< DiscreetFS completion <<<"
)

func Install(
	ctx context.Context,
	root *cobra.Command,
	shell string,
) error {
	home, err := os.UserHomeDir()

	if err != nil {
		return errors.New("set a home directory for shell configuration")
	}

	var script bytes.Buffer
	var path string

	switch shell {
	case bashShell:
		err = root.GenBashCompletionV2(
			&script,
			true,
		)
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
		script.WriteString(
			"if ! (( $+functions[compdef] )); then " +
				"autoload -Uz compinit; compinit; fi\n",
		)
		err = root.GenZshCompletion(&script)
	case fishShell:
		config := os.Getenv(configHomeEnv)

		if !filepath.IsAbs(config) {
			config = filepath.Join(
				home,
				defaultConfigHome,
			)
		}

		path = filepath.Join(
			config,
			fishShell,
			"completions",
			"discreetfs.fish",
		)
		err = root.GenFishCompletion(
			&script,
			true,
		)
	case powerShellName:
		path, err = powerShellProfile(ctx)

		if err != nil {
			return err
		}

		err = root.GenPowerShellCompletionWithDesc(&script)
	default:
		return errors.New("select bash, zsh, fish, or powershell")
	}

	if err != nil {
		return errors.New("could not generate completion for the selected shell")
	}

	if err := writeBlock(
		path,
		script.String(),
	); err != nil {
		return err
	}

	if shell != bashShell {
		return nil
	}

	return installBashLogin(home)
}

func installBashLogin(home string) error {
	// Bash reads the first available login file.
	login := filepath.Join(
		home,
		".profile",
	)

	for _, name := range []string{".bash_profile", ".bash_login"} {
		candidate := filepath.Join(
			home,
			name,
		)

		if _, err := os.Stat(candidate); !errors.Is(
			err,
			os.ErrNotExist,
		) {
			login = candidate
			break
		}
	}

	return writeBlock(
		login,
		`if [ -n "${BASH_VERSION:-}" ] && [ -r "$HOME/.bashrc" ]; then
  case $- in *i*) complete -p discreetfs >/dev/null 2>&1 || . "$HOME/.bashrc";; esac
fi
`,
	)
}

func powerShellProfile(ctx context.Context) (string, error) {
	for _, shell := range []string{"pwsh", "powershell.exe"} {
		if _, err := exec.LookPath(shell); err != nil {
			continue
		}

		// #nosec G204 -- Only the fixed PowerShell executable names above are used.
		output, err := exec.CommandContext(
			ctx,
			shell,
			"-NoProfile",
			"-NonInteractive",
			"-Command",
			"[Console]::OutputEncoding = [Text.Encoding]::UTF8; "+
				"$PROFILE.CurrentUserAllHosts",
		).Output()
		path := strings.TrimSpace(string(output))

		if err == nil && filepath.IsAbs(path) && !strings.ContainsAny(
			path,
			"\r\n\x00",
		) {
			return path, nil
		}
	}

	return "", errors.New(
		"make PowerShell available on PATH so its user profile can be located",
	)
}

func writeBlock(
	path,
	script string,
) error {
	mode := os.FileMode(privateFileMode)
	// #nosec G703 -- The destination is selected from shell user configuration.
	info, err := os.Lstat(path)

	if err == nil {
		if !info.Mode().IsRegular() {
			return errors.New(
				"select a regular shell startup file before installing completion",
			)
		}

		mode = info.Mode().Perm()
	} else if !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return errors.New("check access to the shell startup file")
	}

	// #nosec G304 G703 -- The path is the selected shell's user configuration.
	previous, err := os.ReadFile(path)

	if err != nil && !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return errors.New("check read permissions on the shell startup file")
	}

	if bytes.Contains(
		previous,
		[]byte{0},
	) {
		return errors.New(
			"use a UTF-8 shell startup file for automatic completion installation",
		)
	}

	block := begin + "\n" + strings.TrimSuffix(
		script,
		"\n",
	) + "\n" + end
	source := string(previous)
	start, stop := strings.Index(
		source,
		begin,
	), strings.Index(
		source,
		end,
	)

	if start < 0 && stop < 0 {
		if source != "" && !strings.HasSuffix(
			source,
			"\n",
		) {
			source += "\n"
		}

		source += block + "\n"
	} else {
		if start < 0 || stop < start || strings.Count(
			source,
			begin,
		) != 1 || strings.Count(
			source,
			end,
		) != 1 {
			return errors.New(
				"repair the existing DiscreetFS completion block and retry",
			)
		}

		source = source[:start] + block + source[stop+len(end):]
	}

	if source == string(previous) {
		return nil
	}

	if err := replace(
		path,
		source,
		mode,
	); err != nil {
		return errors.New("check write permissions on the shell configuration directory")
	}

	return nil
}

func replace(
	path,
	source string,
	mode os.FileMode,
) (result error) {
	dir := filepath.Dir(path)

	// #nosec G703 -- The destination is selected from shell user configuration.
	if err := os.MkdirAll(
		dir,
		privateDirectoryMode,
	); err != nil {
		return err
	}

	file, err := os.CreateTemp(
		dir,
		".discreetfs-completion-*",
	)

	if err != nil {
		return err
	}

	defer func() {
		// #nosec G703 -- Only the temporary file created above is removed.
		if err := os.Remove(file.Name()); err != nil && !errors.Is(
			err,
			os.ErrNotExist,
		) {
			result = errors.Join(
				result,
				err,
			)
		}
	}()
	_, writeErr := file.WriteString(source)

	if err := errors.Join(
		writeErr,
		file.Chmod(mode),
		file.Close(),
	); err != nil {
		return err
	}

	// #nosec G703 -- The destination is selected from shell user configuration.
	return os.Rename(
		file.Name(),
		path,
	)
}
