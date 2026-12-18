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

package mountinfo

import (
	"context"
	"encoding/json"
	"errors"

	"golang.org/x/sys/unix"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Control struct{}

func (Control) Config(
	ctx context.Context,
	active mount.Active,
) (mount.Config, error) {
	if err := ctx.Err(); err != nil {
		return mount.Config{}, err
	}

	size, err := unix.Getxattr(
		active.Target,
		mount.ConfigAttribute,
		nil,
	)

	if errors.Is(
		err,
		unix.ENODATA,
	) {
		return mount.Config{}, mount.ErrInvalidMount
	}

	if err != nil {
		return mount.Config{}, err
	}

	if size == 0 || size > 64<<10 {
		return mount.Config{}, mount.ErrInvalidMount
	}

	buffer := make(
		[]byte,
		size,
	)
	length, err := unix.Getxattr(
		active.Target,
		mount.ConfigAttribute,
		buffer,
	)

	if err != nil {
		return mount.Config{}, err
	}

	var config mount.Config

	if err := json.Unmarshal(
		buffer[:length],
		&config,
	); err != nil {
		return mount.Config{}, mount.ErrInvalidMount
	}

	validated, err := config.Validated()

	if err != nil {
		return mount.Config{}, mount.ErrInvalidMount
	}

	return validated, nil
}

func (Control) Reload(
	ctx context.Context,
	active mount.Active,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	var response [1]byte
	length, err := unix.Getxattr(
		active.Target,
		mount.ReloadAttribute,
		response[:],
	)

	if err != nil {
		return err
	}

	if length != 1 || response[0] != '1' {
		return errors.New("mount returned an invalid reload response")
	}

	return nil
}

func (Control) Stale(
	ctx context.Context,
	active mount.Active,
) bool {
	if ctx.Err() != nil {
		return false
	}

	var response [1]byte
	count, err := unix.Getxattr(
		active.Target,
		mount.StatusAttribute,
		response[:],
	)
	return err == nil && count == 1 && response[0] == '1'
}
