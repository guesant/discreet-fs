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

package cli

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	profiletransfer "github.com/guesant/discreet-fs/src/internal/application/commands/profile"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const projectionPathArgs = 2

func newResolveCommand(
	query inbound.ProjectionPaths,
	profiles inbound.ProfileQueries,
	preview inbound.ProjectionPreview,
) *cobra.Command {
	var options projection.Options
	var structured bool
	var profile string
	cmd := &cobra.Command{
		Use:   "resolve [SOURCE] VIRTUAL_PATH",
		Short: "Resolve a virtual path to its original location",
		Args: profileArgs(
			projectionPathArgs,
			1,
		),
		PreRunE: validatePathProjection(&options),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			var path string
			var err error

			if cmd.Flags().Changed(profileCommandName) {
				path, err = resolveProfilePath(
					cmd,
					profiles,
					preview,
					profile,
					args[0],
				)

				if err != nil {
					return err
				}
			} else {
				path, err = query.Resolve(
					cmd.Context(),
					args[0],
					options,
					args[1],
				)
			}

			if err != nil {
				return &CommandError{
					Message: resolvePathErrorText,
					Cause:   err,
				}
			}

			if Redacted(cmd) {
				path = profiletransfer.Redacted
			}

			if structured {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(path)
			}

			_, err = fmt.Fprintln(
				cmd.OutOrStdout(),
				escapePath(path),
			)
			return err
		},
	}
	addProjectionFlags(
		cmd,
		&options,
	)
	cmd.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	addProfileFlag(
		cmd,
		&profile,
	)
	return cmd
}

func newFindCommand(
	query inbound.ProjectionPaths,
	profiles inbound.ProfileQueries,
	preview inbound.ProjectionPreview,
) *cobra.Command {
	var options projection.Options
	var structured bool
	var profile string
	cmd := &cobra.Command{
		Use:     "paths [SOURCE] DIRECTORY",
		Aliases: []string{"find"},
		Short:   "Find virtual paths for an original directory name",
		Args: profileArgs(
			projectionPathArgs,
			1,
		),
		PreRunE: validatePathProjection(&options),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			var paths []string
			var err error

			if cmd.Flags().Changed(profileCommandName) {
				paths, err = findProfilePath(
					cmd,
					profiles,
					preview,
					profile,
					args[0],
				)

				if err != nil {
					return err
				}
			} else {
				paths, err = query.Find(
					cmd.Context(),
					args[0],
					options,
					args[1],
				)
			}

			return writePaths(
				cmd,
				structured,
				paths,
				"could not find virtual paths",
				err,
			)
		},
	}
	addProjectionFlags(
		cmd,
		&options,
	)
	cmd.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	addProfileFlag(
		cmd,
		&profile,
	)
	return cmd
}

func newDiscoverCommand(
	query inbound.ProjectionPaths,
	profiles inbound.ProfileQueries,
	preview inbound.ProjectionPreview,
) *cobra.Command {
	var structured bool
	var profile string
	cmd := &cobra.Command{
		Use:   "discover [SOURCE]",
		Short: "List the source directories available for projection",
		Args: profileArgs(
			1,
			0,
		),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			var paths []string
			var err error

			if cmd.Flags().Changed(profileCommandName) {
				config, loadErr := mountProfile(
					cmd,
					profiles,
					profile,
				)

				if loadErr != nil {
					return loadErr
				}

				if config.Source != "" {
					config.Sources = []mount.Source{
						{Path: config.Source, Selector: "children"},
					}
					config.Source = ""
				}

				paths, err = preview.DiscoverConfig(
					cmd.Context(),
					config,
				)
			} else {
				paths, err = query.Discover(
					cmd.Context(),
					args[0],
				)
			}

			return writePaths(
				cmd,
				structured,
				paths,
				"could not discover source directories",
				err,
			)
		},
	}
	cmd.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	addProfileFlag(
		cmd,
		&profile,
	)
	return cmd
}

func writePaths(
	cmd *cobra.Command,
	structured bool,
	paths []string,
	message string,
	err error,
) error {
	if err != nil {
		return &CommandError{Message: message, Cause: err}
	}

	if Redacted(cmd) {
		for i := range paths {
			paths[i] = profiletransfer.Redacted
		}
	}

	if structured {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(paths)
	}

	for _, path := range paths {
		if _, err := fmt.Fprintln(
			cmd.OutOrStdout(),
			escapePath(path),
		); err != nil {
			return err
		}
	}

	return nil
}

func escapePath(path string) string {
	for _, char := range path {
		if !unicode.IsPrint(char) {
			return strconv.Quote(path)
		}
	}

	return path
}

func addProfileFlag(
	cmd *cobra.Command,
	name *string,
) {
	cmd.Flags().StringVar(
		name,
		profileCommandName,
		"",
		"Use a saved profile",
	)
}

func profileArgs(
	positional,
	saved int,
) cobra.PositionalArgs {
	return func(
		cmd *cobra.Command,
		args []string,
	) error {
		if cmd.Flags().Changed(profileCommandName) {
			return exactArgs(saved)(
				cmd,
				args,
			)
		}

		return exactArgs(positional)(
			cmd,
			args,
		)
	}
}

func resolveProfilePath(
	cmd *cobra.Command,
	profiles inbound.ProfileQueries,
	preview inbound.ProjectionPreview,
	profile,
	selected string,
) (string, error) {
	config, loadErr := mountProfile(
		cmd,
		profiles,
		profile,
	)

	if loadErr != nil {
		return "", loadErr
	}

	tree, buildErr := preview.PreviewConfig(
		cmd.Context(),
		config,
	)

	if buildErr != nil {
		return "", projectionError(buildErr)
	}

	virtual, pathErr := projection.RelativeVirtualPath(
		config.Target,
		selected,
	)

	if pathErr != nil {
		return "", &UsageError{cause: pathErr}
	}

	path, err := tree.Resolve(virtual)

	if err == nil && config.Source != "" {
		path, err = filepath.Abs(
			filepath.Join(
				config.Source,
				path,
			),
		)
	}

	if err != nil {
		return "", &CommandError{Message: resolvePathErrorText, Cause: err}
	}

	return path, nil
}

func findProfilePath(
	cmd *cobra.Command,
	profiles inbound.ProfileQueries,
	preview inbound.ProjectionPreview,
	profile,
	selected string,
) ([]string, error) {
	config, loadErr := mountProfile(
		cmd,
		profiles,
		profile,
	)

	if loadErr != nil {
		return nil, loadErr
	}

	directory := selected

	if !filepath.IsAbs(directory) {
		return nil, &UsageError{
			cause: errors.New("provide an absolute project path"),
		}
	}

	tree, buildErr := preview.PreviewConfig(
		cmd.Context(),
		config,
	)

	if buildErr != nil {
		return nil, projectionError(buildErr)
	}

	directory = filepath.Clean(directory)

	if canonical, evalErr := filepath.EvalSymlinks(directory); evalErr == nil {
		directory = canonical
	}

	if config.Source != "" {
		root, rootErr := filepath.EvalSymlinks(config.Source)

		if rootErr != nil {
			return nil, projectionError(rootErr)
		}

		relative, relErr := filepath.Rel(
			root,
			directory,
		)

		if relErr != nil ||
			strings.ContainsRune(
				relative,
				filepath.Separator,
			) {
			relative = "."
		}

		directory = relative
	}

	return tree.Find(directory), nil
}

const resolvePathErrorText = "could not resolve virtual path"

func validatePathProjection(options *projection.Options) cobra.PositionalArgs {
	return func(
		cmd *cobra.Command,
		_ []string,
	) error {
		return validateProjectionFlags(
			cmd,
			*options,
		)
	}
}
