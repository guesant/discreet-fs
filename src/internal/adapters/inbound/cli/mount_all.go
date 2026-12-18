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
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/diagnostic"

	mountcommand "github.com/guesant/discreet-fs/src/internal/application/commands/mount"
	profile "github.com/guesant/discreet-fs/src/internal/application/commands/profile"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func newMountAllCommand(services Services) *cobra.Command {
	var readOnly bool
	cmd := &cobra.Command{
		Use:   "mount-all [NAME...]",
		Short: "Start saved profiles in the background",
		Args: func(
			_ *cobra.Command,
			args []string,
		) error {
			for _, name := range args {
				if err := mount.ValidateProfileName(name); err != nil {
					return &UsageError{cause: err}
				}
			}

			return nil
		},
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			ctx, stop := signal.NotifyContext(
				cmd.Context(),
				os.Interrupt,
				syscall.SIGTERM,
			)
			defer stop()

			var mounted, failed int
			err := mountcommand.Batch(
				ctx,
				services.Start,
				services.Profiles,
				args,
				readOnly,
				func(
					name string,
					err error,
				) error {
					if Redacted(cmd) {
						name = profile.Redacted
					}

					if err != nil {
						failed++
						entry := diagnostic.For(err)
						_, err := fmt.Fprintf(
							cmd.ErrOrStderr(),
							"%s: [%s] %s\n",
							name,
							entry.Code,
							entry.Hint,
						)
						return err
					}

					mounted++
					_, err = fmt.Fprintf(
						cmd.OutOrStdout(),
						"%s: mount ready\n",
						name,
					)
					return err
				},
			)

			if err != nil {
				return mountError(
					"could not complete batch mounting",
					err,
				)
			}

			if failed != 0 {
				return &CommandError{
					Message: fmt.Sprintf(
						"mounted %d; failed %d. See the profile "+
							"diagnostics above.",
						mounted,
						failed,
					),
				}
			}

			if mounted == 0 {
				_, err = fmt.Fprintln(
					cmd.OutOrStdout(),
					"No saved profiles. Create one with discreetfs "+
						"profile save.",
				)
			}

			return err
		},
	}
	cmd.Flags().BoolVar(
		&readOnly,
		readOnlyFlag,
		false,
		readOnlyFlagHelp,
	)
	return cmd
}
