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

package profile

import (
	"context"

	"github.com/guesant/discreet-fs/src/internal/application/ports/outbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Queries struct {
	Store outbound.ProfileStore
}

func (q Queries) List(ctx context.Context) ([]string, error) {
	return q.Store.List(ctx)
}

func (q Queries) Get(
	ctx context.Context,
	name string,
) (mount.Profile, error) {
	if err := mount.ValidateProfileName(name); err != nil {
		return mount.Profile{}, err
	}

	return q.Store.Get(
		ctx,
		name,
	)
}
