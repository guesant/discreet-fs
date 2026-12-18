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
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"

	"github.com/spf13/cobra"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/mountinfo"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func mountSupportCommands(services Services) []*cobra.Command {
	return []*cobra.Command{newUsageCommand(services), newRecoverCommand(services)}
}

func newUsageCommand(services Services) *cobra.Command {
	var structured bool
	command := &cobra.Command{
		Use:   "usage TARGET",
		Short: "Check whether processes are using a managed mount",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			ctx := cmd.Context()
			item, err := services.Active.Inspect(
				ctx,
				args[0],
			)

			if err != nil {
				return &CommandError{
					Message: couldNotInspectManagedMountText,
					Cause:   err,
				}
			}

			usage, err := mountinfo.InspectUsage(
				ctx,
				item,
			)

			if err != nil {
				return &CommandError{
					Message: "could not inspect mount usage",
					Cause:   err,
				}
			}

			return writeMountUsage(
				cmd,
				usage,
				structured,
			)
		},
	}
	command.Flags().BoolVar(
		&structured,
		jsonFlag,
		false,
		jsonFlagHelp,
	)
	return command
}

func writeMountUsage(
	cmd *cobra.Command,
	usage mountinfo.Usage,
	structured bool,
) error {
	state := "no users detected"

	if !usage.Complete {
		state = "unknown (partial process visibility)"
	}

	if len(usage.PIDs) > 0 {
		state = "busy"
	}

	if Redacted(cmd) {
		usage.PIDs = nil
	}

	if structured {
		return json.NewEncoder(cmd.OutOrStdout()).Encode(
			struct {
				State    string `json:"state"`
				Complete bool   `json:"complete"`
				PIDs     []int  `json:"pids,omitempty"`
			}{state, usage.Complete, usage.PIDs},
		)
	}

	out := cmd.OutOrStdout()

	if _, err := fmt.Fprintf(
		out,
		"Mount usage: %s\n",
		state,
	); err != nil {
		return err
	}

	if len(usage.PIDs) > 0 {
		if _, err := fmt.Fprintln(
			out,
			"Process IDs:",
			usage.PIDs,
		); err != nil {
			return err
		}
	}

	_, err := fmt.Fprintln(
		out,
		"Close any applications using the mount and retry a normal unmount. This "+
			"scan is best-effort.",
	)
	return err
}

func newRecoverCommand(services Services) *cobra.Command {
	var apply bool
	var profile string
	command := &cobra.Command{
		Use:   "recover TARGET",
		Short: "Plan or recover a disconnected or invalid mount",
		Args:  exactArgs(1),
		RunE: func(
			cmd *cobra.Command,
			args []string,
		) error {
			return recoverMount(
				cmd,
				services,
				args[0],
				profile,
				apply,
			)
		},
	}
	command.Flags().BoolVar(
		&apply,
		applyText,
		false,
		"Perform the recovery",
	)
	command.Flags().StringVar(
		&profile,
		profileCommandName,
		"",
		"Remount from a saved profile after successful cleanup",
	)
	return command
}

func recoverMount(
	cmd *cobra.Command,
	services Services,
	target,
	profile string,
	apply bool,
) error {
	ctx := cmd.Context()
	item, err := services.Active.Inspect(
		ctx,
		target,
	)

	if err != nil {
		return &CommandError{
			Message: "could not find a managed mount to recover",
			Cause:   err,
		}
	}

	if item.State != mount.StateDisconnected && item.State != mount.StateInvalid {
		return &CommandError{
			Message: "recovery requires a disconnected mount or invalid mounted " +
				"configuration",
		}
	}

	if err := mountinfo.Verify(item); err != nil {
		return &CommandError{Message: "could not verify mount identity", Cause: err}
	}

	var config mount.Config

	if profile != "" {
		config, err = recoveryProfile(
			cmd,
			services,
			item.Target,
			profile,
		)

		if err != nil {
			return err
		}
	}

	if !apply {
		plan := "Perform a normal unmount, then mount again using the original settings."

		if profile != "" {
			plan = "Perform a normal unmount, then start a background mount from " +
				"the selected profile."
		}

		_, err := fmt.Fprintf(
			cmd.OutOrStdout(),
			"%s Run again with --apply to proceed.\n",
			plan,
		)
		return err
	}

	current, err := services.Active.Inspect(
		ctx,
		item.Target,
	)

	if err != nil || current.ID != item.ID || current.State != item.State {
		return &CommandError{
			Message: "mount identity or health changed; run recovery again",
			Cause:   err,
		}
	}

	if err := (mountinfo.Unmounter{}).Unmount(
		ctx,
		item,
	); err != nil {
		return &CommandError{
			Message: "recovery could not unmount. " + mount.Recovery(err),
			Cause:   err,
		}
	}

	message := "Unmounted. Mount again with the original settings."

	if profile != "" {
		if err := services.Start.Start(
			ctx,
			config,
			func() error { return nil },
		); err != nil {
			return &CommandError{
				Message: "original mount was removed, but remount " +
					"failed. " + mount.Recovery(err),
				Cause: err,
			}
		}

		message = "Recovered from the selected profile."
	}

	_, err = fmt.Fprintln(
		cmd.OutOrStdout(),
		message,
	)
	return err
}

func recoveryProfile(
	cmd *cobra.Command,
	services Services,
	target,
	profile string,
) (mount.Config, error) {
	ctx := cmd.Context()
	saved, err := services.Profiles.Get(
		ctx,
		profile,
	)

	if err != nil {
		return mount.Config{}, &CommandError{
			Message: "could not read the recovery profile",
			Cause:   err,
		}
	}

	config := saved.Config

	if filepath.Clean(config.Target) != target || !filepath.IsAbs(config.Target) {
		return mount.Config{}, &UsageError{
			cause: errors.New(
				"the recovery profile must name the same absolute " +
					"mount point",
			),
		}
	}

	config.Mode = mount.Background

	if _, err := config.Validated(); err != nil {
		return mount.Config{}, &CommandError{
			Message: "invalid recovery profile",
			Cause:   err,
		}
	}

	return config, nil
}
