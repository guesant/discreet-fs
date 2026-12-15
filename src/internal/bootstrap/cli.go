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
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/fusefs"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/mountinfo"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/process"
	mountcommand "github.com/guesant/discreet-fs/src/internal/application/commands/mount"
	profilecommand "github.com/guesant/discreet-fs/src/internal/application/commands/profile"
	"github.com/guesant/discreet-fs/src/internal/application/queries"
	mountquery "github.com/guesant/discreet-fs/src/internal/application/queries/mount"
	profilequery "github.com/guesant/discreet-fs/src/internal/application/queries/profile"
	projectionquery "github.com/guesant/discreet-fs/src/internal/application/queries/projection"
)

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
	validator := mountquery.Validation{Paths: filesystem.MountPaths{}, Projection: preview}
	server := mountcommand.Handler{
		Validation: validator,
		Preview:    preview,
		Session:    fusefs.Session{},
		Launcher:   process.Launcher{},
	}

	if len(args) == 1 && args[0] == process.WorkerArgument {
		return runWorker(
			server,
			input,
			output,
		)
	}

	control := mountinfo.Control{}
	active := mountquery.Active{Table: mountinfo.Table{}, Control: control}
	reload := mountcommand.Reload{Queries: active, Control: control}
	stopper := mountcommand.Stop{Queries: active, Unmounter: mountinfo.Unmounter{}}
	profiles := config.Profiles{}
	command := cli.New(
		cli.Services{
			Hello:    query,
			Preview:  preview,
			Paths:    preview,
			Validate: validator,
			Start:    server,
			Active:   active,
			Stop:     stopper,
			Reload:   reload,
			Profiles: profilequery.Queries{
				Store: profiles,
			},
			ProfileCommands: profilecommand.Commands{Store: profiles},
		},
		func(
			input io.Reader,
			output io.Writer,
		) error {
			return tui.Run(
				tui.Services{
					Preview:  preview,
					Paths:    preview,
					Validate: validator,
					Reload:   reload,
					Start:    server,
					Active:   active,
					Stop:     stopper,
				},
				input,
				output,
			)
		},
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
