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
	"context"
	"encoding/json"
	"math"
	"syscall"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func (n *synthetic) Getxattr(
	ctx context.Context,
	name string,
	dest []byte,
) (uint32, syscall.Errno) {
	if len(n.path) != 0 {
		return 0, syscall.ENODATA
	}

	switch name {
	case mount.ConfigAttribute:
		data, err := json.Marshal(n.projection.config)

		if err != nil {
			return 0, syscall.EIO
		}

		length := uint64(len(data))

		if length > math.MaxUint32 {
			return 0, syscall.EOVERFLOW
		}

		size := uint32(length)

		if len(dest) == 0 {
			return size, 0
		}

		if len(dest) < len(data) {
			return size, syscall.ERANGE
		}

		copy(
			dest,
			data,
		)
		return size, 0
	case mount.StatusAttribute:
		if len(dest) != 0 {
			dest[0] = '0'

			if n.projection.stale.Load() {
				dest[0] = '1'
			}
		}

		return 1, 0
	case mount.ReloadAttribute:
		if len(dest) > 0 {
			if err := n.projection.refresh(ctx); err != nil {
				return 0, syscall.EINVAL
			}

			dest[0] = '1'
		}

		return 1, 0
	default:
		return 0, syscall.ENODATA
	}
}
