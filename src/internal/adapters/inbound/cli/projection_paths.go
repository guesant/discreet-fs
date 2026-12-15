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
	"fmt"
	"strconv"
	"unicode"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const projectionPathArgs = 2

func newResolveCommand(query inbound.ProjectionPaths) *cobra.Command {
	var options projection.Options
	var structured bool
	cmd := &cobra.Command{
		Use:   "resolve SOURCE VIRTUAL_PATH",
		Short: "Resolve a virtual path to its original location",
		Args:  exactArgs(projectionPathArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := validateProjectionFlags(
				cmd,
				options,
			); err != nil {
				return err
			}

			path, err := query.Resolve(
				cmd.Context(),
				args[0],
				options,
				args[1],
			)

			if err != nil {
				return &CommandError{
					Message: "could not resolve virtual path",
					Cause:   err,
				}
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
	return cmd
}

func newFindCommand(query inbound.ProjectionPaths) *cobra.Command {
	var options projection.Options
	var structured bool
	cmd := &cobra.Command{
		Use:   "paths SOURCE DIRECTORY",
		Short: "Find virtual paths for an original directory name",
		Args:  exactArgs(projectionPathArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := validateProjectionFlags(
				cmd,
				options,
			); err != nil {
				return err
			}

			paths, err := query.Find(
				cmd.Context(),
				args[0],
				options,
				args[1],
			)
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
	return cmd
}

func newDiscoverCommand(query inbound.ProjectionPaths) *cobra.Command {
	var structured bool
	cmd := &cobra.Command{
		Use:   "discover SOURCE",
		Short: "List the source directories available for projection",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			paths, err := query.Discover(
				cmd.Context(),
				args[0],
			)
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
