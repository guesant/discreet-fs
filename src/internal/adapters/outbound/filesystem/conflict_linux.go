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
	"github.com/moby/sys/mountinfo"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func CheckMountConflict(target string) error {
	entries, err := mountinfo.GetMounts(
		func(info *mountinfo.Info) (bool, bool) {
			conflict := contains(
				target,
				info.Mountpoint,
			)
			return !conflict, conflict
		},
	)

	if err != nil {
		return err
	}

	if len(entries) != 0 {
		return mount.ErrMountBusy
	}

	return nil
}
