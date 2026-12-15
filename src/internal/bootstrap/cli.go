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
	"errors"
	"fmt"
	"io"
	"log/slog"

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
	logger := slog.New(
		slog.NewTextHandler(
			diagnostics,
			nil,
		),
	)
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

	command := cli.New(
		services,
		func(
			input io.Reader,
			output io.Writer,
		) error {
			return tui.Run(
				tui.Services{
					Preview:     preview,
					Paths:       preview,
					Validate:    services.Validate,
					Reload:      services.Reload,
					Start:       services.Start,
					Active:      services.Active,
					Stop:        services.Stop,
					PreviewOnly: previewOnly,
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

	if usage, ok := errors.AsType[*cli.UsageError](err); ok {
		if _, err := fmt.Fprintln(
			diagnostics,
			usage,
		); err != nil {
			return 1
		}

		return usageExitCode
	}

	// Adapter errors can contain local paths. Report a fixed message at this boundary.
	if failure, ok := errors.AsType[*cli.CommandError](err); ok {
		logger.Error(failure.Message)
		return 1
	}

	logger.Error("terminal command failed")
	return 1
}
