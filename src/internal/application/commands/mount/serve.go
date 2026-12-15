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
	"github.com/guesant/discreet-fs/src/internal/application/ports/outbound"
	mountquery "github.com/guesant/discreet-fs/src/internal/application/queries/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

type Handler struct {
	Validation mountquery.Validation
	Preview    inbound.ProjectionPreview
	Session    outbound.MountSession
	Launcher   outbound.MountLauncher
}

func (h Handler) Serve(
	ctx context.Context,
	config mount.Config,
	ready func() error,
) error {
	config, err := h.Validation.PathsOnly(config)

	if err != nil {
		return err
	}

	return h.Session.Serve(
		ctx,
		config,
		func(ctx context.Context) (*projection.Node, error) {
			return h.Preview.Preview(
				ctx,
				config.Source,
				config.Projection,
			)
		},
		ready,
	)
}
