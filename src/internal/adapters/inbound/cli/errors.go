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

import "github.com/spf13/cobra"

// UsageError reports an invalid CLI invocation.
type UsageError struct {
	cause error
}

func (err *UsageError) Error() string { return err.cause.Error() }
func (err *UsageError) Unwrap() error { return err.cause }

func noArgs(
	cmd *cobra.Command,
	args []string,
) error {
	if err := cobra.NoArgs(
		cmd,
		args,
	); err != nil {
		return &UsageError{cause: err}
	}

	return nil
}

// CommandError provides a diagnostic safe to print without disclosing local paths.
type CommandError struct {
	Message string
	Cause   error
}

func (err *CommandError) Error() string { return err.Message }
func (err *CommandError) Unwrap() error { return err.Cause }

func exactArgs(count int) cobra.PositionalArgs {
	return func(
		cmd *cobra.Command,
		args []string,
	) error {
		if err := cobra.ExactArgs(count)(
			cmd,
			args,
		); err != nil {
			return &UsageError{cause: err}
		}

		return nil
	}
}
