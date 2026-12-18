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

package mount

import (
	"context"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/application/ports/outbound"
)

type Reload struct {
	Queries inbound.MountQueries
	Control outbound.MountControl
}

func (r Reload) Reload(
	ctx context.Context,
	target string,
) error {
	active, err := r.Queries.Inspect(
		ctx,
		target,
	)

	if err != nil {
		return err
	}

	if active.State == "disconnected" {
		return mount.ErrDisconnected
	}

	return r.Control.Reload(
		ctx,
		active,
	)
}
