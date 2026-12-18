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
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

// Audit checks the configured roots without writing to them. The symlink walk
// never descends into link targets and reports when its entry budget is reached.
func Audit(
	ctx context.Context,
	config mount.Config,
	mounted bool,
) []Check {
	var checks []Check

	if config.Source != "" {
		checks = append(
			checks,
			auditPath(
				ctx,
				"source",
				config.Source,
				!config.ReadOnly,
				false,
				true,
			)...,
		)
	}

	for i, source := range config.Sources {
		checks = append(
			checks,
			auditPath(
				ctx,
				fmt.Sprintf(
					"source-%d",
					i+1,
				),
				source.Path,
				!config.ReadOnly,
				source.Optional,
				true,
			)...,
		)
	}

	return append(
		checks,
		auditPath(
			ctx,
			"destination",
			config.Target,
			!mounted,
			false,
			false,
		)...,
	)
}

func auditPath(
	ctx context.Context,
	name,
	path string,
	write,
	optional,
	scan bool,
) []Check {
	resolved, err := filepath.EvalSymlinks(path)

	if err != nil {
		if optional && errors.Is(
			err,
			fs.ErrNotExist,
		) {
			if entry, err := os.Lstat(path); err == nil &&
				entry.Mode()&os.ModeSymlink != 0 {
				return []Check{
					{
						name + "-symlinks",
						warnText,
						"optional source is a dangling symbolic link",
					},
				}
			}

			return []Check{{name, checkSkipped, "optional source is missing"}}
		}

		return []Check{
			{
				name,
				Failed,
				"cannot resolve directory; check missing paths, permissions " +
					"and symbolic links",
			},
		}
	}

	info, err := os.Stat(resolved)

	if err != nil || !info.IsDir() {
		return []Check{{name, Failed, "path must resolve to an accessible directory"}}
	}

	var checks []Check

	if resolved != filepath.Clean(path) {
		checks = append(
			checks,
			Check{
				name + "-path",
				warnText,
				"configured path traverses a symbolic link",
			},
		)
	}

	allowed, supported := directoryAccess(
		resolved,
		write,
	)

	switch {
	case !supported:
		checks = append(
			checks,
			Check{
				name + "-permissions",
				checkSkipped,
				"effective permission check unavailable on this platform",
			},
		)
	case !allowed:
		message := "read and search access required"

		if write {
			message = "read, search and write access required"
		}

		checks = append(
			checks,
			Check{name + "-permissions", Failed, message},
		)
	default:
		checks = append(
			checks,
			Check{name + "-permissions", "ok", "required directory access available"},
		)
	}

	if scan {
		checks = append(
			checks,
			auditLinks(
				ctx,
				name,
				resolved,
			),
		)
	}

	return checks
}

func auditLinks(
	ctx context.Context,
	name,
	root string,
) Check {
	const entryLimit = 10000
	var entries, broken, outside, unreadable int
	stopped := errors.New("scan stopped")
	err := filepath.WalkDir(
		root,
		func(
			path string,
			entry fs.DirEntry,
			err error,
		) error {
			if ctx.Err() != nil || entries >= entryLimit {
				return stopped
			}

			entries++

			if err != nil {
				unreadable++
				return nil
			}

			if entry.Type()&os.ModeSymlink == 0 {
				return nil
			}

			resolved, err := filepath.EvalSymlinks(path)

			if err != nil {
				broken++
			} else if !inside(
				root,
				resolved,
			) {
				outside++
			}

			return nil
		},
	)
	result := Check{name + "-symlinks", "ok", "no problematic symbolic links found"}

	if err != nil || broken+outside+unreadable > 0 {
		result.Status = "warn"
		result.Message = fmt.Sprintf(
			"%d unresolved links, %d links outside the source, %d unreadable "+
				"entries; scan incomplete: %t",
			broken,
			outside,
			unreadable,
			err != nil || unreadable > 0,
		)
	}

	return result
}

func inside(
	root,
	path string,
) bool {
	relative, err := filepath.Rel(
		root,
		path,
	)
	return err == nil && filepath.IsLocal(relative)
}

const (
	mountUsageText = "mount-usage"
	warnText       = "warn"
)
