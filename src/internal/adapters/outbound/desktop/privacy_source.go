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
	"path/filepath"
	"strings"
)

func PrivacyAudit(
	ctx context.Context,
	source string,
) (string, error) {
	path, err := privacyScope(source)

	if err != nil {
		return "", err
	}

	var lines []string

	for _, check := range auditPath(
		ctx,
		privacySourceName,
		path,
		false,
		false,
		true,
	) {
		lines = append(
			lines,
			fmt.Sprintf(
				"%s: %s (%s)",
				check.Name,
				check.Status,
				check.Message,
			),
		)
	}

	for _, entry := range PrivacyCoverage(ctx) {
		lines = append(
			lines,
			auditPrivacyProvider(
				ctx,
				path,
				entry,
			),
		)
	}

	lines = append(
		lines,
		"Other exposure surfaces include application and shell histories, "+
			"thumbnails, backups and mounted views.",
	)
	return strings.Join(
		lines,
		"\n",
	), nil
}

func auditPrivacyProvider(
	ctx context.Context,
	path string,
	entry PrivacyCoverageEntry,
) string {
	detail := ""

	switch entry.Provider {
	case balooProvider, localSearchProvider, plocateProvider, recollProvider, fsearchProvider:
		if entry.Exclusion == coverageVerified || entry.Exclusion == coveragePending {
			status, err := Privacy(
				ctx,
				statusAction,
				entry.Provider,
				path,
				"",
				false,
			)

			if err == nil {
				detail = status
			} else {
				detail = "Exclusion status could not be read."
			}
		}
	case zoxideProvider:
		detail = "Check exclusion status with --shell and use cleanup to review " +
			"navigation records."
	case gtkRecent, kdeRecent, autojumpProvider, autojumpBackup:
		if entry.History == coverageVerified {
			detail = auditHistory(
				path,
				entry.Provider,
			)
		}
	}

	return fmt.Sprintf(
		"%s: exclusion=%s history=%s %s",
		entry.Provider,
		entry.Exclusion,
		entry.History,
		detail,
	)
}

const unreadableHistory = "History could not be read."

func auditHistory(
	path,
	provider string,
) string {
	store, err := historyStore(provider)

	if err != nil {
		return "History could not be located."
	}

	data, _, err := readHistory(store)

	if err != nil {
		return unreadableHistory
	}

	parse := xbelRecords

	if provider == autojumpProvider || provider == autojumpBackup {
		parse = autojumpRecords
	}

	records, err := parse(
		data,
		path,
	)

	if err != nil {
		return unreadableHistory
	}

	return fmt.Sprintf(
		"%d matching local references.",
		len(records),
	)
}

func PreparePrivacySource(
	ctx context.Context,
	source string,
	providers []string,
	shell string,
	apply bool,
) (string, error) {
	path, err := privacyScope(source)

	if err != nil {
		return "", err
	}

	info, err := os.Lstat(path)
	missing := errors.Is(
		err,
		os.ErrNotExist,
	)

	if !missing && (err != nil || !info.IsDir()) {
		return "", errors.New(
			"select an existing directory or a new directory under an existing parent",
		)
	}

	if err := checkPreparation(
		ctx,
		providers,
		shell,
	); err != nil {
		return "", err
	}

	if missing {
		parent, err := os.Stat(filepath.Dir(path))

		if err != nil || !parent.IsDir() {
			return "", errors.New("source parent must be an existing directory")
		}

		if !apply {
			return fmt.Sprintf(
				"Create %q with mode 0700 and configure selected exclusions: %s",
				path,
				strings.Join(
					providers,
					", ",
				),
			), nil
		}

		if err := os.Mkdir(
			path,
			privateDirectoryMode,
		); err != nil {
			return "", err
		}
	}

	lines := []string{"Source directory ready."}
	var failures error

	for _, provider := range providers {
		output, err := Privacy(
			ctx,
			excludeAction,
			provider,
			path,
			shell,
			apply,
		)

		if err != nil {
			failures = errors.Join(
				failures,
				fmt.Errorf(
					providerErrorFormat,
					provider,
					err,
				),
			)
			continue
		}

		lines = append(
			lines,
			provider+": "+output,
		)
	}

	return strings.Join(
		lines,
		"\n",
	), failures
}

func checkPreparation(
	ctx context.Context,
	providers []string,
	shell string,
) error {
	for _, provider := range providers {
		switch provider {
		case fsearchProvider:
			if !fsearchAvailable(ctx) {
				return errors.New("review the exclusion in FSearch preferences")
			}
		case balooProvider, localSearchProvider, zoxideProvider, recollProvider:
			if _, err := privacyTool(
				ctx,
				provider,
			); err != nil {
				return fmt.Errorf(
					providerErrorFormat,
					provider,
					err,
				)
			}
		default:
			return fmt.Errorf(
				"source preparation requires a managed exclusion provider: %q",
				provider,
			)
		}

		if provider == zoxideProvider {
			switch shell {
			case bashText, zshText, fishText, privacyPowerShell:
			default:
				return errors.New(
					"choose --shell bash, zsh, fish or powershell for zoxide",
				)
			}
		}
	}

	return nil
}
