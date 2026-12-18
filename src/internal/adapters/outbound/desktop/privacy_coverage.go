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
	"path/filepath"
	"runtime"
	"strings"
	"unicode"
)

const (
	plocateProvider = "plocate"
	fsearchProvider = "fsearch"
	recollProvider  = "recoll"
)

const (
	balooCtl6              = "balooctl6"
	balooCtl5              = "balooctl"
	recollIndex            = "recollindex"
	unknownPrivacyProvider = "unknown privacy provider"
	privacyPowerShell      = "powershell"
	privacyDataEnv         = "XDG_DATA_HOME"
	privacyDataPath        = ".local/share"
	noHistoryMatches       = "No matching references."
	privacySourceName      = "source"
	providerErrorFormat    = "%s: %w"
)

type PrivacyCoverageEntry struct {
	Provider       string `json:"provider"`
	Exclusion      string `json:"exclusion"`
	History        string `json:"history"`
	Recommendation string `json:"recommendation,omitempty"`
}

func PrivacyApplications() string {
	return available(
		[]string{
			balooCtl6,
			balooCtl5,
			"localsearch",
			"tracker3",
			plocateProvider,
			fsearchProvider,
			recollProvider,
			recollIndex,
			zoxideProvider,
			autojumpProvider,
			nautilusText,
			dolphinEntry,
			thunarText2,
		},
	)
}

const (
	coverageUnavailable = "unavailable"
	coverageVerified    = "verified"
	coveragePending     = "pending"
	coverageUnsupported = "unsupported"
)

func PrivacyCoverage(ctx context.Context) []PrivacyCoverageEntry {
	providers := []string{
		balooProvider,
		localSearchProvider,
		zoxideProvider,
		plocateProvider,
		fsearchProvider,
		recollProvider,
		autojumpProvider,
		autojumpBackup,
		gtkRecent,
		kdeRecent,
	}
	result := make(
		[]PrivacyCoverageEntry,
		0,
		len(providers),
	)

	for _, provider := range providers {
		result = append(
			result,
			providerCoverage(
				ctx,
				provider,
			),
		)
	}

	return result
}

func providerCoverage(
	ctx context.Context,
	provider string,
) PrivacyCoverageEntry {
	entry := PrivacyCoverageEntry{
		Provider:  provider,
		Exclusion: coverageUnsupported,
		History:   coverageUnsupported,
	}

	switch provider {
	case gtkRecent, kdeRecent, autojumpProvider, autojumpBackup:
		entry.History = coverageUnavailable

		if runtime.GOOS == linuxPlatform {
			entry.History = providerHistoryCoverage(provider)
		}

		if entry.History == coverageVerified {
			entry.Recommendation = "Review selected references with privacy cleanup."
		}
	default:
		entry.Exclusion = coverageUnavailable

		if provider == zoxideProvider {
			entry.History = coverageUnavailable
		}

		if runtime.GOOS == linuxPlatform {
			addExclusionCoverage(
				ctx,
				&entry,
			)
		}
	}

	return entry
}

func addExclusionCoverage(
	ctx context.Context,
	entry *PrivacyCoverageEntry,
) {
	provider := entry.Provider
	var managed bool

	if provider == fsearchProvider {
		managed = fsearchAvailable(ctx)
	} else {
		_, err := privacyTool(
			ctx,
			provider,
		)
		managed = err == nil
	}

	switch {
	case managed:
		entry.Exclusion = coverageVerified
		entry.Recommendation = "Preview with privacy exclude."

		if provider == zoxideProvider {
			entry.History = coveragePending
			entry.Recommendation = "Choose a shell for exclusions. Use cleanup to " +
				"review history."
		}
	default:
		addManualCoverage(entry)
	}
}

func addManualCoverage(entry *PrivacyCoverageEntry) {
	provider := entry.Provider

	switch provider {
	case plocateProvider, recollProvider, fsearchProvider:
		if _, err := exec.LookPath(provider); err == nil {
			entry.Exclusion = coveragePending
			entry.Recommendation = "Review configuration with privacy exclude."
		}
	}
}

func providerHistoryCoverage(provider string) string {
	path, err := historyStore(provider)

	if err != nil {
		return coveragePending
	}

	return historyCoverage(
		provider,
		path,
	)
}

func historyCoverage(
	provider,
	path string,
) string {
	data, _, err := readHistory(path)

	if errors.Is(
		err,
		os.ErrNotExist,
	) {
		return coverageUnavailable
	}

	if err != nil {
		return coveragePending
	}

	parse := xbelRecords

	if provider == autojumpProvider || provider == autojumpBackup {
		parse = autojumpRecords
	}

	if _, err := parse(
		data,
		"/",
	); err != nil {
		return coveragePending
	}

	return coverageVerified
}

func manualPrivacy(
	action,
	provider,
	path string,
	apply bool,
) (string, error) {
	if _, err := exec.LookPath(provider); err != nil {
		return "", errors.New("provider executable unavailable")
	}

	if apply || action == restoreAction {
		return "", errors.New("review and change the provider configuration directly")
	}

	switch provider {
	case plocateProvider:
		if strings.ContainsRune(
			path,
			'"',
		) || strings.ContainsFunc(
			path,
			unicode.IsSpace,
		) {
			return "", errors.New("PRUNEPATHS cannot represent this path")
		}

		data, _, err := readHistory("/etc/updatedb.conf")

		if err != nil {
			return "", err
		}

		value, err := prunePaths(string(data))

		if err != nil {
			return "", err
		}

		for directory := range strings.FieldsSeq(value) {
			directory = filepath.Clean(directory)

			if directory == "/" || inPrivacyScope(
				path,
				directory,
			) {
				return "PRUNEPATHS already covers the selected directory.", nil
			}
		}

		if action == statusAction {
			return "No matching PRUNEPATHS entry.", nil
		}

		value = strings.TrimSpace(value + " " + path)
		return fmt.Sprintf(
			"Review /etc/updatedb.conf with its administrator and set "+
				"PRUNEPATHS = \"%s\"",
			value,
		), nil
	case fsearchProvider:
		return fmt.Sprintf(
			"Review FSearch database preferences and add or verify an enabled "+
				"full-path folder exclusion for %q.",
			path,
		), nil
	case recollProvider:
		return fmt.Sprintf(
			"Review Recoll indexing configuration and add or verify %q in "+
				"Skipped paths for the active configuration.",
			path,
		), nil
	default:
		return "", errors.New(unknownPrivacyProvider)
	}
}

func prunePaths(data string) (string, error) {
	var value string
	found := false

	for line := range strings.SplitSeq(
		data,
		"\n",
	) {
		key, rest, ok := strings.Cut(
			line,
			"=",
		)

		if !ok || strings.TrimSpace(key) != "PRUNEPATHS" {
			continue
		}

		quoted, ok := strings.CutPrefix(
			strings.TrimSpace(rest),
			"\"",
		)
		pathList, suffix, closed := strings.Cut(
			quoted,
			"\"",
		)
		suffix = strings.TrimSpace(suffix)

		if found || !ok || !closed || (suffix != "" && !strings.HasPrefix(
			suffix,
			"#",
		)) ||
			strings.ContainsFunc(
				pathList,
				unicode.IsControl,
			) {
			return "", errors.New(
				"review the unsupported PRUNEPATHS configuration manually",
			)
		}

		value, found = pathList, true
	}

	return value, nil
}

func DemoWorkspace(parent string) (string, error) {
	workspace, err := os.MkdirTemp(
		parent,
		"discreetfs-demo-",
	)

	if err != nil {
		return "", err
	}

	for _, name := range []string{privacySourceName, "source/Amber", "source/Amble", "view"} {
		if err := os.Mkdir(
			filepath.Join(
				workspace,
				name,
			),
			privateDirectoryMode,
		); err != nil {
			return "", errors.Join(
				err,
				os.RemoveAll(workspace),
			)
		}
	}

	err = os.WriteFile(
		filepath.Join(
			workspace,
			privacySourceName,
			"Amber",
			"example.txt",
		),
		[]byte("Fictional workspace for the DiscreetFS privacy tutorial.\n"),
		privateFileMode,
	)

	if err != nil {
		return "", errors.Join(
			err,
			os.RemoveAll(workspace),
		)
	}

	return workspace, nil
}

func fsearchAvailable(ctx context.Context) bool {
	path, err := fsearchConfig(ctx)

	if err != nil {
		return false
	}

	_, err = fsearchPrivacy(
		statusAction,
		"",
		path,
		false,
	)
	return err == nil
}
