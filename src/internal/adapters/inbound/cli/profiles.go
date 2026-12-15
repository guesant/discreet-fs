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

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const profileSaveArgs = 3

func newProfileCommand(
	commands inbound.ProfileCommands,
	queries inbound.ProfileQueries,
) *cobra.Command {
	group := &cobra.Command{
		Use:   profileCommandName,
		Short: "Manage reusable mount configurations",
		Args:  noArgs,
	}
	var config mount.Config
	save := &cobra.Command{
		Use:   "save NAME SOURCE TARGET",
		Short: "Save a mount configuration",
		Args:  namedProfileArgs(profileSaveArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			profileConfig := config
			profileConfig.Source, profileConfig.Target = args[1], args[2]

			if err := validateProjectionFlags(
				cmd,
				profileConfig.Projection,
			); err != nil {
				return err
			}

			return profileError(
				"could not save mount profile",
				commands.Save(
					cmd.Context(),
					mount.Profile{Name: args[0], Config: profileConfig},
				),
			)
		},
	}
	addProjectionFlags(
		save,
		&config.Projection,
	)
	save.Flags().BoolVar(
		&config.ReadOnly,
		readOnlyFlag,
		false,
		readOnlyFlagHelp,
	)

	var structured bool
	list := &cobra.Command{
		Use:   listCommandName,
		Short: "List saved configurations",
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			profiles, err := queries.List(cmd.Context())

			if err != nil {
				return profileError(
					"could not list mount profiles",
					err,
				)
			}

			if structured {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(profiles)
			}

			for _, name := range profiles {
				if _, err := fmt.Fprintln(
					cmd.OutOrStdout(),
					name,
				); err != nil {
					return err
				}
			}

			return nil
		},
	}
	list.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	show := &cobra.Command{
		Use:   "show NAME",
		Short: "Show a saved mount configuration as JSON",
		Args:  namedProfileArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			profile, err := queries.Get(
				cmd.Context(),
				args[0],
			)

			if err != nil {
				return profileError(
					readProfileError,
					err,
				)
			}

			output := json.NewEncoder(cmd.OutOrStdout())
			output.SetIndent(
				"",
				"  ",
			)
			return output.Encode(profile)
		},
	}
	remove := &cobra.Command{
		Use:   "delete NAME",
		Short: "Delete a saved mount configuration",
		Args:  namedProfileArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			return profileError(
				"could not delete mount profile",
				commands.Delete(
					cmd.Context(),
					args[0],
				),
			)
		},
	}
	group.AddCommand(
		save,
		list,
		show,
		remove,
	)
	return group
}

func namedProfileArgs(count int) cobra.PositionalArgs {
	validateCount := exactArgs(count)
	return func(
		cmd *cobra.Command,
		args []string,
	) error {
		if err := validateCount(
			cmd,
			args,
		); err != nil {
			return err
		}

		if err := mount.ValidateProfileName(args[0]); err != nil {
			return &UsageError{cause: err}
		}

		return nil
	}
}

func profileError(
	message string,
	err error,
) error {
	if err != nil {
		return &CommandError{Message: message, Cause: err}
	}

	return nil
}
