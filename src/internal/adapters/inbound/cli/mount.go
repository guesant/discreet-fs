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
	"context"
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const sourceTargetArgs = 2

func newMountCommand(
	server inbound.MountStarter,
	profiles inbound.ProfileQueries,
) *cobra.Command {
	var config mount.Config
	var foreground, background bool
	var profileName string
	cmd := &cobra.Command{
		Use:   "mount [SOURCE TARGET]",
		Short: "Mount a directory projection",
		Args: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if cmd.Flags().Changed(profileCommandName) {
				return noArgs(
					cmd,
					args,
				)
			}

			return exactArgs(sourceTargetArgs)(
				cmd,
				args,
			)
		},
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if foreground == background {
				return &UsageError{
					cause: errors.New(
						"select exactly one of " +
							"--foreground and --background",
					),
				}
			}

			requested := config

			if cmd.Flags().Changed(profileCommandName) {
				saved, err := mountProfile(
					cmd,
					profiles,
					profileName,
				)

				if err != nil {
					return err
				}

				requested = saved
			} else {
				if err := validateProjectionFlags(
					cmd,
					requested.Projection,
				); err != nil {
					return err
				}

				requested.Source, requested.Target = args[0], args[1]
			}

			requested.Mode = mount.Foreground

			if background {
				requested.Mode = mount.Background
			}

			validated, err := requested.Validated()

			if err != nil {
				return &UsageError{cause: err}
			}

			ctx, stop := signal.NotifyContext(
				cmd.Context(),
				os.Interrupt,
				syscall.SIGTERM,
			)
			defer stop()

			if err := server.Start(
				ctx,
				validated,
				func() error {
					_, err := fmt.Fprintln(
						cmd.OutOrStdout(),
						"Mount ready",
					)
					return err
				},
			); err != nil {
				return mountError(
					"could not mount projection",
					err,
				)
			}

			return nil
		},
	}
	addProjectionFlags(
		cmd,
		&config.Projection,
	)
	cmd.Flags().StringVar(
		&profileName,
		profileCommandName,
		"",
		"Use a saved mount configuration",
	)
	cmd.Flags().BoolVar(
		&foreground,
		"foreground",
		false,
		"Serve the mount in this terminal",
	)
	cmd.Flags().BoolVar(
		&background,
		"background",
		false,
		"Serve the mount in an independent process",
	)
	cmd.Flags().BoolVar(
		&config.ReadOnly,
		readOnlyFlag,
		false,
		readOnlyFlagHelp,
	)
	return cmd
}

func mountProfile(
	cmd *cobra.Command,
	profiles inbound.ProfileQueries,
	name string,
) (mount.Config, error) {
	if err := mount.ValidateProfileName(name); err != nil {
		return mount.Config{}, &UsageError{cause: err}
	}

	for _, flag := range []string{
		strategyFlag,
		readOnlyFlag,
		compactNameFlag,
		expandedNameFlag,
	} {
		if cmd.Flags().Changed(flag) {
			return mount.Config{}, &UsageError{
				cause: fmt.Errorf(
					"--%s cannot be combined with --profile",
					flag,
				),
			}
		}
	}

	saved, err := profiles.Get(
		cmd.Context(),
		name,
	)
	return saved.Config, profileError(
		readProfileError,
		err,
	)
}

func mountError(
	message string,
	err error,
) error {
	var pathError mount.PathError
	var treeError projection.TreeError

	switch {
	case errors.As(
		err,
		&pathError,
	):
		message += ": " + pathError.Error()
	case errors.As(
		err,
		&treeError,
	):
		message += ": " + treeError.Error()
	case errors.Is(
		err,
		context.DeadlineExceeded,
	):
		message += ": startup timed out"
	case errors.Is(
		err,
		context.Canceled,
	):
		message += ": canceled"
	}

	return &CommandError{Message: message, Cause: err}
}
