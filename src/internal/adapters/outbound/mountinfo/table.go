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

package mountinfo

import (
	"context"
	"errors"
	"os"
	"sort"
	"strings"
	"syscall"

	native "github.com/moby/sys/mountinfo"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Table struct{}

func (Table) List(ctx context.Context) ([]mount.Active, error) {
	entries, err := native.GetMounts(
		func(info *native.Info) (skip, stop bool) {
			return info.FSType != "fuse."+mount.FilesystemName ||
				info.Source != mount.FilesystemName, false
		},
	)

	if err != nil {
		return nil, err
	}

	active := make(
		[]mount.Active,
		0,
		len(entries),
	)

	for _, entry := range entries {
		if err := ctx.Err(); err != nil {
			return nil, err
		}

		state := "mounted"

		if _, err := os.Stat(entry.Mountpoint); errors.Is(
			err,
			syscall.ENOTCONN,
		) {
			state = "disconnected"
		}

		active = append(
			active,
			mount.Active{
				ID:     entry.ID,
				Target: entry.Mountpoint,
				State:  state,
				ReadOnly: strings.Contains(
					","+entry.Options+",",
					",ro,",
				),
			},
		)
	}

	sort.Slice(
		active,
		func(
			i,
			j int,
		) bool {
			return active[i].Target < active[j].Target
		},
	)
	return active, nil
}
