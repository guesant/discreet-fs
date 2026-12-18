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
	"crypto/rand"
	"crypto/sha256"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/completion"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/config"
)

func PrivacyProviders(ctx context.Context) string {
	entries := PrivacyCoverage(ctx)
	lines := make(
		[]string,
		0,
		len(entries),
	)

	for _, entry := range entries {
		lines = append(
			lines,
			fmt.Sprintf(
				"%s: exclusion=%s history=%s",
				entry.Provider,
				entry.Exclusion,
				entry.History,
			),
		)
	}

	return strings.Join(
		lines,
		"\n",
	)
}

func privacyTool(
	ctx context.Context,
	provider string,
) (string, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		providerTimeout,
	)
	defer cancel()

	switch provider {
	case balooProvider:
		for _, name := range []string{balooCtl6, balooCtl5} {
			path, err := exec.LookPath(name)

			// #nosec G204 -- Only the known Baloo executable names are resolved.
			if err == nil && exec.CommandContext(
				ctx,
				path,
				balooConfig,
				balooList,
				balooFolders,
			).Run() == nil {
				return path, nil
			}
		}
	case localSearchProvider:
		data, err := exec.CommandContext(
			ctx,
			"gsettings",
			"get",
			"org.freedesktop.Tracker3.Miner.Files",
			"ignored-directories-with-content",
		).Output()

		if err == nil {
			for _, marker := range []string{trackerMarker, mediaMarker} {
				if strings.Contains(
					string(data),
					"'"+marker+"'",
				) {
					return marker, nil
				}
			}
		}
	case recollProvider:
		return recollMarker(ctx)
	case zoxideProvider:
		return exec.LookPath(zoxideProvider)
	}

	return "", errors.New("provider or supported exclusion mechanism is unavailable")
}

func Privacy(
	ctx context.Context,
	action,
	provider,
	source,
	shell string,
	apply bool,
) (string, error) {
	path, err := privacyScope(source)

	if err != nil {
		return "", err
	}

	if apply {
		release, err := lockPrivacy()

		if err != nil {
			return "", err
		}

		defer release()
	}

	if action == excludeAction {
		info, err := os.Stat(path)

		if err != nil || !info.IsDir() {
			return "", errors.New("select an existing source directory")
		}
	}

	switch provider {
	case plocateProvider:
		return manualPrivacy(
			action,
			provider,
			path,
			apply,
		)
	case fsearchProvider:
		if file, err := fsearchConfig(ctx); err == nil {
			return fsearchPrivacy(
				action,
				path,
				file,
				apply,
			)
		}

		return manualPrivacy(
			action,
			provider,
			path,
			apply,
		)
	case balooProvider, localSearchProvider, zoxideProvider, recollProvider:
	default:
		return "", errors.New(unknownPrivacyProvider)
	}

	key := fmt.Sprintf(
		"%x",
		sha256.Sum256([]byte(path)),
	)

	if provider == zoxideProvider {
		return zoxide(
			ctx,
			action,
			path,
			shell,
			key,
			apply,
		)
	}

	return managedPrivacy(
		ctx,
		action,
		provider,
		path,
		key,
		apply,
	)
}

func managedPrivacy(
	ctx context.Context,
	action,
	provider,
	path,
	key string,
	apply bool,
) (string, error) {
	dirs, err := config.Resolve()

	if err != nil {
		return "", err
	}

	receipt := filepath.Join(
		dirs.State,
		privacyText,
		provider+"-"+key,
	)
	previous, err := owned(receipt)

	if err != nil && !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return "", err
	}

	tool, toolErr := privacyTool(
		ctx,
		provider,
	)

	if toolErr != nil &&
		(!markerProvider(provider) || action != restoreAction || previous == nil) {
		if provider == recollProvider {
			return manualPrivacy(
				action,
				provider,
				path,
				apply,
			)
		}

		return "", toolErr
	}

	if markerProvider(provider) {
		return markerPrivacy(
			provider,
			action,
			path,
			tool,
			receipt,
			previous,
			apply,
		)
	}

	if provider != balooProvider {
		return "", errors.New("unknown provider")
	}

	return baloo(
		ctx,
		action,
		tool,
		path,
		receipt,
		previous != nil,
		apply,
	)
}

func markerProvider(provider string) bool {
	return provider == localSearchProvider || provider == recollProvider
}

func markerPrivacy(
	provider,
	action,
	path,
	marker,
	receipt string,
	previous []byte,
	apply bool,
) (string, error) {
	if previous != nil {
		recorded, _, ok := strings.Cut(
			strings.TrimPrefix(
				string(previous),
				managed,
			),
			"\n",
		)

		valid := recorded == mediaMarker || recorded == trackerMarker

		if provider == recollProvider {
			valid = validRecollMarker(recorded)
		}

		if !ok || !valid {
			return "", errors.New("invalid marker receipt")
		}

		if recorded != marker && action == excludeAction {
			return "", errors.New(
				"restore the previous managed marker before applying an exclusion",
			)
		}

		marker = recorded
	}

	target := filepath.Join(
		path,
		marker,
	)
	data, err := owned(target)
	exists := !errors.Is(
		err,
		os.ErrNotExist,
	)
	matches := previous != nil && err == nil && string(data) == string(previous)

	switch action {
	case statusAction:
		if matches {
			return "Managed marker present.", nil
		}

		if exists {
			return "A marker exists outside DiscreetFS management.", nil
		}

		return "Marker absent.", nil
	case excludeAction:
		return installMarker(
			target,
			marker,
			receipt,
			previous,
			exists,
			matches,
			apply,
		)
	case restoreAction:
		return restoreMarker(
			target,
			receipt,
			previous != nil,
			exists,
			matches,
			apply,
		)
	default:
		return "", errors.New(unknownPrivacyAction)
	}
}

func baloo(
	ctx context.Context,
	action,
	tool,
	path,
	receipt string,
	recorded,
	apply bool,
) (string, error) {
	if strings.Contains(
		path,
		"$HOME",
	) {
		return "", errors.New("baloo cannot safely remove this literal path")
	}

	run := func(
		verb string,
		args ...string,
	) (string, error) {
		// #nosec G204 -- Baloo receives the path as a separate argument.
		data, err := exec.CommandContext(
			ctx,
			tool,
			append(
				[]string{balooConfig, verb, balooFolders},
				args...,
			)...,
		).Output()

		if err != nil {
			return "", errors.New(
				"baloo rejected the operation. Check explicit inclusions",
			)
		}

		return string(data), nil
	}
	listed := func() (bool, error) {
		data, err := run(balooList)

		for line := range strings.SplitSeq(
			data,
			"\n",
		) {
			if strings.TrimRight(
				strings.TrimLeft(
					line,
					"\t ",
				),
				"/",
			) == path {
				return true, err
			}
		}

		return false, err
	}
	present, err := listed()

	if err != nil {
		return "", err
	}

	switch action {
	case statusAction:
		if present {
			return "Source is in the Baloo exclusion list.", nil
		}

		return "Source is absent from the Baloo exclusion list.", nil
	case excludeAction:
		if !present {
			if err := checkBalooRoots(
				ctx,
				tool,
				path,
			); err != nil {
				return "", err
			}
		}

		return addBaloo(
			path,
			receipt,
			present,
			apply,
			run,
			listed,
		)
	case restoreAction:
		return removeBaloo(
			path,
			receipt,
			present,
			recorded,
			apply,
			run,
			listed,
		)
	default:
		return "", errors.New(unknownPrivacyAction)
	}
}

func checkBalooRoots(
	ctx context.Context,
	tool,
	path string,
) error {
	// #nosec G204 -- Only the resolved Baloo executable and literal arguments are used.
	data, err := exec.CommandContext(
		ctx,
		tool,
		balooConfig,
		balooList,
		"includeFolders",
	).Output()

	if err != nil {
		return errors.New("could not read Baloo included folders")
	}

	for line := range strings.SplitSeq(
		string(data),
		"\n",
	) {
		root := filepath.Clean(line)

		if filepath.IsAbs(root) && (root == "/" || inPrivacyScope(
			path,
			root,
		)) && path != root {
			return nil
		}
	}

	return errors.New("select a directory below a Baloo included folder")
}

func zoxide(
	ctx context.Context,
	action,
	path,
	shell,
	key string,
	apply bool,
) (string, error) {
	if strings.Contains(
		path,
		":",
	) {
		return "", errors.New(
			"zoxide uses colons as separators and cannot represent this path",
		)
	}

	if action == excludeAction {
		if _, err := privacyTool(
			ctx,
			zoxideProvider,
		); err != nil {
			return "", err
		}
	}

	pattern := strings.NewReplacer(
		"*",
		"[*]",
		"?",
		"[?]",
		"[",
		"[[]",
		"]",
		"[]]",
	).Replace(path)
	globs := pattern + ":" + pattern + "/*"
	posix := func(value string) string {
		return "'" + strings.ReplaceAll(
			value,
			"'",
			"'\"'\"'",
		) + "'"
	}
	snippet := "export _ZO_EXCLUDE_DIRS=\"${_ZO_EXCLUDE_DIRS-$HOME}\"" + posix(":"+globs) + "\n"

	switch shell {
	case bashText, zshText:
	case fishText:
		quoted := "'" + strings.NewReplacer(
			"\\",
			"\\\\",
			"'",
			"\\'",
		).Replace(":"+globs) + "'"
		snippet = `if not set -q _ZO_EXCLUDE_DIRS
    set -gx _ZO_EXCLUDE_DIRS "$HOME"
end
set -gx _ZO_EXCLUDE_DIRS "$_ZO_EXCLUDE_DIRS"` + quoted + "\n"
	case privacyPowerShell:
		quoted := "'" + strings.ReplaceAll(
			":"+globs,
			"'",
			"''",
		) + "'"
		snippet = `if ($null -eq $env:_ZO_EXCLUDE_DIRS) { $env:_ZO_EXCLUDE_DIRS = $HOME }
$env:_ZO_EXCLUDE_DIRS += ` + quoted + "\n"
	default:
		return "", errors.New("select bash, zsh, fish, or powershell with --shell")
	}

	return completion.ZoxideBlock(
		ctx,
		shell,
		key,
		action,
		snippet,
		apply,
	)
}

const (
	providerTimeout = 3 * time.Second
)

func installMarker(
	target,
	marker,
	receipt string,
	previous []byte,
	exists,
	matches,
	apply bool,
) (string, error) {
	if exists {
		if matches {
			return "Managed marker already present.", nil
		}

		if previous != nil {
			return "", errors.New("the managed marker was modified")
		}

		return "A marker already exists. It was preserved.", nil
	}

	if !apply {
		return fmt.Sprintf(
			"Create marker %q",
			target,
		), nil
	}

	if previous == nil {
		previous = []byte(
			fmt.Sprintf(
				"%s%s\n%x\n",
				managed,
				marker,
				rand.Text(),
			),
		)

		if err := installFile(
			receipt,
			string(previous),
			privateFileMode,
		); err != nil {
			return "", err
		}
	}

	if err := installFile(
		target,
		string(previous),
		privateFileMode,
	); err != nil {
		return "", err
	}

	return "Marker installed.", nil
}

func restoreMarker(
	target,
	receipt string,
	recorded,
	exists,
	matches,
	apply bool,
) (string, error) {
	if !recorded {
		return "No managed marker.", nil
	}

	if exists && !matches {
		return "", errors.New("the marker changed. Review it manually")
	}

	if !apply {
		return fmt.Sprintf(
			"Remove managed marker %q",
			target,
		), nil
	}

	if exists {
		if err := os.Remove(target); err != nil {
			return "", err
		}
	}

	return "Marker restored.", os.Remove(receipt)
}

func addBaloo(
	path,
	receipt string,
	present,
	apply bool,
	run func(
		string,
		...string,
	) (string, error),
	listed func() (bool, error),
) (string, error) {
	if present {
		return "Baloo exclusion already exists.", nil
	}

	if !apply {
		return fmt.Sprintf(
			"Add Baloo exclusion for %q",
			path,
		), nil
	}

	if _, err := run(
		"add",
		path,
	); err != nil {
		return "", err
	}

	if present, err := listed(); err != nil || !present {
		return "", errors.New("could not verify the Baloo exclusion")
	}

	if err := installFile(
		receipt,
		managed,
		privateFileMode,
	); err != nil {
		_, rollbackErr := run(
			"rm",
			path,
		)
		return "", errors.Join(
			err,
			rollbackErr,
		)
	}

	return "Baloo exclusion added.", nil
}

func removeBaloo(
	path,
	receipt string,
	present,
	recorded,
	apply bool,
	run func(
		string,
		...string,
	) (string, error),
	listed func() (bool, error),
) (string, error) {
	if !recorded {
		return "No managed Baloo exclusion.", nil
	}

	if !apply {
		return fmt.Sprintf(
			"Remove managed Baloo exclusion for %q",
			path,
		), nil
	}

	if present {
		if _, err := run(
			"rm",
			path,
		); err != nil {
			return "", err
		}

		if present, err := listed(); err != nil || present {
			return "", errors.New("could not verify removal of the Baloo exclusion")
		}
	}

	return "Baloo exclusion restored.", os.Remove(receipt)
}

const (
	privacyText = "privacy"
)
