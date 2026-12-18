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
	"errors"
	"os"
	"os/exec"
	"strings"

	native "github.com/moby/sys/mountinfo"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Unmounter struct{}

func (Unmounter) Unmount(
	ctx context.Context,
	active mount.Active,
) error {
	if err := Verify(active); err != nil {
		return err
	}

	// #nosec G204 -- The helper is fixed and the verified target follows the option terminator.
	command := exec.CommandContext(
		ctx,
		"fusermount3",
		"-u",
		"--",
		active.Target,
	)
	command.Env = append(
		os.Environ(),
		"LC_ALL=C",
	)
	output, err := command.CombinedOutput()

	if err != nil && strings.Contains(
		string(output),
		"Device or resource busy",
	) {
		return mount.ErrMountBusy
	}

	if err != nil && ctx.Err() != nil {
		return ctx.Err()
	}

	return err
}

// Verify checks that the managed mount still occupies the target.
func Verify(active mount.Active) error {
	entries, err := native.GetMounts(
		func(info *native.Info) (skip, stop bool) {
			return info.Mountpoint != active.Target, false
		},
	)

	if err != nil {
		return err
	}

	// Decline to unmount if the mount has changed or another filesystem
	// obscures it since it was discovered.
	if len(entries) != 1 || entries[0].ID != active.ID ||
		entries[0].FSType != "fuse."+mount.FilesystemName ||
		entries[0].Source != mount.FilesystemName {
		return errors.New("managed mount changed or is covered")
	}

	return nil
}
