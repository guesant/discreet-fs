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
	"errors"
	"path/filepath"
	"syscall"

	"github.com/guesant/discreet-fs/src/internal/application/ports/outbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Active struct {
	Table   outbound.MountTable
	Control outbound.MountControl
}

func (a Active) List(ctx context.Context) ([]mount.Active, error) {
	return a.Table.List(ctx)
}

func (a Active) Inspect(
	ctx context.Context,
	target string,
) (mount.Active, error) {
	path, err := filepath.Abs(target)

	if err != nil {
		return mount.Active{}, err
	}

	mounts, err := a.List(ctx)

	if err != nil {
		return mount.Active{}, err
	}

	for _, active := range mounts {
		if active.Target == path {
			return a.details(
				ctx,
				active,
			), nil
		}
	}

	resolved, err := filepath.EvalSymlinks(path)

	if err == nil {
		for _, active := range mounts {
			if active.Target == resolved {
				return a.details(
					ctx,
					active,
				), nil
			}
		}
	}

	return mount.Active{}, mount.ErrNoManagedMount
}

func (a Active) details(
	ctx context.Context,
	active mount.Active,
) mount.Active {
	if active.State == mount.StateMounted {
		if config, err := a.Control.Config(
			ctx,
			active,
		); err == nil {
			active.Config = &config
			active.ProjectionStale = a.Control.Stale(
				ctx,
				active,
			)
		} else if errors.Is(
			err,
			syscall.ENOTCONN,
		) {
			active.State = mount.StateDisconnected
		} else if errors.Is(
			err,
			mount.ErrInvalidMount,
		) {
			active.State = mount.StateInvalid
		}
	}

	return active
}
