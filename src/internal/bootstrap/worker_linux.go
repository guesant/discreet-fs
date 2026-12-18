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
	"encoding/json"
	"fmt"
	"io"
	"os"
	"os/signal"
	"syscall"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/process"
	mountcommand "github.com/guesant/discreet-fs/src/internal/application/commands/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const maxWorkerConfigBytes = 64 * 1024

func runWorker(
	server mountcommand.Handler,
	input io.Reader,
	output io.Writer,
) int {
	var config mount.Config

	if err := json.NewDecoder(
		io.LimitReader(
			input,
			maxWorkerConfigBytes,
		),
	).Decode(&config); err != nil {
		return 1
	}

	ctx, stop := signal.NotifyContext(
		context.Background(),
		os.Interrupt,
		syscall.SIGTERM,
	)
	defer stop()
	ready := false

	if err := server.Serve(
		ctx,
		config,
		func() error {
			ready = true
			_, err := io.WriteString(
				output,
				process.Ready,
			)
			return err
		},
	); err != nil {
		if !ready {
			if _, writeErr := fmt.Fprintf(
				output,
				"err%c\n",
				mount.StartupReason(err),
			); writeErr != nil {
				return 1
			}
		}

		return 1
	}

	return 0
}
