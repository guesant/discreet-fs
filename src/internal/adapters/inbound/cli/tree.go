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
	"io"

	profiletransfer "github.com/guesant/discreet-fs/src/internal/application/commands/profile"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

func newTreeCommand(
	query inbound.ProjectionPreview,
	profiles inbound.ProfileQueries,
) *cobra.Command {
	var profile string
	var options projection.Options
	var jsonOutput bool
	cmd := &cobra.Command{
		Use:   "tree [SOURCE]",
		Short: "Preview a source directory projection",
		Args: profileArgs(
			1,
			0,
		),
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

			var root *projection.Node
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

				root, err = query.PreviewConfig(
					cmd.Context(),
					config,
				)
			} else {
				root, err = query.Preview(
					cmd.Context(),
					args[0],
					options,
				)
			}

			if err != nil {
				return projectionError(err)
			}

			if Redacted(cmd) {
				root = hideTree(
					root,
					true,
				)
			}

			if jsonOutput {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(root)
			}

			return writeTree(
				cmd.OutOrStdout(),
				root.Children,
				"",
			)
		},
	}
	addProjectionFlags(
		cmd,
		&options,
	)
	cmd.Flags().BoolVar(
		&jsonOutput,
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

func addProjectionFlags(
	cmd *cobra.Command,
	options *projection.Options,
) {
	cmd.Flags().
		StringVar(
			(*string)(&options.Strategy),
			strategyFlag,
			"compact",
			"Projection strategy (compact, expanded, both)",
		)
	cmd.Flags().StringVar(
		&options.CompactName,
		compactNameFlag,
		"",
		"Root name for the compact projection",
	)
	cmd.Flags().StringVar(
		&options.ExpandedName,
		expandedNameFlag,
		"",
		"Root name for the expanded projection",
	)
}

func writeTree(
	out io.Writer,
	children []*projection.Node,
	indent string,
) error {
	for i, child := range children {
		branch, padding := "├── ", "│   "

		if i == len(children)-1 {
			branch, padding = "└── ", "    "
		}

		name := escapePath(child.Name)

		if _, err := fmt.Fprintf(
			out,
			"%s%s%s/\n",
			indent,
			branch,
			name,
		); err != nil {
			return err
		}

		if err := writeTree(
			out,
			child.Children,
			indent+padding,
		); err != nil {
			return err
		}
	}

	return nil
}

func validateProjectionFlags(
	cmd *cobra.Command,
	options projection.Options,
) error {
	for _, flag := range []string{strategyFlag, compactNameFlag, expandedNameFlag} {
		if cmd.Flags().Changed(flag) && cmd.Flags().Lookup(flag).Value.String() == "" {
			return &UsageError{
				cause: fmt.Errorf(
					"--%s cannot be empty",
					flag,
				),
			}
		}
	}

	if _, err := options.Validated(); err != nil {
		return &UsageError{cause: err}
	}

	return nil
}

func projectionError(err error) error {
	message := "could not build projection"

	if invalid, ok := errors.AsType[projection.TreeError](err); ok {
		message += ": " + invalid.Error()
	}

	return &CommandError{Message: message, Cause: err}
}

func hideTree(
	node *projection.Node,
	root bool,
) *projection.Node {
	copyNode := *node

	if !root {
		copyNode.Name = profiletransfer.Redacted
	}

	if node.Source != "" {
		copyNode.Source = profiletransfer.Redacted
		copyNode.RealPath = ""
	}

	copyNode.Children = nil

	for _, child := range node.Children {
		copyNode.Children = append(
			copyNode.Children,
			hideTree(
				child,
				false,
			),
		)
	}

	return &copyNode
}
