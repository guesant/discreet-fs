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
	"os/exec"
	"path/filepath"
	"strings"
)

const (
	fsearchManaged     = "# DiscreetFS managed exclusion"
	fsearchEnabled     = "true"
	fsearchEntryFields = 2
)

type fsearchExclusions struct {
	start, end int
	values     map[string]string
}

func fsearchConfig(ctx context.Context) (string, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		providerTimeout,
	)
	defer cancel()
	output, err := exec.CommandContext(
		ctx,
		fsearchProvider,
		"--version",
	).Output()
	version := strings.Fields(string(output))

	if err != nil || len(version) < 2 || version[0] != "FSearch" || version[1] != "0.2.3" {
		return "", errors.New("FSearch 0.2.3 configuration interface unavailable")
	}

	dir, err := xdg(
		"XDG_CONFIG_HOME",
		".config",
	)

	if err != nil {
		return "", err
	}

	return filepath.Join(
		dir,
		fsearchProvider,
		"fsearch.conf",
	), nil
}

func parseFsearchExclusions(data string) (fsearchExclusions, error) {
	exclusions := fsearchExclusions{values: make(map[string]string)}
	inDatabase, found := false, false
	offset := 0

	for raw := range strings.SplitAfterSeq(
		data,
		"\n",
	) {
		line := strings.TrimSpace(raw)

		if strings.HasPrefix(
			line,
			"[",
		) {
			inDatabase = line == "[Database]"

			if inDatabase && found {
				return exclusions, errors.New("multiple FSearch database groups")
			}

			found = found || inDatabase

			if inDatabase {
				exclusions.start = offset
			}
		}

		offset += len(raw)

		if !inDatabase {
			continue
		}

		exclusions.end = offset
		key, value, ok := strings.Cut(
			line,
			"=",
		)
		key = strings.TrimSpace(key)

		if ok && strings.HasPrefix(
			key,
			"exclude_location",
		) {
			if _, duplicate := exclusions.values[key]; duplicate {
				return exclusions, errors.New("duplicate FSearch exclusion key")
			}

			exclusions.values[key] = strings.TrimSpace(value)
		}
	}

	if !found {
		return exclusions, errors.New("FSearch database group unavailable")
	}

	return exclusions, nil
}

func fsearchSelection(
	values map[string]string,
	path string,
) (int, bool, error) {
	matches := false

	for index := 1; index <= len(values)/fsearchEntryFields; index++ {
		value := values[fmt.Sprintf(
			"exclude_location_%d",
			index,
		)]
		enabled := values[fmt.Sprintf(
			"exclude_location_enabled_%d",
			index,
		)]

		if !filepath.IsAbs(value) || (enabled != fsearchEnabled && enabled != "false") {
			return 0, false, errors.New("unsupported or sparse FSearch exclusion list")
		}

		value = strings.ReplaceAll(
			value,
			`\\`,
			`\`,
		)

		if value == path && enabled == fsearchEnabled {
			matches = true
		}
	}

	if len(values)%fsearchEntryFields != 0 {
		return 0, false, errors.New("incomplete FSearch exclusion list")
	}

	return len(values) / fsearchEntryFields, matches, nil
}

func fsearchBlock(
	index int,
	path string,
) string {
	return fmt.Sprintf(
		"%s\nexclude_location_%d=%s\nexclude_location_enabled_%d=true\n",
		fsearchManaged,
		index,
		strings.ReplaceAll(
			path,
			`\`,
			`\\`,
		),
		index,
	)
}

func fsearchPrivacy(
	action,
	path,
	config string,
	apply bool,
) (string, error) {
	if strings.TrimSpace(path) != path {
		return "", errors.New(
			"FSearch encoding for this path requires manual configuration",
		)
	}

	data, info, err := readHistory(config)

	if err != nil {
		return "", err
	}

	original := string(data)
	exclusions, err := parseFsearchExclusions(original)

	if err != nil {
		return "", err
	}

	count, matches, err := fsearchSelection(
		exclusions.values,
		path,
	)

	if err != nil {
		return "", err
	}

	var updated string

	switch action {
	case statusAction:
		if matches {
			return "Enabled FSearch exclusion present.", nil
		}

		return "Enabled FSearch exclusion absent.", nil
	case excludeAction:
		if matches {
			return "Enabled FSearch exclusion already present.", nil
		}

		if !apply {
			return fmt.Sprintf(
				"Close FSearch, then add an enabled folder exclusion for "+
					"%q with --apply.",
				path,
			), nil
		}

		head, tail := original[:exclusions.end], original[exclusions.end:]

		if !strings.HasSuffix(
			head,
			"\n",
		) {
			head += "\n"
		}

		updated = head + fsearchBlock(
			count+1,
			path,
		) + tail
	case restoreAction:
		block := fsearchBlock(
			count,
			path,
		)
		start := strings.Index(
			original[exclusions.start:exclusions.end],
			"\n"+block,
		)

		if !matches || count == 0 || start < 0 {
			return "No removable managed FSearch entry. Check preferences if FSearch " +
				"rewrote the file or other exclusions follow it.", nil
		}

		if !apply {
			return fmt.Sprintf(
				"Close FSearch, then remove the managed folder exclusion for "+
					"%q with --apply.",
				path,
			), nil
		}

		start += exclusions.start + 1
		updated = original[:start] + original[start+len(block):]
	default:
		return "", errors.New(unknownPrivacyAction)
	}

	if err := replacePrivacyFile(
		config,
		data,
		[]byte(updated),
		info,
		info.Mode().Perm(),
	); err != nil {
		return "", err
	}

	return "FSearch configuration updated. Reopen FSearch and refresh its index as needed.", nil
}
