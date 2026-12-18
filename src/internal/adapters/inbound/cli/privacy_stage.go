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
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"strings"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const (
	templateArgs     = 3
	templateReadOnly = "readonly"
	privacyShellFlag = "shell"
	privacyShellHelp = "Shell for zoxide configuration"
)

func addPrivacyStage(group *cobra.Command) {
	var asJSON bool
	coverage := &cobra.Command{
		Use:   "coverage",
		Short: "Report available privacy operations and recommendations",
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			entries := desktop.PrivacyCoverage(cmd.Context())

			if asJSON {
				return json.NewEncoder(cmd.OutOrStdout()).Encode(entries)
			}

			for _, entry := range entries {
				_, err := fmt.Fprintf(
					cmd.OutOrStdout(),
					"%s: exclusion=%s history=%s %s\n",
					entry.Provider,
					entry.Exclusion,
					entry.History,
					entry.Recommendation,
				)

				if err != nil {
					return err
				}
			}

			return nil
		},
	}
	coverage.Flags().BoolVar(
		&asJSON,
		jsonFlag,
		false,
		jsonFlagHelp,
	)

	var confirm string
	cleanup := &cobra.Command{
		Use:   "cleanup PROVIDER PATH",
		Short: "Preview or remove references for a selected path",
		Args:  exactArgs(duplicateArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			output, err := desktop.PrivacyHistory(
				cmd.Context(),
				args[0],
				args[1],
				confirm,
			)
			return nativeOutput(
				cmd,
				output,
				err,
			)
		},
	}
	cleanup.Flags().StringVar(
		&confirm,
		"confirm",
		"",
		"Apply the exact selection from a previous preview",
	)

	group.AddCommand(
		coverage,
		cleanup,
		newPrivacyPrepare(),
		newPrivacyTemplate(),
		newPrivacyDemo(false),
		newPrivacyDemo(true),
		&cobra.Command{
			Use:   "applications",
			Short: "Find relevant executables on PATH",
			Args:  noArgs,
			RunE: func(
				cmd *cobra.Command,
				_ []string,
			) error {
				_, err := fmt.Fprintln(
					cmd.OutOrStdout(),
					desktop.PrivacyApplications(),
				)
				return err
			},
		},
		&cobra.Command{
			Use:   "audit SOURCE",
			Short: "Review known exposure surfaces for one path",
			Args:  exactArgs(1),
			RunE: func(
				cmd *cobra.Command,
				args []string,
			) error {
				output, err := desktop.PrivacyAudit(
					cmd.Context(),
					args[0],
				)
				return nativeOutput(
					cmd,
					output,
					err,
				)
			},
		},
	)
}

func newPrivacyPrepare() *cobra.Command {
	var providers []string
	var shell string
	var apply bool
	cmd := &cobra.Command{
		Use:   "prepare SOURCE",
		Short: "Prepare a source with explicitly selected exclusions",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			output, err := desktop.PreparePrivacySource(
				cmd.Context(),
				args[0],
				providers,
				shell,
				apply,
			)

			if err != nil && output != "" && !Redacted(cmd) {
				_, writeErr := fmt.Fprintln(
					cmd.ErrOrStderr(),
					output,
				)
				err = errors.Join(
					err,
					writeErr,
				)
			}

			return nativeOutput(
				cmd,
				output,
				err,
			)
		},
	}
	cmd.Flags().StringSliceVar(
		&providers,
		"provider",
		nil,
		"Select an exclusion provider (repeatable)",
	)
	cmd.Flags().StringVar(
		&shell,
		privacyShellFlag,
		"",
		privacyShellHelp,
	)
	addNativeConsent(
		cmd,
		&apply,
	)
	return cmd
}

func newPrivacyTemplate() *cobra.Command {
	return &cobra.Command{
		Use:   "template MODE SOURCE TARGET",
		Short: "Print an importable profile for readonly or writable use",
		Args:  exactArgs(templateArgs),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			mode, source, target := args[0], args[1], args[2]

			if (mode != templateReadOnly && mode != "writable") ||
				!filepath.IsAbs(source) || !filepath.IsAbs(target) ||
				filepath.Clean(source) == filepath.Clean(target) {
				return &UsageError{
					cause: errors.New(
						"choose a mode and two distinct absolute paths",
					),
				}
			}

			if Redacted(cmd) {
				return nativeOutput(
					cmd,
					"",
					nil,
				)
			}

			encoder := json.NewEncoder(cmd.OutOrStdout())
			encoder.SetIndent(
				"",
				"  ",
			)
			return encoder.Encode(
				mount.Profile{
					Name: "privacy-" + mode,
					Config: mount.Config{
						Source:   filepath.Clean(source),
						Target:   filepath.Clean(target),
						ReadOnly: mode == templateReadOnly,
						Projection: projection.Options{
							Strategy: projection.Both,
						},
					},
				},
			)
		},
	}
}

func newPrivacyDemo(interactive bool) *cobra.Command {
	commandName, description := "demo", "Create a private workspace with fictional content"

	if interactive {
		commandName, description = "tutorial", "Try privacy commands with sample projects"
	}

	return &cobra.Command{
		Use:   commandName,
		Short: description,
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			if Redacted(cmd) && interactive {
				return &UsageError{
					cause: errors.New(
						"tutorial workspace requires visible paths",
					),
				}
			}

			workspace, err := desktop.DemoWorkspace("")

			if err != nil || !interactive {
				return nativeOutput(
					cmd,
					workspace,
					err,
				)
			}

			return privacyTutorial(
				cmd.InOrStdin(),
				cmd.OutOrStdout(),
				workspace,
			)
		},
	}
}

func privacyTutorial(
	input io.Reader,
	output io.Writer,
	workspace string,
) error {
	source, target := filepath.Join(
		workspace,
		"source",
	), filepath.Join(
		workspace,
		"view",
	)
	steps := []string{
		fmt.Sprintf(
			"Workspace: %s\nSource contains fictional projects Amber and Amble. "+
				"View is an empty target.\n"+
				"Preview the projection with discreetfs tree %q",
			workspace,
			source,
		),
		fmt.Sprintf(
			"Audit known surfaces with discreetfs privacy audit %q\n"+
				"For an available indexer, preview an exclusion with discreetfs "+
				"privacy exclude PROVIDER %q",
			source,
			source,
		),
		fmt.Sprintf(
			"Preview recent references with discreetfs privacy cleanup gtk-recent %q\n"+
				"Exclusions affect indexing. Cleanup removes existing references "+
				"from the chosen history.",
			source,
		),
		fmt.Sprintf(
			"Generate a profile with discreetfs privacy template readonly %q %q\n"+
				"The demo workspace is yours to reuse or delete.",
			source,
			target,
		),
	}
	reader := bufio.NewScanner(input)

	for index, step := range steps {
		if _, err := fmt.Fprintln(
			output,
			step,
		); err != nil {
			return err
		}

		if index == len(steps)-1 {
			break
		}

		if _, err := fmt.Fprintln(
			output,
			"Press Enter to continue or type q to quit.",
		); err != nil {
			return err
		}

		if !reader.Scan() || strings.EqualFold(
			strings.TrimSpace(reader.Text()),
			"q",
		) {
			break
		}
	}

	return reader.Err()
}
