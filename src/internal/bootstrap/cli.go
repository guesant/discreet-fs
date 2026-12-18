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

package bootstrap

import (
	"context"
	"errors"
	"io"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/completion"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/cli"
	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/tui"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/config"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/filesystem"
	profilecommand "github.com/guesant/discreet-fs/src/internal/application/commands/profile"
	"github.com/guesant/discreet-fs/src/internal/application/queries"
	profilequery "github.com/guesant/discreet-fs/src/internal/application/queries/profile"
	projectionquery "github.com/guesant/discreet-fs/src/internal/application/queries/projection"
)

// Version is set by the packaging build.
var Version = "dev"

const usageExitCode = 2

func Execute(
	args []string,
	input io.Reader,
	output,
	diagnostics io.Writer,
) int {
	query := queries.HelloHandler{}
	preview := projectionquery.Handler{Discovery: filesystem.Discovery{}}
	profiles := config.Profiles{}
	services := cli.Services{
		Hello:           query,
		Preview:         preview,
		Paths:           preview,
		Profiles:        profilequery.Queries{Store: profiles},
		ProfileCommands: profilecommand.Commands{Store: profiles},
	}

	if code, handled := platformServices(
		&services,
		preview,
		args,
		input,
		output,
	); handled {
		return code
	}

	var command *cobra.Command
	command = cli.New(
		services,
		func(
			input io.Reader,
			output io.Writer,
		) error {
			private := cli.Redacted(command)
			var source, target string

			if !previewOnly {
				var err error
				source, err = command.Flags().GetString(cli.MountSourceFlag)

				if err != nil {
					return err
				}

				target, err = command.Flags().GetString(cli.ManageTargetFlag)

				if err != nil {
					return err
				}
			}

			return tui.Run(
				tui.Services{
					StartPrivate:  private,
					InitialSource: source,
					InitialTarget: target,
					Preview:       preview,
					Paths:         preview,
					Validate:      services.Validate,
					Reload:        services.Reload,
					Start:         services.Start,
					Active:        services.Active,
					Stop:          services.Stop,
					PreviewOnly:   previewOnly,
					Profiles:      services.Profiles,
					Transfer: profilecommand.Transfer{
						Commands: services.ProfileCommands,
						Queries:  services.Profiles,
					},
					InstallCompletion: func(
						ctx context.Context,
						shell string,
					) error {
						return completion.Install(
							ctx,
							command,
							shell,
						)
					},
				},
				input,
				output,
			)
		},
		Version,
		previewOnly,
	)
	command.SetArgs(args)
	command.SetIn(input)
	command.SetOut(output)
	command.SetErr(diagnostics)

	err := command.Execute()

	if err == nil {
		return 0
	}

	if writeErr := cli.ReportError(
		diagnostics,
		err,
		cli.Redacted(command),
	); writeErr != nil {
		return 1
	}

	if _, ok := errors.AsType[*cli.UsageError](err); ok {
		return usageExitCode
	}

	return 1
}
