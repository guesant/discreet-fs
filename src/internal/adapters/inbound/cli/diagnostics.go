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
	_ "embed"
	"errors"
	"fmt"
	"io"
	"strings"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/diagnostic"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

//go:embed discreetfs.1
var manual string

// ReportError prints actionable diagnostics without exposing raw adapter errors.
func ReportError(
	output io.Writer,
	err error,
	redacted bool,
) error {
	entry := diagnostic.For(err)
	usage, isUsage := errors.AsType[*UsageError](err)

	if isUsage {
		entry = diagnostic.Usage()
	}

	if !redacted {
		var message string
		failure, isCommandFailure := errors.AsType[*CommandError](err)
		pathFailure, isPathFailure := errors.AsType[mount.PathError](err)

		switch {
		case isUsage:
			message = escapePath(usage.Error())
		case isCommandFailure:
			message = failure.Message
		case isPathFailure:
			message = pathFailure.Error()
		}

		if message != "" {
			if _, err := fmt.Fprintln(
				output,
				message,
			); err != nil {
				return err
			}
		}
	}

	_, err = fmt.Fprintf(
		output,
		"[%s] %s Run discreetfs errors %s for offline help.\n",
		entry.Code,
		entry.Hint,
		entry.Code,
	)
	return err
}

func newDiagnosticsCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "errors [CODE]",
		Short: "Look up error codes and recovery steps offline",
		Args:  optionalArgument,
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			for _, entry := range diagnostic.All() {
				if len(args) != 0 && !strings.EqualFold(
					entry.Code,
					args[0],
				) {
					continue
				}

				if _, err := fmt.Fprintf(
					cmd.OutOrStdout(),
					"%s  %s\n",
					entry.Code,
					entry.Hint,
				); err != nil {
					return err
				}

				if len(args) != 0 {
					_, err := fmt.Fprintln(
						cmd.OutOrStdout(),
						"See also: discreetfs manual | man -l -",
					)
					return err
				}
			}

			if len(args) != 0 {
				return &UsageError{
					cause: errors.New(
						"unknown error code; run discreetfs errors to " +
							"list codes",
					),
				}
			}

			return nil
		},
	}
}

func newManualCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "manual",
		Short: "Print the bundled manual page in roff format",
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			_, err := io.WriteString(
				cmd.OutOrStdout(),
				manual,
			)
			return err
		},
	}
}

func optionalArgument(
	cmd *cobra.Command,
	args []string,
) error {
	if err := cobra.MaximumNArgs(1)(
		cmd,
		args,
	); err != nil {
		return &UsageError{cause: err}
	}

	return nil
}
