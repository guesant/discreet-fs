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

	profiletransfer "github.com/guesant/discreet-fs/src/internal/application/commands/profile"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func newValidateCommand(
	validator inbound.MountValidator,
	profiles inbound.ProfileQueries,
) *cobra.Command {
	var profile string
	var flags mount.Config
	cmd := &cobra.Command{
		Use:   "validate [SOURCE TARGET]",
		Short: "Validate and print mount configuration without mounting",
		Args: profileArgs(
			sourceTargetArgs,
			0,
		),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := validateProjectionFlags(
				cmd,
				flags.Projection,
			); err != nil {
				return err
			}

			config := flags

			if cmd.Flags().Changed(profileCommandName) {
				saved, err := mountProfile(
					cmd,
					profiles,
					profile,
				)

				if err != nil {
					return err
				}

				config = saved
			} else {
				config.Source, config.Target = args[0], args[1]
			}

			config.Mode = mount.Foreground

			if _, err := config.Validated(); err != nil {
				return &UsageError{cause: err}
			}

			validated, err := validator.Validate(
				cmd.Context(),
				config,
			)

			if err != nil {
				return mountError(
					"could not validate mount configuration",
					err,
				)
			}

			validated.Mode = ""

			if Redacted(cmd) {
				validated = profiletransfer.HideConfig(validated)
			}

			return json.NewEncoder(cmd.OutOrStdout()).Encode(validated)
		},
	}
	addProjectionFlags(
		cmd,
		&flags.Projection,
	)
	cmd.Flags().BoolVar(
		&flags.ReadOnly,
		readOnlyFlag,
		false,
		"Check configuration for a read-only mount",
	)
	addProfileFlag(
		cmd,
		&profile,
	)
	return cmd
}
