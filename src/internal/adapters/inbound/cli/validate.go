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

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func newValidateCommand(validator inbound.MountValidator) *cobra.Command {
	config := mount.Config{Mode: mount.Foreground}
	cmd := &cobra.Command{
		Use:   "validate SOURCE TARGET",
		Short: "Validate and print mount configuration without mounting",
		Args:  exactArgs(sourceTargetArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := validateProjectionFlags(
				cmd,
				config.Projection,
			); err != nil {
				return err
			}

			config.Source, config.Target = args[0], args[1]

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
			return json.NewEncoder(cmd.OutOrStdout()).Encode(validated)
		},
	}
	addProjectionFlags(
		cmd,
		&config.Projection,
	)
	cmd.Flags().BoolVar(
		&config.ReadOnly,
		readOnlyFlag,
		false,
		"Check configuration for a read-only mount",
	)
	return cmd
}
