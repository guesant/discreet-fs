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

package config

import (
	"errors"
	"os"
	"path/filepath"
)

const appDirectory = "discreetfs"

// Directories contains application paths. An empty Runtime means the session
// does not provide an absolute XDG_RUNTIME_DIR.
type Directories struct {
	Config  string
	State   string
	Cache   string
	Runtime string
}

// Resolve reads XDG settings without creating any directories.
func Resolve() (Directories, error) {
	return resolve(
		os.Getenv,
		os.UserHomeDir,
	)
}

func resolve(
	getenv func(string) string,
	homeDir func() (string, error),
) (Directories, error) {
	config := getenv("XDG_CONFIG_HOME")
	state := getenv("XDG_STATE_HOME")
	cache := getenv("XDG_CACHE_HOME")
	runtime := getenv("XDG_RUNTIME_DIR")

	if !filepath.IsAbs(config) || !filepath.IsAbs(state) || !filepath.IsAbs(cache) {
		home, err := homeDir()

		if err != nil || !filepath.IsAbs(home) {
			return Directories{}, errors.New(
				"an absolute home directory is required for XDG defaults",
			)
		}

		if !filepath.IsAbs(config) {
			config = filepath.Join(
				home,
				".config",
			)
		}

		if !filepath.IsAbs(state) {
			state = filepath.Join(
				home,
				".local",
				"state",
			)
		}

		if !filepath.IsAbs(cache) {
			cache = filepath.Join(
				home,
				".cache",
			)
		}
	}

	dirs := Directories{
		Config: filepath.Join(
			config,
			appDirectory,
		),
		State: filepath.Join(
			state,
			appDirectory,
		),
		Cache: filepath.Join(
			cache,
			appDirectory,
		),
	}

	if filepath.IsAbs(runtime) {
		dirs.Runtime = filepath.Join(
			runtime,
			appDirectory,
		)
	}

	return dirs, nil
}
