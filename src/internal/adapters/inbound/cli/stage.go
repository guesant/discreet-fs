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
	"os"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	profile "github.com/guesant/discreet-fs/src/internal/application/commands/profile"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	redactFlag    = "redact"
	duplicateArgs = 2
)

func Redacted(cmd *cobra.Command) bool {
	value, err := cmd.Flags().GetBool(redactFlag)
	return err == nil && value
}

func newOpenCommand(services Services) *cobra.Command {
	return &cobra.Command{
		Use:   "open TARGET",
		Short: "Open the mount in the file manager",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := desktop.Open(
				cmd.Context(),
				services.Active,
				args[0],
			); err != nil {
				return &CommandError{Message: err.Error(), Cause: err}
			}

			return nil
		},
	}
}

func newDoctorCommand(services Services) *cobra.Command {
	var structured bool
	command := &cobra.Command{
		Use:   "doctor [TARGET]",
		Short: "Check installation and mount health",
		Args:  optionalArgument,
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			var target string

			if len(args) > 0 {
				target = args[0]
			}

			checks := desktop.Doctor(
				cmd.Context(),
				services.Profiles,
				services.Active,
				target,
			)

			return reportCheckResults(
				cmd,
				checks,
				structured,
			)
		},
	}
	command.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	return command
}

func addProfileTransfer(
	group *cobra.Command,
	transfer profile.Transfer,
) {
	duplicate := &cobra.Command{
		Use:   "duplicate FROM TO",
		Short: "Copy a saved profile",
		Args:  exactArgs(duplicateArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			return transferError(
				transfer.Duplicate(
					cmd.Context(),
					args[0],
					args[1],
				),
			)
		},
	}
	var name, source, target, path string
	im := &cobra.Command{
		Use:   "import FILE",
		Short: "Import a profile JSON file or stdin (-)",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if args[0] == "-" {
				return transferError(
					transfer.Import(
						cmd.Context(),
						cmd.InOrStdin(),
						name,
						source,
						target,
					),
				)
			}

			return transferError(
				transfer.ImportFile(
					cmd.Context(),
					args[0],
					name,
					source,
					target,
				),
			)
		},
	}
	im.Flags().StringVar(
		&name,
		"name",
		"",
		"Override the profile name",
	)
	im.Flags().StringVar(
		&source,
		sourceFlag,
		"",
		"Override the source directory",
	)
	im.Flags().StringVar(
		&target,
		targetFlag,
		"",
		"Override the mount point",
	)
	ex := &cobra.Command{
		Use:   "export NAME",
		Short: "Export a saved profile as JSON",
		Args:  namedProfileArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			return transferError(
				transfer.Export(
					cmd.Context(),
					args[0],
					path,
					cmd.OutOrStdout(),
					Redacted(cmd),
				),
			)
		},
	}
	ex.Flags().StringVar(
		&path,
		outputText,
		"",
		"Write to a new file",
	)
	rename := &cobra.Command{
		Use:   "rename FROM TO",
		Short: "Rename a saved profile",
		Args:  exactArgs(duplicateArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			for _, name := range args {
				if err := mount.ValidateProfileName(name); err != nil {
					return &UsageError{cause: err}
				}
			}

			if err := desktop.CheckProfileRename(args[0]); err != nil {
				return &CommandError{Message: err.Error(), Cause: err}
			}

			return transferError(
				transfer.Commands.Rename(
					cmd.Context(),
					args[0],
					args[1],
				),
			)
		},
	}
	group.AddCommand(
		rename,
		duplicate,
		im,
		ex,
	)
}

func transferError(err error) error {
	return transferErrorWithFallback(
		err,
		"profile operation failed; check the profile name and file permissions",
	)
}

func transferErrorWithFallback(
	err error,
	message string,
) error {
	if err == nil {
		return nil
	}

	switch {
	case errors.Is(
		err,
		os.ErrExist,
	):
		message = "destination already exists; choose a new name or file"
	case errors.Is(
		err,
		os.ErrNotExist,
	):
		message = "profile or file unavailable; check the name or path"
	default:
		if safe, ok := errors.AsType[profile.TransferError](err); ok {
			message = safe.Error()
		}
	}

	return &CommandError{Message: message, Cause: err}
}

func writeChecks(
	cmd *cobra.Command,
	checks []desktop.Check,
	structured bool,
) error {
	if structured {
		if err := json.NewEncoder(cmd.OutOrStdout()).
			Encode(checks); err != nil {
			return err
		}
	} else {
		for _, check := range checks {
			if _, err := fmt.Fprintf(
				cmd.OutOrStdout(),
				"%s %s — %s\n",
				check.Status,
				check.Name,
				check.Message,
			); err != nil {
				return err
			}
		}
	}

	return nil
}

const (
	outputText = "output"
)
