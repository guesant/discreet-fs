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
	"context"
	"fmt"
	"os"
	"path/filepath"

	"golang.org/x/sys/unix"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/mountinfo"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func currentShell(names []string) string {
	parent, err := os.Readlink(
		fmt.Sprintf(
			"/proc/%d/exe",
			os.Getppid(),
		),
	)

	if err != nil {
		return unknownText
	}

	return recognized(
		filepath.Base(parent),
		names,
	)
}

func directoryAccess(
	path string,
	write bool,
) (bool, bool) {
	mode := unix.R_OK | unix.X_OK

	if write {
		mode |= unix.W_OK
	}

	return unix.Faccessat(
		unix.AT_FDCWD,
		path,
		uint32(mode),
		unix.AT_EACCESS,
	) == nil, true
}

func usageCheck(
	ctx context.Context,
	item mount.Active,
) Check {
	usage, err := mountinfo.InspectUsage(
		ctx,
		item,
	)

	switch {
	case err != nil:
		return Check{mountUsageText, checkSkipped, "process usage could not be checked"}
	case len(usage.PIDs) > 0:
		return Check{mountUsageText, warnText, "mount is busy; run discreetfs usage TARGET"}
	case !usage.Complete:
		return Check{
			mountUsageText,
			infoText,
			"no users detected with partial process visibility",
		}
	default:
		return Check{"mount-usage", infoText, "no users detected in process scan"}
	}
}
