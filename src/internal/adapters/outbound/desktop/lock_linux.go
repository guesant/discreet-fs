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

package desktop

import (
	"errors"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/config"
)

func lockPrivacy() (func(), error) {
	return lockIntegration(privacyText)
}

func lockNative() (func(), error) {
	return lockIntegration("native")
}

func lockIntegration(name string) (func(), error) {
	dirs, err := config.Resolve()

	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(
		dirs.State,
		privateDirectoryMode,
	); err != nil {
		return nil, err
	}

	path := filepath.Join(
		dirs.State,
		name+".lock",
	)
	fd, err := unix.Open(
		path,
		unix.O_CREAT|unix.O_RDWR|unix.O_NOFOLLOW|unix.O_CLOEXEC,
		privateFileMode,
	)

	if err != nil {
		return nil, err
	}

	if err := unix.Flock(
		fd,
		unix.LOCK_EX|unix.LOCK_NB,
	); err != nil {
		return nil, errors.Join(
			errors.New("integration configuration is busy. Try again shortly"),
			unix.Close(fd),
		)
	}

	// The descriptor is only used for locking. Closing it releases the lock.
	//nolint:errcheck // No data is written through the descriptor.
	return func() { _ = unix.Close(fd) }, nil
}
