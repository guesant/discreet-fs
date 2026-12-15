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

package inbound

import (
	"context"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type MountStarter interface {
	Start(
		ctx context.Context,
		config mount.Config,
		ready func() error,
	) error
}

type MountQueries interface {
	List(ctx context.Context) ([]mount.Active, error)
	Inspect(
		ctx context.Context,
		target string,
	) (mount.Active, error)
}

type MountStopper interface {
	Unmount(
		ctx context.Context,
		target string,
	) error
	UnmountAll(ctx context.Context) error
}

type MountReloader interface {
	Reload(
		ctx context.Context,
		target string,
	) error
}

type MountValidator interface {
	Validate(
		ctx context.Context,
		config mount.Config,
	) (mount.Config, error)
}
