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

package filesystem

import (
	"context"
	"errors"
	"fmt"
	"os"
	"path/filepath"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func SuggestMountPoint(
	ctx context.Context,
	name,
	source string,
) (string, error) {
	if err := mount.ValidateProfileName(name); err != nil {
		return "", err
	}

	home, err := suggestedParent(source)

	if err != nil {
		return "", err
	}

	for suffix := 0; ; suffix++ {
		if err := ctx.Err(); err != nil {
			return "", err
		}

		candidate := filepath.Join(
			home,
			name,
		)

		if suffix != 0 {
			candidate = fmt.Sprintf(
				"%s-%d",
				candidate,
				suffix,
			)
		}

		_, err := os.Lstat(candidate)

		if errors.Is(
			err,
			os.ErrNotExist,
		) {
			return candidate, nil
		}

		if err != nil {
			return "", err
		}
	}
}

func suggestedParent(source string) (string, error) {
	home, err := os.UserHomeDir()

	if err != nil {
		return "", err
	}

	home, err = absoluteDirectory(home)

	if err != nil || source == "" {
		return home, err
	}

	source, err = absoluteDirectory(source)

	if err != nil {
		return "", err
	}

	if !contains(
		source,
		home,
	) {
		return home, nil
	}

	temp, err := absoluteDirectory(os.TempDir())

	if err != nil {
		return "", err
	}

	if contains(
		source,
		temp,
	) {
		return "", mount.PathError("home and temporary directories overlap the source")
	}

	return temp, nil
}
