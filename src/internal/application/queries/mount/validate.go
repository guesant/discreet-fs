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
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Validation struct {
	Paths      outbound.MountPaths
	Projection inbound.ProjectionPreview
}

func (v Validation) Validate(
	ctx context.Context,
	config mount.Config,
) (mount.Config, error) {
	config, err := v.PathsOnly(config)

	if err != nil {
		return mount.Config{}, err
	}

	if _, err := v.Projection.Preview(
		ctx,
		config.Source,
		config.Projection,
	); err != nil {
		return mount.Config{}, err
	}

	return config, nil
}

func (v Validation) PathsOnly(config mount.Config) (mount.Config, error) {
	config, err := config.Validated()

	if err != nil {
		return mount.Config{}, err
	}

	return v.Paths.ValidateMountPaths(config)
}
