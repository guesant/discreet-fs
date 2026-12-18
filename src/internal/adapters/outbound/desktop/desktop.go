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

package desktop

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/config"
	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
)

const (
	x11Display       = "DISPLAY"
	waylandDisplay   = "WAYLAND_DISPLAY"
	mounted          = "mounted"
	disconnectedHint = "unmount the disconnected projection and mount it again"
	opener           = "xdg-open"
	profilesCheck    = "profiles"
	Failed           = "fail"
	fuseCheck        = "fuse"
	fuseHelper       = "fusermount3"
	mountTableCheck  = "mount-table"
	targetCheck      = "target"
)

type Check struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
}

func Open(
	ctx context.Context,
	active inbound.MountQueries,
	target string,
) error {
	item, err := openTarget(
		ctx,
		active,
		target,
	)

	if err != nil {
		return err
	}

	if _, err := exec.LookPath(opener); err != nil {
		return errors.New("provide xdg-open on PATH to open the file manager")
	}

	// #nosec G204 -- The executable is fixed and receives a verified absolute mount point.
	if err := exec.CommandContext(
		ctx,
		opener,
		item.Target,
	).Run(); err != nil {
		return errors.New("check the desktop default file manager and try again")
	}

	return nil
}

func openTarget(
	ctx context.Context,
	active inbound.MountQueries,
	target string,
) (mount.Active, error) {
	item, err := active.Inspect(
		ctx,
		target,
	)

	if err != nil {
		return mount.Active{}, fmt.Errorf(
			"run discreetfs list and select a managed mount: %w",
			mount.ErrNoManagedMount,
		)
	}

	if item.State != mounted {
		return mount.Active{}, fmt.Errorf(
			"%s: %w",
			disconnectedHint,
			mount.ErrDisconnected,
		)
	}

	if err := verify(item); err != nil {
		return mount.Active{}, err
	}

	if os.Getenv(x11Display) == "" && os.Getenv(waylandDisplay) == "" {
		return mount.Active{}, errors.New(
			"run this command from your graphical desktop session",
		)
	}

	return item, nil
}

func Doctor(
	ctx context.Context,
	profiles inbound.ProfileQueries,
	active inbound.MountQueries,
	target string,
) []Check {
	checks := []Check{{"platform", "ok", runtime.GOOS + "/" + runtime.GOARCH}}

	if _, err := config.Resolve(); err != nil {
		checks = append(
			checks,
			Check{
				profilesCheck,
				Failed,
				"set a valid home or absolute XDG_CONFIG_HOME",
			},
		)
	} else if _, err := profiles.List(ctx); err != nil {
		checks = append(
			checks,
			Check{profilesCheck, Failed, "check permissions on the profile directory"},
		)
	} else {
		checks = append(
			checks,
			Check{
				profilesCheck,
				"ok",
				"profile storage is readable or has not been created yet",
			},
		)
	}

	checks = appendEnvironmentChecks(
		ctx,
		checks,
	)
	checks = appendNativeChecks(
		ctx,
		checks,
	)

	if active == nil {
		return append(
			checks,
			Check{"mount", checkSkipped, "Linux is required for mounting"},
		)
	}

	device, err := os.OpenFile(
		"/dev/fuse",
		os.O_RDWR,
		0,
	)

	if err == nil {
		err = device.Close()
	}

	if err != nil {
		checks = append(
			checks,
			Check{fuseCheck, Failed, "enable FUSE and check access to /dev/fuse"},
		)
	} else {
		checks = append(
			checks,
			Check{fuseCheck, "ok", "/dev/fuse can be opened"},
		)
	}

	if _, err := exec.LookPath(fuseHelper); err != nil {
		checks = append(
			checks,
			Check{
				fuseHelper,
				Failed,
				"install fuse3 and make fusermount3 available on PATH",
			},
		)
	} else {
		checks = append(
			checks,
			Check{fuseHelper, "ok", "helper found"},
		)
	}

	items, err := active.List(ctx)

	if err != nil {
		return append(
			checks,
			Check{mountTableCheck, Failed, "check access to the system mount table"},
		)
	}

	checks = append(
		checks,
		Check{mountTableCheck, "ok", "mount table is readable"},
	)

	if target == "" {
		for _, item := range items {
			checks = append(
				checks,
				mountChecks(
					ctx,
					active,
					item.Target,
					false,
				)...,
			)
		}

		return checks
	}

	return append(
		checks,
		mountChecks(
			ctx,
			active,
			target,
			true,
		)...,
	)
}

func mountChecks(
	ctx context.Context,
	active inbound.MountQueries,
	target string,
	checkUsage bool,
) []Check {
	var checks []Check

	item, err := active.Inspect(
		ctx,
		target,
	)

	if err != nil {
		return append(
			checks,
			Check{targetCheck, Failed, "select a managed target from discreetfs list"},
		)
	}

	if item.State != mounted {
		return append(
			checks,
			Check{
				targetCheck,
				Failed,
				"managed mount state: " + item.State + "; run discreetfs " +
					"recover TARGET",
			},
		)
	}

	checks = append(
		checks,
		Check{targetCheck, "ok", "managed mount is connected"},
	)

	if checkUsage {
		checks = append(
			checks,
			usageCheck(
				ctx,
				item,
			),
		)
	}

	if item.Config == nil {
		return append(
			checks,
			Check{
				"mount-config",
				Failed,
				"mount configuration could not be read; run discreetfs " +
					"inspect TARGET",
			},
		)
	}

	if item.ProjectionStale {
		checks = append(
			checks,
			Check{
				"projection",
				Failed,
				"projection is stale; check sources and run discreetfs " +
					"reload TARGET",
			},
		)
	}

	return append(
		checks,
		Audit(
			ctx,
			*item.Config,
			true,
		)...,
	)
}

func appendNativeChecks(
	ctx context.Context,
	checks []Check,
) []Check {
	if runtime.GOOS != linuxPlatform {
		return checks
	}

	for _, name := range []string{systemctlCommand, dolphinEntry, konsoleCommand} {
		status, message := "ok", "tool found"

		if _, err := exec.LookPath(name); err != nil {
			status, message = checkSkipped, "optional integration tool unavailable"
		}

		checks = append(
			checks,
			Check{name, status, message},
		)
	}

	for provider := range strings.SplitSeq(
		PrivacyProviders(ctx),
		"\n",
	) {
		name, status, _ := strings.Cut(
			provider,
			": ",
		)
		checks = append(
			checks,
			Check{name, infoText, status},
		)
	}

	return checks
}

const (
	infoText = "info"
)
