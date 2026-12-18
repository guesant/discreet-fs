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
	"bufio"
	"errors"
	"fmt"
	"os"

	"golang.org/x/term"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
)

func nativeOutput(
	cmd *cobra.Command,
	output string,
	err error,
) error {
	if Redacted(cmd) {
		if err != nil {
			return &CommandError{
				Message: "Integration failed. Check the local output.",
				Cause:   err,
			}
		}

		output = "Integration operation completed. Details hidden."
	}

	if err != nil {
		return &CommandError{Message: err.Error(), Cause: err}
	}

	if output == "" {
		output = "Done."
	}

	_, err = fmt.Fprintln(
		cmd.OutOrStdout(),
		output,
	)
	return err
}

func nativeCommands(profiles inbound.ProfileQueries) []*cobra.Command {
	return []*cobra.Command{
		desktopCommands(profiles),
		systemdCommands(profiles),
		privacyCommands(profiles),
	}
}

func desktopCommands(profiles inbound.ProfileQueries) *cobra.Command {
	group := &cobra.Command{Use: "desktop", Short: "Manage Linux desktop integrations"}

	for _, action := range []string{generateAction, installAction, removeAction, statusAction} {
		var options desktop.EntryOptions
		command := &cobra.Command{
			Use: action + " ENTRY",
			Long: "Entries: launcher, icon, shortcut, dolphin, thunar, nemo, " +
				"nautilus, autostart.",
			Args: exactArgs(1),
			RunE: func(
				cmd *cobra.Command,
				args []string,
			) error {
				if args[0] == "shortcut" && options.Profile != "" &&
					(action == installAction || action == generateAction) {
					if _, err := profiles.Get(
						cmd.Context(),
						options.Profile,
					); err != nil {
						return nativeOutput(
							cmd,
							"",
							err,
						)
					}
				}

				output, err := desktop.Desktop(
					cmd.Context(),
					action,
					args[0],
					options,
				)
				return nativeOutput(
					cmd,
					output,
					err,
				)
			},
		}
		command.Flags().StringVar(
			&options.Profile,
			profileCommandName,
			"",
			"Create a shortcut for a saved profile",
		)
		command.Flags().StringVar(
			&options.Target,
			"target",
			"",
			"Create a shortcut for an absolute mount target",
		)

		if action == installAction || action == removeAction {
			addNativeConsent(
				command,
				&options.Apply,
			)
		}

		group.AddCommand(command)
	}

	var apply bool
	settings := &cobra.Command{
		Use:  "settings startup|search",
		Args: exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			output, err := desktop.Settings(
				cmd.Context(),
				args[0],
				apply,
			)
			return nativeOutput(
				cmd,
				output,
				err,
			)
		},
	}
	addNativeConsent(
		settings,
		&apply,
	)
	group.AddCommand(
		settings,
		desktopReportCommand(),
		&cobra.Command{
			Use:    "folder SOURCE",
			Hidden: true,
			Args:   exactArgs(1),
			RunE: func(
				cmd *cobra.Command,
				args []string,
			) error {
				return desktop.FolderAction(
					cmd.Context(),
					args[0],
				)
			},
		},
	)
	return group
}

func desktopReportCommand() *cobra.Command {
	return &cobra.Command{
		Use:    "report list|doctor",
		Hidden: true,
		Args:   exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			switch args[0] {
			case listCommandName, "doctor":
			default:
				return errors.New("select list or doctor")
			}

			report, _, err := cmd.Root().Find(args)

			if err != nil {
				return err
			}

			report.SetContext(cmd.Context())
			reportErr := report.RunE(
				report,
				nil,
			)

			input, ok := cmd.InOrStdin().(*os.File)

			if !ok || !term.IsTerminal(int(input.Fd())) {
				return reportErr
			}

			if reportErr != nil {
				if err := ReportError(
					cmd.ErrOrStderr(),
					reportErr,
					Redacted(cmd),
				); err != nil {
					return err
				}
			}

			if _, err := fmt.Fprintln(
				cmd.OutOrStdout(),
				"\nPress Enter to close.",
			); err != nil {
				return err
			}

			_, err = bufio.NewReader(input).ReadString('\n')
			return err
		},
	}
}

func systemdCommands(profiles inbound.ProfileQueries) *cobra.Command {
	units := &cobra.Command{Use: "systemd", Short: "Manage systemd user mount services"}
	actions := []string{
		generateAction,
		installAction,
		removeAction,
		statusAction,
		startAction,
		"stop",
		restartText,
		enableAction,
		"disable",
		logsText,
	}

	for _, action := range actions {
		var apply bool
		restart := "no"
		command := &cobra.Command{
			Use:  action + " PROFILE",
			Args: namedProfileArgs(1),
			RunE: func(
				cmd *cobra.Command,
				args []string,
			) error {
				switch action {
				case generateAction,
					installAction,
					startAction,
					"restart",
					enableAction:
					if _, err := profiles.Get(
						cmd.Context(),
						args[0],
					); err != nil {
						return nativeOutput(
							cmd,
							"",
							err,
						)
					}
				}

				output, err := desktop.Systemd(
					cmd.Context(),
					action,
					args[0],
					restart,
					apply,
				)
				return nativeOutput(
					cmd,
					output,
					err,
				)
			},
		}

		if action == generateAction || action == installAction {
			command.Flags().StringVar(
				&restart,
				"restart-policy",
				restart,
				"Process restart policy (no or on-failure)",
			)
		}

		switch action {
		case generateAction, statusAction, "logs":
		default:
			addNativeConsent(
				command,
				&apply,
			)
		}

		units.AddCommand(command)
	}

	return units
}

func addNativeConsent(
	command *cobra.Command,
	apply *bool,
) {
	command.Flags().BoolVar(
		apply,
		applyText,
		false,
		"Apply the change described in the preview",
	)
}

func privacyCommands(profiles inbound.ProfileQueries) *cobra.Command {
	privacy := &cobra.Command{Use: "privacy", Short: "Inspect and manage privacy integrations"}
	privacy.AddCommand(
		&cobra.Command{
			Use:  "detect",
			Args: noArgs,
			RunE: func(
				cmd *cobra.Command,
				_ []string,
			) error {
				return nativeOutput(
					cmd,
					desktop.PrivacyProviders(cmd.Context()),
					nil,
				)
			},
		},
	)

	for _, action := range []string{statusAction, "exclude", "restore"} {
		var profile, shell string
		var apply bool
		cmd := &cobra.Command{
			Use: action + " PROVIDER [SOURCE]",
			Args: cobra.RangeArgs(
				1,
				sourceArgumentLimit,
			),
			RunE: func(
				cmd *cobra.Command,
				args []string,
			) error {
				var path string

				switch {
				case profile != "" && len(args) == 1:
					saved, err := profiles.Get(
						cmd.Context(),
						profile,
					)

					if err != nil {
						return nativeOutput(
							cmd,
							"",
							err,
						)
					}

					if len(saved.Config.Sources) != 0 {
						return &UsageError{
							cause: errors.New(
								"provide an explicit path for " +
									"source privacy operations",
							),
						}
					}

					path = saved.Config.Source
				case profile == "" && len(args) == 2:
					path = args[1]
				default:
					return &UsageError{
						cause: errors.New(
							"specify a source directory or --profile",
						),
					}
				}

				output, err := desktop.Privacy(
					cmd.Context(),
					action,
					args[0],
					path,
					shell,
					apply,
				)
				return nativeOutput(
					cmd,
					output,
					err,
				)
			},
		}
		cmd.Flags().StringVar(
			&profile,
			"profile",
			"",
			"Use the profile source",
		)
		cmd.Flags().StringVar(
			&shell,
			privacyShellFlag,
			"",
			privacyShellHelp,
		)

		if action != statusAction {
			cmd.Flags().BoolVar(
				&apply,
				"apply",
				false,
				"Apply the displayed change",
			)
		}

		privacy.AddCommand(cmd)
	}

	addPrivacyStage(privacy)

	return privacy
}

const (
	sourceArgumentLimit = 2
	installAction       = "install"
	removeAction        = "remove"
	statusAction        = "status"
	generateAction      = "generate"
	startAction         = "start"
	enableAction        = "enable"
)

const (
	applyText   = "apply"
	logsText    = "logs"
	restartText = "restart"
)
