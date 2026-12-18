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
	"os"
	"syscall"
)

// PathError describes a validation failure without including local paths.
type PathError string

func (e PathError) Error() string { return string(e) }

var (
	ErrInvalidMount    = errors.New("invalid mounted configuration")
	ErrDisconnected    = errors.New("mount is disconnected")
	ErrMountStartup    = errors.New("mount startup failed")
	ErrMountPermission = errors.New("mount permission denied")
	ErrMountBusy       = errors.New("mount point is busy")
	ErrMountMissing    = errors.New("mount resource is unavailable")
	ErrNoManagedMount  = errors.New("no managed mount at that target")
)

func StartupReason(err error) byte {
	switch {
	case errors.Is(
		err,
		ErrMountPermission,
	), errors.Is(
		err,
		os.ErrPermission,
	):
		return 'p'
	case errors.Is(
		err,
		ErrMountBusy,
	), errors.Is(
		err,
		syscall.EBUSY,
	):
		return 'b'
	case errors.Is(
		err,
		ErrMountMissing,
	), errors.Is(
		err,
		os.ErrNotExist,
	):
		return 'm'
	default:
		return 'f'
	}
}

func StartupFailure(reason byte) error {
	switch reason {
	case 'p':
		return ErrMountPermission
	case 'b':
		return ErrMountBusy
	case 'm':
		return ErrMountMissing
	default:
		return ErrMountStartup
	}
}

func Recovery(err error) string {
	var path PathError

	switch {
	case errors.As(
		err,
		&path,
	):
		return path.Error() + ". Use separate directories and an empty mount point."
	case errors.Is(
		err,
		ErrDisconnected,
	):
		return "Unmount the disconnected projection and mount it again."
	case errors.Is(
		err,
		ErrNoManagedMount,
	):
		return "Run discreetfs list and choose a managed target."
	case errors.Is(
		err,
		context.DeadlineExceeded,
	):
		return "Mount startup timed out. Run discreetfs doctor and list mounts."
	case errors.Is(
		err,
		context.Canceled,
	):
		return "Operation canceled."
	}

	switch StartupReason(err) {
	case 'p':
		return "Check directory and FUSE access. Run discreetfs doctor."
	case 'b':
		return "Run discreetfs usage TARGET, close files and applications using the " +
			"mount, then try again."
	case 'm':
		return "Check the directories and FUSE helper. Run discreetfs doctor."
	default:
		return "Run discreetfs doctor and check the selected mount or directories."
	}
}
