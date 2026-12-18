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
	"errors"
	"os"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

// WithTemporaryMountPoint creates a private directory for a foreground session.
func WithTemporaryMountPoint(
	source string,
	use func(target string) error,
) (result error) {
	parent, err := absoluteDirectory(os.TempDir())

	if err != nil {
		return mount.PathError("temporary directory is unavailable. Check TMPDIR")
	}

	if source != "" {
		original, err := absoluteDirectory(source)

		if err != nil {
			return mount.PathError(sourceMustBeAnAccessibleDirectoryText)
		}

		if contains(
			original,
			parent,
		) {
			return mount.PathError(
				"temporary directory overlaps the source. Set TMPDIR to a " +
					"separate directory",
			)
		}
	}

	target, err := os.MkdirTemp(
		parent,
		"discreetfs-*",
	)

	if err != nil {
		return err
	}

	defer func() {
		if err := os.Remove(target); err != nil && !errors.Is(
			err,
			os.ErrNotExist,
		) {
			result = errors.Join(
				result,
				mount.PathError("could not remove the temporary mount point"),
			)
		}
	}()
	return use(target)
}
