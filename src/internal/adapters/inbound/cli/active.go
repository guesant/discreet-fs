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
	"strconv"
	"text/tabwriter"

	profiletransfer "github.com/guesant/discreet-fs/src/internal/application/commands/profile"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func newListCommand(query inbound.MountQueries) *cobra.Command {
	var structured bool
	cmd := &cobra.Command{
		Use:   listCommandName,
		Short: "List active mounts",
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			active, err := query.List(cmd.Context())

			if err != nil {
				return &CommandError{Message: "could not list mounts", Cause: err}
			}

			if Redacted(cmd) {
				for i := range active {
					active[i] = hideActive(active[i])
				}
			}

			if structured {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(active)
			}

			const tabWidth, padding = 4, 2
			out := tabwriter.NewWriter(
				cmd.OutOrStdout(),
				0,
				tabWidth,
				padding,
				' ',
				0,
			)

			if _, err := fmt.Fprintln(
				out,
				"TARGET\tACCESS\tSTATE",
			); err != nil {
				return err
			}

			for _, item := range active {
				if _, err := fmt.Fprintf(
					out,
					"%s\t%s\t%s\n",
					strconv.Quote(item.Target),
					access(item),
					item.State,
				); err != nil {
					return err
				}
			}

			return out.Flush()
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

func newInspectCommand(query inbound.MountQueries) *cobra.Command {
	var structured bool
	cmd := &cobra.Command{
		Use:   "inspect TARGET",
		Short: "Inspect a mounted projection",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			active, err := query.Inspect(
				cmd.Context(),
				args[0],
			)

			if err != nil {
				return &CommandError{
					Message: couldNotInspectManagedMountText,
					Cause:   err,
				}
			}

			if Redacted(cmd) {
				active = hideActive(active)
			}

			if structured {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(active)
			}

			return writeMountInspection(
				cmd.OutOrStdout(),
				active,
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

func newUnmountCommand(stop inbound.MountStopper) *cobra.Command {
	var all bool
	cmd := &cobra.Command{
		Use:   "unmount [TARGET]",
		Short: "Unmount managed projections",
		Args: func(
			_ *cobra.Command,
			args []string,
		) error {
			if (all && len(args) != 0) || (!all && len(args) != 1) {
				return &UsageError{
					cause: errors.New("specify one mount point or --all"),
				}
			}

			return nil
		},
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			var err error

			if all {
				err = stop.UnmountAll(cmd.Context())
			} else {
				err = stop.Unmount(
					cmd.Context(),
					args[0],
				)
			}

			if err != nil {
				return &CommandError{
					Message: "could not unmount. " + mount.Recovery(err),
					Cause:   err,
				}
			}

			return nil
		},
	}
	cmd.Flags().BoolVar(
		&all,
		"all",
		false,
		"Unmount all managed projections",
	)
	return cmd
}

func access(item mount.Active) string {
	if item.ReadOnly {
		return readOnlyFlag
	}

	return "read-write"
}

func newReloadCommand(command inbound.MountReloader) *cobra.Command {
	return &cobra.Command{
		Use:   "reload TARGET",
		Short: "Refresh a mounted projection",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := command.Reload(
				cmd.Context(),
				args[0],
			); err != nil {
				return &CommandError{
					Message: "could not refresh. " + mount.Recovery(err),
					Cause:   err,
				}
			}

			return nil
		},
	}
}

func hideActive(active mount.Active) mount.Active {
	active.Target = profiletransfer.Redacted

	if active.Config != nil {
		config := profiletransfer.HideConfig(*active.Config)
		active.Config = &config
	}

	return active
}

const (
	couldNotInspectManagedMountText = "could not inspect managed mount"
)

func writeMountInspection(
	output io.Writer,
	active mount.Active,
) error {
	_, err := fmt.Fprintf(
		output,
		"Target: %q\nMount ID: %d\nAccess: %s\nState: %s\n",
		active.Target,
		active.ID,
		access(active),
		active.State,
	)

	if err != nil || active.Config == nil {
		return err
	}

	if active.Config.Source != "" {
		if _, err := fmt.Fprintf(
			output,
			"Source: %q\n",
			active.Config.Source,
		); err != nil {
			return err
		}
	}

	for _, source := range active.Config.Sources {
		if _, err := fmt.Fprintf(
			output,
			"Source (%s): %q\n",
			source.Selector,
			source.Path,
		); err != nil {
			return err
		}
	}

	_, err = fmt.Fprintf(
		output,
		"Strategy: %s\nExecution: %s\n",
		active.Config.Projection.Strategy,
		active.Config.Mode,
	)

	if err == nil && active.ProjectionStale {
		_, err = fmt.Fprintln(
			output,
			"Projection refresh failed. "+
				"Showing the last valid snapshot.",
		)
	}

	return err
}
