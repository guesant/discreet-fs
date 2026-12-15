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

package outbound

import (
	"context"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

type MountPaths interface {
	ValidateMountPaths(config mount.Config) (mount.Config, error)
}

type MountSession interface {
	Serve(
		ctx context.Context,
		config mount.Config,
		build func(context.Context) (*projection.Node, error),
		ready func() error,
	) error
}

type MountLauncher interface {
	Start(
		ctx context.Context,
		config mount.Config,
	) error
}

type MountTable interface {
	List(ctx context.Context) ([]mount.Active, error)
}

type Unmounter interface {
	Unmount(
		ctx context.Context,
		active mount.Active,
	) error
}

type MountControl interface {
	Config(
		ctx context.Context,
		active mount.Active,
	) (mount.Config, error)
	Reload(
		ctx context.Context,
		active mount.Active,
	) error
	Stale(
		ctx context.Context,
		active mount.Active,
	) bool
}
