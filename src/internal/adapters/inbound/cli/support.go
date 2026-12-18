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
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type supportReport struct {
	Schema  int             `json:"schema"`
	Version string          `json:"version"`
	Checks  []desktop.Check `json:"checks"`
}

type reportOptions struct {
	target  string
	profile string
	output  string
}

func newSupportCommand(services Services) *cobra.Command {
	group := &cobra.Command{
		Use:   "diagnostics",
		Short: "Preview and export redacted support diagnostics",
	}
	group.AddCommand(
		newReportCommand(
			services,
			previewText,
			"Review the redacted bundle as JSON",
		),
		newReportCommand(
			services,
			"bundle",
			"Export a redacted JSON bundle",
		),
		newReportCommand(
			services,
			issueText,
			"Generate a redacted Markdown issue draft",
		),
	)
	return group
}

func newReportCommand(
	services Services,
	name,
	short string,
) *cobra.Command {
	var options reportOptions
	command := &cobra.Command{
		Use:   name,
		Short: short,
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			return writeReport(
				cmd,
				services,
				name,
				options,
			)
		},
	}
	command.Flags().StringVar(
		&options.target,
		targetFlag,
		"",
		"Check a particular managed mount",
	)
	command.Flags().StringVar(
		&options.profile,
		profileCommandName,
		"",
		"Audit paths in a saved profile",
	)

	if name != "preview" {
		command.Flags().StringVarP(
			&options.output,
			outputText,
			"o",
			"",
			"Write to a new private file instead of stdout",
		)
	}

	return command
}

func writeReport(
	cmd *cobra.Command,
	services Services,
	kind string,
	options reportOptions,
) error {
	ctx := cmd.Context()
	var checks []desktop.Check

	if options.profile != "" {
		profile, err := services.Profiles.Get(
			ctx,
			options.profile,
		)

		if err != nil {
			return &CommandError{
				Message: couldNotReadTheSelectedProfileText,
				Cause:   err,
			}
		}

		checks = desktop.Audit(
			ctx,
			profile.Config,
			false,
		)
	}

	checks = append(
		desktop.Doctor(
			ctx,
			services.Profiles,
			services.Active,
			options.target,
		),
		checks...,
	)

	if err := ctx.Err(); err != nil {
		return err
	}

	report := supportReport{Schema: 1, Version: cmd.Root().Version, Checks: checks}
	var output bytes.Buffer

	if kind == issueText {
		output.WriteString(
			"## Problem\n\nDescribe what happened.\n\n## Steps to reproduce\n\n1. " +
				"Describe the first step.\n\n## Expected behavior\n\nDescribe " +
				"what you expected.\n\n## DiscreetFS diagnostics\n\n```json\n",
		)
	}

	encoder := json.NewEncoder(&output)
	encoder.SetIndent(
		"",
		"  ",
	)

	if err := encoder.Encode(report); err != nil {
		return err
	}

	if kind == "issue" {
		output.WriteString("```\n")
	}

	if options.output == "" {
		_, err := output.WriteTo(cmd.OutOrStdout())
		return err
	}

	// #nosec G304 -- The caller explicitly chooses a new output file.
	file, err := os.OpenFile(
		options.output,
		os.O_WRONLY|os.O_CREATE|os.O_EXCL,
		diagnosticsFileMode,
	)

	if err != nil {
		return &CommandError{Message: "could not create a new report file", Cause: err}
	}

	_, writeErr := output.WriteTo(file)

	if err := errors.Join(
		writeErr,
		file.Close(),
	); err != nil {
		return &CommandError{
			Message: "could not finish writing the report file",
			Cause:   err,
		}
	}

	return nil
}

func newAuditCommand(services Services) *cobra.Command {
	var config mount.Config
	var profile string
	var structured bool
	command := &cobra.Command{
		Use:   "audit",
		Short: "Audit directory access and symbolic links",
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			selected := config

			if profile != "" {
				if config.Source != "" || config.Target != "" || config.ReadOnly {
					return &UsageError{
						cause: errors.New(
							"use --profile by itself or provide " +
								"--source and --target",
						),
					}
				}

				saved, err := services.Profiles.Get(
					cmd.Context(),
					profile,
				)

				if err != nil {
					return &CommandError{
						Message: "could not read the selected profile",
						Cause:   err,
					}
				}

				selected = saved.Config
			} else if !filepath.IsAbs(config.Source) || !filepath.IsAbs(config.Target) {
				return &UsageError{
					cause: errors.New(
						"provide absolute --source and --target paths " +
							"or select --profile",
					),
				}
			}

			checks := desktop.Audit(
				cmd.Context(),
				selected,
				false,
			)
			return reportCheckResults(
				cmd,
				checks,
				structured,
			)
		},
	}
	command.Flags().StringVar(
		&profile,
		profileCommandName,
		"",
		"Audit a saved profile",
	)
	command.Flags().StringVar(
		&config.Source,
		sourceFlag,
		"",
		"Absolute source directory",
	)
	command.Flags().StringVar(
		&config.Target,
		targetFlag,
		"",
		"Absolute target directory",
	)
	command.Flags().BoolVar(
		&config.ReadOnly,
		readOnlyFlag,
		false,
		readOnlyFlagHelp,
	)
	command.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	return command
}

func reportCheckResults(
	cmd *cobra.Command,
	checks []desktop.Check,
	structured bool,
) error {
	if err := writeChecks(
		cmd,
		checks,
		structured,
	); err != nil {
		return err
	}

	if err := cmd.Context().Err(); err != nil {
		return err
	}

	for _, check := range checks {
		if check.Status == desktop.Failed {
			return &CommandError{Message: "diagnostic checks failed"}
		}
	}

	return nil
}

func newSetupCommand() *cobra.Command {
	return &cobra.Command{
		Use:   "setup-dependencies",
		Short: "Show how to install mounting dependencies",
		Args:  noArgs,
		RunE: func(
			cmd *cobra.Command,
			_ []string,
		) error {
			if runtime.GOOS != "linux" {
				_, err := fmt.Fprintln(
					cmd.OutOrStdout(),
					"Mounting requires Linux.",
				)
				return err
			}

			return writeDependencySetup(cmd)
		},
	}
}

func writeDependencySetup(cmd *cobra.Command) error {
	out := cmd.OutOrStdout()

	if _, err := exec.LookPath("fusermount3"); err == nil {
		_, err = fmt.Fprintln(
			out,
			"fusermount3 is available. Run discreetfs doctor to check FUSE "+
				"device access.",
		)
		return err
	}

	if _, err := fmt.Fprintln(
		out,
		"Install FUSE 3 using the package manager for your distribution:",
	); err != nil {
		return err
	}

	instructions := []struct{ manager, command string }{
		{"apt", "sudo apt install fuse3"},
		{"dnf", "sudo dnf install fuse3"},
		{"rpm-ostree", "sudo rpm-ostree install fuse3 (then reboot)"},
		{"pacman", "sudo pacman -S fuse3"},
		{"zypper", "sudo zypper install fuse3"},
		{"apk", "sudo apk add fuse3"},
		{"xbps-install", "sudo xbps-install fuse3"},
		{
			"nix",
			"nix shell nixpkgs#fuse3 (configure the host FUSE helper separately " +
				"if needed)",
		},
	}

	for _, item := range instructions {
		if _, err := exec.LookPath(item.manager); err == nil {
			if _, err := fmt.Fprintln(
				out,
				"  "+item.command,
			); err != nil {
				return err
			}
		}
	}

	_, err := fmt.Fprintln(
		out,
		"Run discreetfs doctor afterwards. If /dev/fuse is missing, enable FUSE on "+
			"the host and make the device available to your container or VM.",
	)
	return err
}

const (
	couldNotReadTheSelectedProfileText = "could not read the selected profile"
	issueText                          = "issue"
	previewText                        = "preview"
)

const diagnosticsFileMode = 0o600
