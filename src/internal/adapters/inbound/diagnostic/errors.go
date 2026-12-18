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

package diagnostic

import (
	"context"
	"errors"
	"os"
	"syscall"

	profile "github.com/guesant/discreet-fs/src/internal/application/commands/profile"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

type Entry struct {
	Code string
	Hint string
}

var diagnostics = struct {
	generic, usage, busy, path, denied, missing, disconnected, noMount,
	timeout, canceled, projection, exists, profile, startup Entry
}{
	Entry{"DFS001", "Run discreetfs doctor and check the help for the command you ran."},
	Entry{"DFS002", "Check command arguments and options with discreetfs COMMAND --help."},
	Entry{"DFS003", "Use a free, empty mount point or unmount the existing filesystem first."},
	Entry{"DFS004", "Check that the source and mount point are accessible and disjoint."},
	Entry{"DFS005", "Check directory permissions and FUSE access with discreetfs doctor."},
	Entry{"DFS006", "Check that the requested path or profile exists."},
	Entry{"DFS007", "Unmount the disconnected projection and mount it again."},
	Entry{"DFS008", "Run discreetfs list and select a managed target."},
	Entry{"DFS009", "Run discreetfs doctor and check the mount list before retrying."},
	Entry{"DFS010", "Run the command again if you still want to complete the operation."},
	Entry{"DFS011", "Check the source names and projection options with discreetfs tree."},
	Entry{"DFS012", "Choose a destination name or file that does not already exist."},
	Entry{"DFS013", "Check the profile name and JSON format with discreetfs profile --help."},
	Entry{"DFS014", "Check FUSE and the source directories with discreetfs doctor."},
}

func For(err error) Entry {
	switch {
	case errors.Is(
		err,
		mount.ErrMountBusy,
	), errors.Is(
		err,
		syscall.EBUSY,
	):
		return diagnostics.busy
	case isType[mount.PathError](err):
		return diagnostics.path
	case errors.Is(
		err,
		os.ErrPermission,
	), errors.Is(
		err,
		mount.ErrMountPermission,
	):
		return diagnostics.denied
	case errors.Is(
		err,
		os.ErrNotExist,
	), errors.Is(
		err,
		mount.ErrMountMissing,
	):
		return diagnostics.missing
	case errors.Is(
		err,
		mount.ErrDisconnected,
	):
		return diagnostics.disconnected
	case errors.Is(
		err,
		mount.ErrNoManagedMount,
	):
		return diagnostics.noMount
	case errors.Is(
		err,
		context.DeadlineExceeded,
	):
		return diagnostics.timeout
	case errors.Is(
		err,
		context.Canceled,
	):
		return diagnostics.canceled
	case isType[projection.TreeError](err):
		return diagnostics.projection
	case errors.Is(
		err,
		os.ErrExist,
	):
		return diagnostics.exists
	case isType[profile.TransferError](err):
		return diagnostics.profile
	case errors.Is(
		err,
		mount.ErrMountStartup,
	):
		return diagnostics.startup
	default:
		return diagnostics.generic
	}
}

func isType[T error](err error) bool {
	_, ok := errors.AsType[T](err)
	return ok
}

func Usage() Entry { return diagnostics.usage }

func All() []Entry {
	return []Entry{
		diagnostics.generic,
		diagnostics.usage,
		diagnostics.busy,
		diagnostics.path,
		diagnostics.denied,
		diagnostics.missing,
		diagnostics.disconnected,
		diagnostics.noMount,
		diagnostics.timeout,
		diagnostics.canceled,
		diagnostics.projection,
		diagnostics.exists,
		diagnostics.profile,
		diagnostics.startup,
	}
}
