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
	"path/filepath"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/completion"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
)

const (
	executableName     = "discreetfs"
	sourceFlag         = "source"
	targetFlag         = "target"
	MountSourceFlag    = "mount-source"
	ManageTargetFlag   = "manage-target"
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
	version string,
	previewOnly bool,
) *cobra.Command {
	var source, target string
	root := &cobra.Command{
		Use:           executableName,
		Version:       version,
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

			if (source != "" && target != "") ||
				(source != "" && !filepath.IsAbs(source)) ||
				(target != "" && !filepath.IsAbs(target)) {
				return &UsageError{
					cause: errors.New("provide one absolute local path"),
				}
			}

			return runTUI(
				input,
				output,
			)
		},
	}
	root.PersistentFlags().Bool(
		redactFlag,
		false,
		"Hide paths and identifying names in output",
	)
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
		newDiagnosticsCommand(),
		newManualCommand(),
		newTranslateCommand(services),
		newVirtualPathCommand(
			services,
			true,
		),
		newDoctorCommand(services),
		newSupportCommand(services),
		newAuditCommand(services),
		newSetupCommand(),
		newTreeCommand(
			services.Preview,
			services.Profiles,
		),
		newResolveCommand(
			services.Paths,
			services.Profiles,
			services.Preview,
		),
		newFindCommand(
			services.Paths,
			services.Profiles,
			services.Preview,
		),
		newDiscoverCommand(
			services.Paths,
			services.Profiles,
			services.Preview,
		),
		newProfileCommand(
			services.ProfileCommands,
			services.Profiles,
		),
	)

	registerCompletionInstaller(root)

	if previewOnly {
		addPreviewCommands(root)
		return root
	}

	root.Flags().StringVar(
		&source,
		MountSourceFlag,
		"",
		"Open the mount form with this source",
	)
	root.Flags().StringVar(
		&target,
		ManageTargetFlag,
		"",
		"Open mount details for this target",
	)
	root.AddCommand(nativeCommands(services.Profiles)...)
	root.AddCommand(
		newValidateCommand(
			services.Validate,
			services.Profiles,
		),
		newOpenCommand(services),
		newOpenTerminalCommand(services),
		newMountAllCommand(services),
		newSuggestCommand(),
		newMountCommand(
			services.Start,
			services.Profiles,
		),
		newListCommand(services.Active),
		newInspectCommand(services.Active),
		newUnmountCommand(services.Stop),
		newReloadCommand(services.Reload),
	)
	root.AddCommand(mountSupportCommands(services)...)
	return root
}

func registerCompletionInstaller(root *cobra.Command) {
	root.InitDefaultCompletionCmd()

	for _, group := range root.Commands() {
		if group.Name() == "completion" {
			group.AddCommand(
				&cobra.Command{
					Use:   "install SHELL",
					Short: "Install completion for your shell",
					Args:  exactArgs(1),
					RunE: func(
						cmd *cobra.Command,
						args []string,
					) error {
						if err := completion.Install(
							cmd.Context(),
							root,
							args[0],
						); err != nil {
							return &CommandError{
								Message: err.Error(),
								Cause:   err,
							}
						}

						_, err := io.WriteString(
							cmd.OutOrStdout(),
							"Installed. Start a new shell.\n",
						)
						return err
					},
				},
			)
		}
	}
}

func addPreviewCommands(root *cobra.Command) {
	const unavailable = "mounting and mount management are unavailable in this preview"
	root.Short = "DiscreetFS terminal preview (mounting unavailable)"
	root.Version += " (preview)"

	commands := []string{
		"validate",
		"mount",
		"list",
		"inspect",
		"unmount",
		"reload",
		"open",
		"open-terminal",
		"mount-all",
		"suggest-mount",
	}

	for _, name := range commands {
		root.AddCommand(
			&cobra.Command{
				Use:   name,
				Short: "Unavailable in this preview",
				RunE: func(
					*cobra.Command,
					[]string,
				) error {
					return &CommandError{Message: unavailable}
				},
			},
		)
	}
}
