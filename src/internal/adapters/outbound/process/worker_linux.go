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

package process

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"os"
	"os/exec"
	"syscall"
	"time"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	logErrorKey = "error"
)

const (
	WorkerArgument = "__mount-worker"
	Ready          = "ready\n"
	startupTimeout = 30 * time.Second
)

type Launcher struct{}

func (Launcher) Start(
	ctx context.Context,
	config mount.Config,
) error {
	payload, err := json.Marshal(config)

	if err != nil {
		return err
	}

	executable, err := os.Executable()

	if err != nil {
		return err
	}

	reader, writer, err := os.Pipe()

	if err != nil {
		return err
	}

	defer func() {
		if err := reader.Close(); err != nil {
			slog.DebugContext(
				ctx,
				"could not close mount readiness reader",
				logErrorKey,
				err,
			)
		}
	}()

	// The mounted filesystem must outlive its caller after readiness.
	// #nosec G204 -- The executable is the current program, with one fixed argument.
	worker := exec.CommandContext(
		context.WithoutCancel(ctx),
		executable,
		WorkerArgument,
	)
	worker.Stdin = bytes.NewReader(payload)
	worker.Stdout = writer
	worker.SysProcAttr = &syscall.SysProcAttr{Setsid: true}

	if err := worker.Start(); err != nil {
		return errors.Join(
			err,
			writer.Close(),
		)
	}

	go func() {
		if err := worker.Wait(); err != nil {
			slog.Debug(
				"mount worker exited with an error",
				logErrorKey,
				err,
			)
		}
	}()

	if err := writer.Close(); err != nil {
		return errors.Join(
			err,
			worker.Process.Signal(syscall.SIGTERM),
		)
	}

	result := make(
		chan error,
		1,
	)
	go func() { result <- readReadiness(reader) }()

	ctx, cancel := context.WithTimeout(
		ctx,
		startupTimeout,
	)
	defer cancel()

	select {
	case err := <-result:
		return err
	case <-ctx.Done():
		return errors.Join(
			ctx.Err(),
			worker.Process.Signal(syscall.SIGTERM),
		)
	}
}

func readReadiness(reader *os.File) error {
	message := make(
		[]byte,
		len(Ready),
	)

	if _, err := io.ReadFull(
		reader,
		message,
	); err != nil {
		return fmt.Errorf(
			"background mount failed before readiness: %w",
			err,
		)
	}

	if string(message[:3]) == "err" && message[4] == '\n' {
		return mount.StartupFailure(message[3])
	}

	if string(message) != Ready {
		return errors.New("background mount returned an invalid readiness message")
	}

	return nil
}
