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
	"errors"
	"fmt"
	"os"
	"os/signal"
	"syscall"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/filesystem"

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
	var foreground, background, safe, temporary bool
	var profileName string
	cmd := &cobra.Command{
		Use:   "mount [SOURCE [TARGET]]",
		Short: "Mount a directory projection",
		Args: func(
			cmd *cobra.Command,
			args []string,
		) error {
			return mountArguments(
				cmd,
				args,
				temporary,
			)
		},
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if (safe || temporary) && background {
				return &UsageError{
					cause: errors.New(
						"--safe and --temporary require foreground " +
							"execution",
					),
				}
			}

			foreground := foreground || safe || temporary

			if foreground == background {
				return &UsageError{
					cause: errors.New(
						"select exactly one of " +
							"--foreground and --background",
					),
				}
			}

			var source string

			if len(args) != 0 {
				source = args[0]
			}

			requested, err := pathConfig(
				cmd,
				profiles,
				profileName,
				config,
				source,
			)

			if err != nil {
				return err
			}

			if len(args) == sourceTargetArgs {
				requested.Target = args[1]
			}

			requested.ReadOnly = requested.ReadOnly || safe
			requested.Mode = mount.Foreground

			if background {
				requested.Mode = mount.Background
			}

			if temporary {
				return filesystem.WithTemporaryMountPoint(
					requested.Source,
					func(target string) error {
						requested.Target = target
						return startMount(
							cmd,
							server,
							requested,
							true,
						)
					},
				)
			}

			return startMount(
				cmd,
				server,
				requested,
				false,
			)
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
	cmd.Flags().BoolVar(
		&safe,
		"safe",
		false,
		"Mount read-only in the foreground",
	)
	cmd.Flags().BoolVar(
		&temporary,
		"temporary",
		false,
		"Create a private mount point for this foreground session",
	)
	return cmd
}

func startMount(
	cmd *cobra.Command,
	server inbound.MountStarter,
	config mount.Config,
	temporary bool,
) error {
	validated, err := config.Validated()

	if err != nil {
		return &UsageError{cause: err}
	}

	ctx, stop := signal.NotifyContext(
		cmd.Context(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	err = server.Start(
		ctx,
		validated,
		func() error {
			if temporary && !Redacted(cmd) {
				if _, err := fmt.Fprintln(
					cmd.OutOrStdout(),
					escapePath(validated.Target),
				); err != nil {
					return err
				}
			}

			return reportMountReady(
				cmd,
				validated.Mode == mount.Foreground,
			)
		},
	)

	if err != nil {
		return mountError(
			"could not mount projection",
			err,
		)
	}

	return nil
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
	if treeError, ok := errors.AsType[projection.TreeError](err); ok {
		message += ": " + treeError.Error() +
			". Check the source directory names and projection options."
	} else {
		message += ". " + mount.Recovery(err)
	}

	return &CommandError{Message: message, Cause: err}
}

func reportMountReady(
	cmd *cobra.Command,
	foreground bool,
) error {
	if foreground {
		if err := desktop.NotifyReady(); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintln(
		cmd.OutOrStdout(),
		"Mount ready",
	)
	return err
}

func mountArguments(
	cmd *cobra.Command,
	args []string,
	temporary bool,
) error {
	if temporary && !cmd.Flags().Changed(profileCommandName) {
		return exactArgs(1)(
			cmd,
			args,
		)
	}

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
}
