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
	"io"
	"os"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
)

const (
	listCommandName    = "list"
	jsonFlag           = "json"
	jsonFlagHelp       = "Output JSON"
	readOnlyFlag       = "read-only"
	profileCommandName = "profile"
	readOnlyFlagHelp   = "Disallow writes through the mount"
	strategyFlag       = "strategy"
	compactNameFlag    = "compact-name"
	expandedNameFlag   = "expanded-name"
	readProfileError   = "could not read mount profile"
)

type Services struct {
	Hello           inbound.HelloQuery
	Preview         inbound.ProjectionPreview
	Paths           inbound.ProjectionPaths
	Validate        inbound.MountValidator
	Start           inbound.MountStarter
	Active          inbound.MountQueries
	Stop            inbound.MountStopper
	Reload          inbound.MountReloader
	Profiles        inbound.ProfileQueries
	ProfileCommands inbound.ProfileCommands
}

func New(
	services Services,
	runTUI func(
		io.Reader,
		io.Writer,
	) error,
) *cobra.Command {
	root := &cobra.Command{
		Use:           "discreetfs",
		Short:         "DiscreetFS terminal interface",
		Args:          noArgs,
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			input, inputOK := cmd.InOrStdin().(*os.File)
			output, outputOK := cmd.OutOrStdout().(*os.File)

			if !inputOK || !outputOK || !term.IsTerminal(int(input.Fd())) ||
				!term.IsTerminal(int(output.Fd())) {
				return &UsageError{
					cause: errors.New(
						"interactive terminal required. " +
							"Run discreetfs --help for commands",
					),
				}
			}

			return runTUI(
				input,
				output,
			)
		},
	}
	root.SetFlagErrorFunc(
		func(
			_ *cobra.Command,
			err error,
		) error {
			return &UsageError{cause: err}
		},
	)
	root.AddCommand(
		newHelloCommand(services.Hello),
		newTreeCommand(services.Preview),
		newResolveCommand(services.Paths),
		newFindCommand(services.Paths),
		newDiscoverCommand(services.Paths),
		newValidateCommand(services.Validate),
		newMountCommand(
			services.Start,
			services.Profiles,
		),
		newListCommand(services.Active),
		newInspectCommand(services.Active),
		newUnmountCommand(services.Stop),
		newReloadCommand(services.Reload),
		newProfileCommand(
			services.ProfileCommands,
			services.Profiles,
		),
	)
	return root
}
