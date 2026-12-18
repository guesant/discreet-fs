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
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type MountPaths struct{}

func (MountPaths) ValidateMountPaths(config mount.Config) (mount.Config, error) {
	var source string

	if len(config.Sources) == 0 {
		var err error
		source, err = absoluteDirectory(config.Source)

		if err != nil {
			return mount.Config{}, mount.PathError(
				sourceMustBeAnAccessibleDirectoryText,
			)
		}
	}

	target, err := absoluteDirectory(config.Target)

	if err != nil {
		if absolute, absErr := filepath.Abs(config.Target); absErr == nil {
			if conflict := CheckMountConflict(absolute); errors.Is(
				conflict,
				mount.ErrMountBusy,
			) {
				return mount.Config{}, conflict
			}
		}

		return mount.Config{}, mount.PathError(
			"mount point must be an accessible directory",
		)
	}

	if err := CheckMountConflict(target); err != nil {
		return mount.Config{}, err
	}

	if source != "" && sourceOverlap(
		source,
		target,
	) {
		return mount.Config{}, mount.PathError(sourceAndMountPointMustBeDisjointText)
	}

	// #nosec G304 -- The canonical mount point is verified as a directory above.
	dir, err := os.Open(target)

	if err != nil {
		return mount.Config{}, mount.PathError("cannot open mount point")
	}

	_, readErr := dir.Readdirnames(1)
	closeErr := dir.Close()

	if readErr == nil {
		return mount.Config{}, errors.Join(
			mount.ErrMountBusy,
			mount.PathError("mount point must be empty"),
		)
	}

	if !errors.Is(
		readErr,
		io.EOF,
	) {
		return mount.Config{}, mount.PathError("cannot read mount point")
	}

	if closeErr != nil {
		return mount.Config{}, mount.PathError("cannot close mount point")
	}

	config.Source, config.Target = source, target
	return config, nil
}

func absoluteDirectory(path string) (string, error) {
	path, err := filepath.Abs(path)

	if err != nil {
		return "", err
	}

	path, err = filepath.EvalSymlinks(path)

	if err != nil {
		return "", err
	}

	info, err := os.Stat(path)

	if err != nil {
		return "", err
	}

	if !info.IsDir() {
		return "", errors.New("path is not a directory")
	}

	return path, nil
}

func contains(
	parent,
	path string,
) bool {
	relative, err := filepath.Rel(
		parent,
		path,
	)
	return err == nil && relative != ".." && !strings.HasPrefix(
		relative,
		".."+string(filepath.Separator),
	)
}

const (
	sourceAndMountPointMustBeDisjointText = "source and mount point must be disjoint"
	sourceMustBeAnAccessibleDirectoryText = "source must be an accessible directory"
)
