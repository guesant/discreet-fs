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
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/config"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	managed   = "# Managed by DiscreetFS\n"
	desktopID = "io.github.guesant.discreetfs.desktop"
)

func xdg(
	variable,
	fallback string,
) (string, error) {
	if path := os.Getenv(variable); filepath.IsAbs(path) {
		return path, nil
	}

	home, err := os.UserHomeDir()
	return filepath.Join(
		home,
		fallback,
	), err
}

func executable() (string, error) {
	path, err := os.Executable()

	if err != nil {
		return "", err
	}

	if strings.ContainsAny(
		path,
		"\n\r",
	) {
		return "", errors.New("use an executable path without line breaks")
	}

	return path, nil
}

func owned(path string) ([]byte, error) {
	info, err := os.Lstat(path)

	if err != nil {
		return nil, err
	}

	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, errors.New("expected a regular integration file")
	}

	// #nosec G304 -- The integration path was checked as a regular file above.
	data, err := os.ReadFile(path)

	if err == nil && !strings.HasPrefix(
		string(data),
		managed,
	) &&
		!strings.HasPrefix(
			string(data),
			"#!/bin/sh\n"+managed,
		) &&
		string(data) != integrationIcon {
		return nil, errors.New("file is not managed by DiscreetFS")
	}

	return data, err
}

func installFile(
	path,
	body string,
	mode os.FileMode,
) (result error) {
	current, err := owned(path)

	if err == nil {
		if string(current) == body {
			return nil
		}

		return errors.New("review the existing integration before reinstalling")
	}

	if !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return err
	}

	if err := os.MkdirAll(
		filepath.Dir(path),
		privateDirectoryMode,
	); err != nil {
		return err
	}

	file, err := os.CreateTemp(
		filepath.Dir(path),
		discreetfsText,
	)

	if err != nil {
		return err
	}

	defer func() {
		result = errors.Join(
			result,
			os.Remove(file.Name()),
		)
	}()
	_, writeErr := file.WriteString(body)

	if err := errors.Join(
		writeErr,
		file.Chmod(mode),
		file.Close(),
	); err != nil {
		return err
	}

	return os.Link(
		file.Name(),
		path,
	)
}

func desktopArg(path string) string {
	escaped := strings.NewReplacer(
		"\\",
		"\\\\\\\\",
		"\"",
		"\\\\\"",
		"$",
		"\\\\$",
		"`",
		"\\\\`",
		"%",
		"%%",
	).Replace(path)
	return "\"" + escaped + "\""
}

func unitPath(name string) (string, string, error) {
	if err := mount.ValidateProfileName(name); err != nil {
		return "", "", err
	}

	base, err := xdg(
		xdgConfigHomeText,
		configText,
	)
	unit := "discreetfs-" + name + ".service"
	return filepath.Join(
		base,
		"systemd",
		"user",
		unit,
	), unit, err
}

func Unit(
	name,
	restart string,
) (string, error) {
	if restart != "no" && restart != onFailureText {
		return "", errors.New("select restart policy no or on-failure")
	}

	if err := mount.ValidateProfileName(name); err != nil {
		return "", err
	}

	binary, err := executable()

	if err != nil {
		return "", err
	}

	dirs, err := config.Resolve()

	if err != nil {
		return "", err
	}

	quote := func(s string) string {
		return strconv.Quote(
			strings.ReplaceAll(
				s,
				"%",
				"%%",
			),
		)
	}
	return fmt.Sprintf(
		managed+`[Unit]
Description=DiscreetFS mount profile %s

[Service]
Type=notify
NotifyAccess=main
Environment=%s
ExecStart=:%s mount --profile %s --foreground
KillSignal=SIGTERM
TimeoutStopSec=30s
SendSIGKILL=no
Restart=%s
RestartSec=5s

[Install]
WantedBy=default.target
`,
		name,
		quote("XDG_CONFIG_HOME="+filepath.Dir(dirs.Config)),
		quote(binary),
		name,
		restart,
	), nil
}

func Systemd(
	ctx context.Context,
	action,
	name,
	restart string,
	apply bool,
) (string, error) {
	if runtime.GOOS != linuxPlatform {
		return "", errors.New("systemd integration requires Linux")
	}

	path, unit, err := unitPath(name)

	if err != nil {
		return "", err
	}

	if action == generateText || action == installAction {
		return prepareSystemdUnit(
			ctx,
			action,
			name,
			restart,
			path,
			unit,
			apply,
		)
	}

	switch action {
	case statusAction, logsText:
		apply = false
	case startText, restartText, stopAction, enableText, disableAction, removeAction:
	default:
		return "", errors.New(unknownSystemdOperationText)
	}

	if apply {
		unlock, err := lockNative()

		if err != nil {
			return "", err
		}

		defer unlock()
	}

	data, err := owned(path)

	if errors.Is(
		err,
		os.ErrNotExist,
	) && action == statusAction {
		return "Not installed.", nil
	}

	if err != nil {
		return "", err
	}

	if err := checkInstalledUnit(
		name,
		data,
	); err != nil {
		return "", err
	}

	if action == removeAction && !apply {
		return fmt.Sprintf(
			"Stop %s, remove its login link and %s, then reload the user "+
				"manager.\n\n%s",
			unit,
			path,
			data,
		), nil
	}

	if action != statusAction && action != logsText && !apply {
		return fmt.Sprintf(
			"%s %s (%s) in the user manager.",
			action,
			unit,
			path,
		), nil
	}

	if action == "logs" {
		return userCommand(
			ctx,
			"journalctl",
			"--no-pager",
			"--lines=100",
			"--user-unit="+unit,
		)
	}

	if err := verifyUnit(
		ctx,
		path,
		unit,
	); err != nil {
		return "", err
	}

	return controlUnit(
		ctx,
		action,
		unit,
		path,
		data,
	)
}

func userCommand(
	ctx context.Context,
	program string,
	args ...string,
) (string, error) {
	// #nosec G204 -- Callers use fixed programs and validated unit names.
	command := exec.CommandContext(
		ctx,
		program,
		append(
			[]string{"--user"},
			args...,
		)...,
	)
	output, err := command.Output()

	if err != nil {
		var exit *exec.ExitError

		if errors.As(
			err,
			&exit,
		) && len(exit.Stderr) != 0 {
			return "", fmt.Errorf(
				"%s %s: %w: %s",
				program,
				args[0],
				err,
				strings.TrimSpace(string(exit.Stderr)),
			)
		}

		return "", fmt.Errorf(
			"%s %s: %w",
			program,
			args[0],
			err,
		)
	}

	return strings.TrimSpace(string(output)), nil
}

func verifyUnit(
	ctx context.Context,
	path,
	unit string,
) error {
	value, err := userCommand(
		ctx,
		systemctlCommand,
		systemctlShow,
		"--property=FragmentPath,DropInPaths,NeedDaemonReload",
		unit,
	)

	if err != nil {
		return err
	}

	properties := make(map[string]string)

	for line := range strings.SplitSeq(
		value,
		"\n",
	) {
		key, val, ok := strings.Cut(
			line,
			"=",
		)

		if ok {
			properties[key] = val
		}
	}

	if properties["FragmentPath"] != path || properties["DropInPaths"] != "" ||
		properties["NeedDaemonReload"] != "no" {
		return errors.New(
			"check the loaded unit path and overrides, then reload the user manager",
		)
	}

	return nil
}

func installUnit(
	ctx context.Context,
	path,
	unit,
	body string,
) (string, error) {
	unlock, err := lockNative()

	if err != nil {
		return "", err
	}

	defer unlock()

	if _, err := userCommand(
		ctx,
		systemctlCommand,
		"show-environment",
	); err != nil {
		return "", err
	}

	_, statErr := os.Lstat(path)

	if err := installFile(
		path,
		body,
		privateFileMode,
	); err != nil {
		return "", err
	}

	_, err = userCommand(
		ctx,
		systemctlCommand,
		daemonReload,
	)

	if err == nil {
		err = verifyUnit(
			ctx,
			path,
			unit,
		)
	}

	if err != nil && errors.Is(
		statErr,
		os.ErrNotExist,
	) {
		removeErr := removeExact(
			path,
			body,
		)
		_, reloadErr := userCommand(
			context.WithoutCancel(ctx),
			systemctlCommand,
			daemonReload,
		)
		return "", errors.Join(
			err,
			removeErr,
			reloadErr,
		)
	}

	return installedMessage, err
}

func controlUnit(
	ctx context.Context,
	action,
	unit,
	path string,
	data []byte,
) (string, error) {
	switch action {
	case statusAction:
	case "start", "restart", stopAction:
		if _, err := userCommand(
			ctx,
			systemctlCommand,
			action,
			unit,
		); err != nil {
			return "", err
		}
	case enableText, disableAction:
		if err := configureLogin(
			ctx,
			path,
			unit,
			action == "enable",
		); err != nil {
			return "", err
		}
	case removeAction:
		if _, err := userCommand(
			ctx,
			systemctlCommand,
			stopAction,
			unit,
		); err != nil {
			return "", err
		}

		if err := configureLogin(
			ctx,
			path,
			unit,
			false,
		); err != nil {
			return "", err
		}

		if err := removeExact(
			path,
			string(data),
		); err != nil {
			return "", err
		}

		if _, err := userCommand(
			ctx,
			systemctlCommand,
			daemonReload,
		); err != nil {
			return "", errors.Join(
				err,
				installFile(
					path,
					string(data),
					privateFileMode,
				),
			)
		}

		return "Removed.", nil
	default:
		return "", errors.New("unknown systemd operation")
	}

	return userCommand(
		ctx,
		systemctlCommand,
		systemctlShow,
		"--property=ActiveState,SubState,UnitFileState,Result",
		unit,
	)
}

func configureLogin(
	ctx context.Context,
	path,
	unit string,
	enable bool,
) error {
	link := filepath.Join(
		filepath.Dir(path),
		"default.target.wants",
		unit,
	)
	target, err := os.Readlink(link)
	missing := errors.Is(
		err,
		os.ErrNotExist,
	)

	if err != nil && !missing {
		return err
	}

	if !missing && target != path {
		return errors.New("login link points to a different unit")
	}

	if enable && missing {
		if err := os.MkdirAll(
			filepath.Dir(link),
			privateDirectoryMode,
		); err != nil {
			return err
		}

		if err := os.Symlink(
			path,
			link,
		); err != nil {
			return err
		}
	}

	if !enable && !missing {
		if err := os.Remove(link); err != nil {
			return err
		}
	}

	_, err = userCommand(
		ctx,
		systemctlCommand,
		daemonReload,
	)

	if err != nil {
		return rollbackLogin(
			link,
			path,
			enable,
			missing,
			err,
		)
	}

	return err
}

func CheckProfileRename(name string) error {
	return checkProfileService(
		name,
		"remove the systemd user service before renaming the profile",
	)
}

func CheckProfileRemoval(name string) error {
	return checkProfileService(
		name,
		"remove the systemd user service before deleting the profile",
	)
}

func checkProfileService(
	name,
	message string,
) error {
	if runtime.GOOS != linuxPlatform {
		return nil
	}

	path, _, err := unitPath(name)

	if err != nil {
		return err
	}

	if _, err := os.Lstat(path); errors.Is(
		err,
		os.ErrNotExist,
	) {
		return nil
	}

	return errors.New(message)
}

func NotifyReady() error {
	socket := os.Getenv("NOTIFY_SOCKET")

	if runtime.GOOS != linuxPlatform || socket == "" {
		return nil
	}

	conn, err := net.DialUnix(
		unixDatagram,
		nil,
		&net.UnixAddr{Name: socket, Net: unixDatagram},
	)

	if err != nil {
		return err
	}

	_, err = conn.Write([]byte("READY=1"))
	return errors.Join(
		err,
		conn.Close(),
	)
}

const (
	linuxPlatform        = "linux"
	systemctlCommand     = "systemctl"
	dolphinEntry         = "dolphin"
	konsoleCommand       = "konsole"
	checkSkipped         = "skipped"
	installAction        = "install"
	installedMessage     = "Installed."
	statusAction         = "status"
	removeAction         = "remove"
	daemonReload         = "daemon-reload"
	systemctlShow        = "show"
	stopAction           = "stop"
	disableAction        = "disable"
	unixDatagram         = "unixgram"
	balooProvider        = "baloo"
	localSearchProvider  = "localsearch"
	zoxideProvider       = "zoxide"
	balooConfig          = "config"
	balooList            = "list"
	balooFolders         = "excludeFolders"
	trackerMarker        = ".trackerignore"
	mediaMarker          = ".nomedia"
	excludeAction        = "exclude"
	restoreAction        = "restore"
	unknownPrivacyAction = "unknown privacy action"
)

const (
	privateFileMode      = 0o600
	privateDirectoryMode = 0o700
	desktopEntryMode     = 0o644
)

const (
	discreetfsText              = ".discreetfs-*"
	enableText                  = "enable"
	logsText                    = "logs"
	onFailureText               = "on-failure"
	restartText                 = "restart"
	startText                   = "start"
	unknownSystemdOperationText = "unknown systemd operation"
)

func checkInstalledUnit(
	name string,
	data []byte,
) error {
	plain, err := Unit(
		name,
		"no",
	)

	if err != nil {
		return err
	}

	recovering, err := Unit(
		name,
		"on-failure",
	)

	if err != nil {
		return err
	}

	legacy := strings.Replace(
		plain,
		"Restart=no\nRestartSec=5s\n",
		"",
		1,
	)

	if string(data) != plain && string(data) != recovering && string(data) != legacy {
		return errors.New("installed unit differs. Review and manage it manually")
	}

	return nil
}

func rollbackLogin(
	link,
	path string,
	enable,
	missing bool,
	err error,
) error {
	switch {
	case enable && missing:
		if target, checkErr := os.Readlink(link); checkErr == nil &&
			target == path {
			return errors.Join(
				err,
				os.Remove(link),
			)
		}
	case !enable && !missing:
		return errors.Join(
			err,
			os.Symlink(
				path,
				link,
			),
		)
	}

	return err
}

func prepareSystemdUnit(
	ctx context.Context,
	action,
	name,
	restart,
	path,
	unit string,
	apply bool,
) (string, error) {
	body, err := Unit(
		name,
		restart,
	)

	if err != nil || action == generateText {
		return body, err
	}

	if !apply {
		return fmt.Sprintf(
			"Install %s and reload the user manager.\n\n%s",
			path,
			body,
		), nil
	}

	return installUnit(
		ctx,
		path,
		unit,
		body,
	)
}
