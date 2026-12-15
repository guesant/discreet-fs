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

package fusefs

import (
	"errors"
	"os"

	native "github.com/moby/sys/mountinfo"
	"golang.org/x/sys/unix"
)

func lockMountPoint(target string) (*os.File, error) {
	// #nosec G304 -- Flock requires opening the directory before checking mounts.
	dir, err := os.Open(target)

	if err != nil {
		return nil, err
	}

	if err := unix.Flock(
		int(dir.Fd()),
		unix.LOCK_EX|unix.LOCK_NB,
	); err != nil {
		return nil, errors.Join(
			err,
			dir.Close(),
		)
	}

	entries, err := native.GetMounts(
		func(info *native.Info) (skip, stop bool) {
			return info.Mountpoint != target, info.Mountpoint == target
		},
	)

	if err != nil {
		return nil, errors.Join(
			err,
			dir.Close(),
		)
	}

	if len(entries) != 0 {
		return nil, errors.Join(
			errors.New("mount point already hosts a filesystem"),
			dir.Close(),
		)
	}

	return dir, nil
}
