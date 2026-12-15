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
)

func (h Handler) Start(
	ctx context.Context,
	config mount.Config,
	ready func() error,
) error {
	if config.Mode == mount.Foreground {
		return h.Serve(
			ctx,
			config,
			ready,
		)
	}

	config, err := h.Validation.Validate(
		ctx,
		config,
	)

	if err != nil {
		return err
	}

	if err := h.Launcher.Start(
		ctx,
		config,
	); err != nil {
		return err
	}

	return ready()
}
