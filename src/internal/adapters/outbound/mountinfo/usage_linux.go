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
	"bufio"
	"context"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strconv"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type Usage struct {
	PIDs     []int
	Complete bool
}

// InspectUsage looks for open descriptors and process directories in /proc.
// Unreadable processes make the result partial. The kernel still decides
// whether the mount can be unmounted.
func InspectUsage(
	ctx context.Context,
	active mount.Active,
) (Usage, error) {
	if err := Verify(active); err != nil {
		return Usage{}, err
	}

	processes, err := os.ReadDir(procText)

	if err != nil {
		return Usage{}, err
	}

	result := Usage{PIDs: []int{}, Complete: true}
	namespace, err := os.Readlink("/proc/self/ns/mnt")

	if err != nil {
		return Usage{}, err
	}

	for _, process := range processes {
		if err := ctx.Err(); err != nil {
			return Usage{}, err
		}

		pid, err := strconv.Atoi(process.Name())

		if err != nil {
			continue
		}

		used, readable := processUses(
			filepath.Join(
				"/proc",
				process.Name(),
			),
			namespace,
			active,
		)
		result.Complete = result.Complete && readable

		if used {
			result.PIDs = append(
				result.PIDs,
				pid,
			)
		}
	}

	return result, Verify(active)
}

func processUses(
	path,
	namespace string,
	active mount.Active,
) (bool, bool) {
	entries, err := os.ReadDir(
		filepath.Join(
			path,
			fdinfoText,
		),
	)

	if err != nil {
		return false, errors.Is(
			err,
			fs.ErrNotExist,
		)
	}

	readable := true

	for _, entry := range entries {
		// #nosec G304 -- Reads procfs fdinfo for a numeric process under the procfs root.
		file, err := os.Open(
			filepath.Join(
				path,
				"fdinfo",
				entry.Name(),
			),
		)

		if err != nil {
			readable = readable && errors.Is(
				err,
				fs.ErrNotExist,
			)
			continue
		}

		found, scanned := hasMountID(
			file,
			active.ID,
		)
		scanned = file.Close() == nil && scanned

		if found {
			return true, readable
		}

		readable = readable && scanned
	}

	current, err := os.Readlink(
		filepath.Join(
			path,
			"ns/mnt",
		),
	)

	if err != nil {
		return false, readable && errors.Is(
			err,
			fs.ErrNotExist,
		)
	}

	if current != namespace {
		return false, false
	}

	for _, name := range []string{"cwd", "root", "exe"} {
		local, err := os.Readlink(
			filepath.Join(
				path,
				name,
			),
		)

		if err != nil {
			readable = readable && errors.Is(
				err,
				fs.ErrNotExist,
			)
			continue
		}

		local = strings.TrimSuffix(
			local,
			" (deleted)",
		)
		relative, err := filepath.Rel(
			active.Target,
			local,
		)

		if err == nil && filepath.IsLocal(relative) {
			return true, readable
		}
	}

	return false, readable
}

func hasMountID(
	file *os.File,
	id int,
) (bool, bool) {
	lines := bufio.NewScanner(file)

	for lines.Scan() {
		if value, ok := strings.CutPrefix(
			lines.Text(),
			"mnt_id:",
		); ok {
			return strings.TrimSpace(value) == strconv.Itoa(id), true
		}
	}

	return false, false
}

const (
	procText   = "/proc"
	fdinfoText = "fdinfo"
)
