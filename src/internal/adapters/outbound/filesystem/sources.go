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

package filesystem

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"path/filepath"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

func (Discovery) Projects(
	ctx context.Context,
	sources []mount.Source,
	target string,
) ([]projection.Project, error) {
	if err := mount.ValidateSources(sources); err != nil {
		return nil, err
	}

	target, err := canonicalProjectTarget(target)

	if err != nil {
		return nil, err
	}

	projects := []projection.Project{}
	type owner struct {
		index int
		path  string
	}
	names := map[string]owner{}

	for index, source := range sources {
		err := scanSource(
			ctx,
			source,
			target,
			func(
				root,
				relative string,
			) error {
				if !selected(
					source.Include,
					relative,
					true,
				) ||
					selected(
						source.Exclude,
						relative,
						false,
					) {
					return nil
				}

				realPath := filepath.Join(
					root,
					filepath.FromSlash(relative),
				)
				name := filepath.Base(realPath)

				if alias, exists := source.Aliases[relative]; exists {
					name = alias
				}

				if previous, exists := names[name]; exists {
					if previous.path == realPath {
						return nil
					}

					return projection.TreeError(
						fmt.Sprintf(
							"duplicate virtual project name in "+
								"sources %d and %d",
							previous.index+1,
							index+1,
						),
					)
				}

				names[name] = owner{index, realPath}
				projects = append(
					projects,
					projection.Project{
						Name:     name,
						Source:   realPath,
						RealPath: realPath,
					},
				)
				return nil
			},
		)

		if err != nil {
			return nil, fmt.Errorf(
				"source %d: %w",
				index+1,
				err,
			)
		}
	}

	return projects, nil
}

func selected(
	patterns []string,
	name string,
	defaultValue bool,
) bool {
	for _, pattern := range patterns {
		if mount.MatchPattern(
			pattern,
			name,
		) {
			return true
		}
	}

	return len(patterns) == 0 && defaultValue
}

func sourceOverlap(
	root,
	target string,
) bool {
	return target != "" && (contains(
		root,
		target,
	) || contains(
		target,
		root,
	))
}

func scanSource(
	ctx context.Context,
	source mount.Source,
	target string,
	add func(
		string,
		string,
	) error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	root := filepath.Clean(source.Path)

	if sourceOverlap(
		root,
		target,
	) {
		return errors.New(sourceAndMountPointMustBeDisjointText)
	}

	canonical, err := absoluteDirectory(root)

	if err != nil {
		if !source.Optional || !errors.Is(
			err,
			fs.ErrNotExist,
		) {
			return errors.New(sourceMustBeAnAccessibleDirectoryText)
		}

		return validateOptionalSource(
			root,
			target,
		)
	}

	if sourceOverlap(
		canonical,
		target,
	) {
		return errors.New("source and mount point must be disjoint")
	}

	switch source.Selector {
	case "directory":
		return add(
			canonical,
			".",
		)
	case "children":
		names, err := (Discovery{}).Directories(
			ctx,
			canonical,
		)

		if err != nil {
			return errors.New(cannotEnumerateSourceDirectoriesText)
		}

		for _, name := range names {
			if err := add(
				canonical,
				name,
			); err != nil {
				return err
			}
		}
	default:
		return scanGlobSource(
			ctx,
			source,
			canonical,
			add,
		)
	}

	return nil
}

const (
	cannotEnumerateSourceDirectoriesText = "cannot enumerate source directories"
)

func validateOptionalSource(
	root,
	target string,
) error {
	for current := filepath.Dir(root); ; current = filepath.Dir(current) {
		resolved, resolveErr := filepath.EvalSymlinks(current)

		if resolveErr == nil {
			relative, relErr := filepath.Rel(
				current,
				root,
			)

			if relErr != nil ||
				sourceOverlap(
					filepath.Join(
						resolved,
						relative,
					),
					target,
				) {
				return errors.New(sourceAndMountPointMustBeDisjointText)
			}

			return nil
		}

		if !errors.Is(
			resolveErr,
			fs.ErrNotExist,
		) ||
			current == filepath.Dir(current) {
			return errors.New("cannot resolve optional source parent")
		}
	}
}

func scanGlobSource(
	ctx context.Context,
	source mount.Source,
	canonical string,
	add func(
		string,
		string,
	) error,
) error {
	return filepath.WalkDir(
		canonical,
		func(
			file string,
			entry fs.DirEntry,
			err error,
		) error {
			if err != nil {
				return errors.New("cannot enumerate source directories")
			}

			if err := ctx.Err(); err != nil {
				return err
			}

			if file == canonical || !entry.IsDir() {
				return nil
			}

			relative, err := filepath.Rel(
				canonical,
				file,
			)

			if err != nil {
				return errors.New("cannot determine project path")
			}

			relative = filepath.ToSlash(relative)
			match, descendants := mount.MatchSubtree(
				source.Pattern,
				relative,
			)

			if match {
				if err := add(
					canonical,
					relative,
				); err != nil {
					return err
				}
			}

			if !descendants {
				return filepath.SkipDir
			}

			return nil
		},
	)
}

func canonicalProjectTarget(target string) (string, error) {
	if target != "" {
		absolute, err := filepath.Abs(target)

		if err != nil {
			return "", errors.New("invalid mount point")
		}

		target = absolute

		if canonical, err := filepath.EvalSymlinks(target); err == nil {
			target = canonical
		}
	}

	return target, nil
}
