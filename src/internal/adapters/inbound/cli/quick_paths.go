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
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/filesystem"
	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const pathIndexFlag = "index"

func newOpenTerminalCommand(services Services) *cobra.Command {
	return &cobra.Command{
		Use:   "open-terminal TARGET",
		Short: "Open a graphical terminal in a managed mount",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if err := desktop.OpenTerminal(
				cmd.Context(),
				services.Active,
				args[0],
			); err != nil {
				return &CommandError{Message: err.Error(), Cause: err}
			}

			return nil
		},
	}
}

func newTranslateCommand(services Services) *cobra.Command {
	group := &cobra.Command{
		Use:   "translate",
		Short: "Translate original and virtual paths",
		Args:  noArgs,
	}
	original := newResolveCommand(
		services.Paths,
		services.Profiles,
		services.Preview,
	)
	original.Use = "to-original [SOURCE] VIRTUAL_PATH"
	group.AddCommand(
		original,
		newVirtualPathCommand(
			services,
			false,
		),
	)
	return group
}

func newVirtualPathCommand(
	services Services,
	copyPath bool,
) *cobra.Command {
	var config mount.Config
	var profile string
	var structured, absolute bool
	var choice int
	cmd := &cobra.Command{
		Use:   "to-virtual [SOURCE] ORIGINAL_PATH",
		Short: "Translate an original file or directory to its virtual paths",
		Args: profileArgs(
			sourceTargetArgs,
			1,
		),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			if copyPath && Redacted(cmd) {
				return &UsageError{
					cause: errors.New(
						"turn off --redact to copy a virtual path",
					),
				}
			}

			requested, err := pathConfig(
				cmd,
				services.Profiles,
				profile,
				config,
				args[0],
			)

			if err != nil {
				return err
			}

			paths, err := translatedPaths(
				cmd,
				services.Preview,
				requested,
				args[len(args)-1],
				absolute || copyPath,
			)

			if err != nil {
				return err
			}

			if copyPath {
				return copyVirtualPath(
					cmd,
					paths,
					choice,
				)
			}

			return writePaths(
				cmd,
				structured,
				paths,
				"",
				nil,
			)
		},
	}

	if copyPath {
		cmd.Use = "copy-path [SOURCE] ORIGINAL_PATH"
		cmd.Short = "Copy an absolute projected path to the clipboard"
		cmd.Flags().IntVar(
			&choice,
			pathIndexFlag,
			1,
			"Select a virtual path by its 1-based position",
		)
	} else {
		cmd.Flags().BoolVar(
			&structured,
			jsonFlag,
			false,
			jsonFlagHelp,
		)
		cmd.Flags().BoolVar(
			&absolute,
			"absolute",
			false,
			"Print paths relative to the mount point as absolute paths",
		)
	}

	cmd.Flags().StringVar(
		&config.Target,
		targetFlag,
		"",
		"Mount point for absolute paths",
	)
	addProjectionFlags(
		cmd,
		&config.Projection,
	)
	addProfileFlag(
		cmd,
		&profile,
	)
	cmd.MarkFlagsMutuallyExclusive(
		targetFlag,
		profileCommandName,
	)
	return cmd
}

func pathConfig(
	cmd *cobra.Command,
	profiles inbound.ProfileQueries,
	profile string,
	config mount.Config,
	source string,
) (mount.Config, error) {
	if cmd.Flags().Changed(profileCommandName) {
		return mountProfile(
			cmd,
			profiles,
			profile,
		)
	}

	if err := validateProjectionFlags(
		cmd,
		config.Projection,
	); err != nil {
		return mount.Config{}, err
	}

	config.Source = source
	return config, nil
}

func translatedPaths(
	cmd *cobra.Command,
	preview inbound.ProjectionPreview,
	config mount.Config,
	original string,
	absolute bool,
) ([]string, error) {
	if absolute && config.Target == "" {
		return nil, &UsageError{
			cause: errors.New(
				"provide --profile or --target to build absolute virtual paths",
			),
		}
	}

	var tree *projection.Node
	var err error

	if config.Source != "" {
		tree, err = preview.Preview(
			cmd.Context(),
			config.Source,
			config.Projection,
		)
	} else {
		tree, err = preview.PreviewConfig(
			cmd.Context(),
			config,
		)
	}

	if err != nil {
		return nil, projectionError(err)
	}

	paths, err := tree.VirtualPaths(
		config.Source,
		original,
	)

	if err != nil {
		return nil, &CommandError{
			Message: "could not translate the original path. Check that it exists " +
				"inside a projected directory.",
			Cause: err,
		}
	}

	if absolute {
		target, err := filepath.Abs(config.Target)

		if err != nil {
			return nil, err
		}

		for i, virtual := range paths {
			paths[i] = filepath.Join(
				target,
				filepath.FromSlash(virtual),
			)
		}
	}

	return paths, nil
}

func copyVirtualPath(
	cmd *cobra.Command,
	paths []string,
	choice int,
) error {
	if !cmd.Flags().Changed(pathIndexFlag) && len(paths) != 1 {
		return &UsageError{
			cause: errors.New(
				"multiple virtual paths. Run translate to-virtual and select " +
					"one with --index",
			),
		}
	}

	if choice < 1 || choice > len(paths) {
		return &UsageError{
			cause: errors.New(
				"--index must select a path from the translation results",
			),
		}
	}

	if err := desktop.CopyPath(
		cmd.Context(),
		paths[choice-1],
	); err != nil {
		return &CommandError{Message: err.Error(), Cause: err}
	}

	return nil
}

func newSuggestCommand() *cobra.Command {
	var source string
	cmd := &cobra.Command{
		Use:   "suggest-mount [NAME]",
		Short: "Suggest an unused mount point",
		Args:  optionalArgument,
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			name := executableName

			if len(args) != 0 {
				name = args[0]
			}

			if err := mount.ValidateProfileName(name); err != nil {
				return &UsageError{cause: err}
			}

			candidate, err := filesystem.SuggestMountPoint(
				cmd.Context(),
				name,
				source,
			)

			if err != nil {
				return &CommandError{
					Message: "could not suggest a mount point. Check " +
						"directory access " +
						"or choose a target outside the source.",
					Cause: err,
				}
			}

			return writePaths(
				cmd,
				false,
				[]string{candidate},
				"",
				nil,
			)
		},
	}
	cmd.Flags().StringVar(
		&source,
		sourceFlag,
		"",
		"Choose a point outside this source directory",
	)
	return cmd
}
