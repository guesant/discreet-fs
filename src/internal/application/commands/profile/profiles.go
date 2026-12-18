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
	"path/filepath"

	"github.com/guesant/discreet-fs/src/internal/application/ports/outbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Commands struct {
	Store outbound.ProfileStore
}

func (c Commands) Save(
	ctx context.Context,
	profile mount.Profile,
) error {
	return c.save(
		ctx,
		profile,
		false,
	)
}

func (c Commands) Create(
	ctx context.Context,
	profile mount.Profile,
) error {
	return c.save(
		ctx,
		profile,
		true,
	)
}

func (c Commands) save(
	ctx context.Context,
	profile mount.Profile,
	exclusive bool,
) error {
	if err := mount.ValidateProfileName(profile.Name); err != nil {
		return TransferError(err.Error())
	}

	config, err := profile.Config.WithProjectionDefaults()

	if err != nil {
		return TransferError(err.Error())
	}

	if config.Source != "" {
		config.Source, err = filepath.Abs(config.Source)

		if err != nil {
			return err
		}
	}

	config.Target, err = filepath.Abs(config.Target)

	if err != nil {
		return err
	}

	// Execution is selected explicitly at mount time.
	config.Mode = ""
	profile.Config = config

	if exclusive {
		return c.Store.Create(
			ctx,
			profile,
		)
	}

	return c.Store.Save(
		ctx,
		profile,
	)
}

func (c Commands) Rename(
	ctx context.Context,
	from,
	to string,
) error {
	for _, name := range []string{from, to} {
		if err := mount.ValidateProfileName(name); err != nil {
			return TransferError(err.Error())
		}
	}

	return c.Store.Rename(
		ctx,
		from,
		to,
	)
}

func (c Commands) Delete(
	ctx context.Context,
	name string,
) error {
	if err := mount.ValidateProfileName(name); err != nil {
		return err
	}

	return c.Store.Delete(
		ctx,
		name,
	)
}
