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

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

// Batch starts profiles independently in order and reports each result.
func Batch(
	ctx context.Context,
	starter inbound.MountStarter,
	profiles inbound.ProfileQueries,
	names []string,
	safe bool,
	report func(
		string,
		error,
	) error,
) error {
	if len(names) == 0 {
		var err error
		names, err = profiles.List(ctx)

		if err != nil {
			return err
		}
	}

	seen := make(map[string]bool)

	for _, name := range names {
		if err := ctx.Err(); err != nil {
			return err
		}

		if seen[name] {
			continue
		}

		seen[name] = true

		saved, err := profiles.Get(
			ctx,
			name,
		)

		if err == nil {
			saved.Config.Mode = mount.Background
			saved.Config.ReadOnly = saved.Config.ReadOnly || safe
			err = starter.Start(
				ctx,
				saved.Config,
				func() error { return nil },
			)
		}

		if err := report(
			name,
			err,
		); err != nil {
			return err
		}
	}

	return nil
}
