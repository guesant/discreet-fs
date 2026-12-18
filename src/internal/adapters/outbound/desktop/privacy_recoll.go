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
	"os/exec"
	"path/filepath"
	"strings"
	"unicode"
)

func recollMarker(ctx context.Context) (string, error) {
	if _, err := exec.LookPath(recollIndex); err != nil {
		return "", err
	}

	folder, err := xdg(
		"RECOLL_CONFDIR",
		".recoll",
	)

	if err != nil {
		return "", err
	}

	data, _, err := readHistory(
		filepath.Join(
			folder,
			"recoll.conf",
		),
	)

	if err != nil {
		return "", err
	}

	var marker string
	inSection := false

	for line := range strings.SplitSeq(
		string(data),
		"\n",
	) {
		line = strings.TrimSpace(line)

		if strings.HasPrefix(
			line,
			"[",
		) {
			inSection = true
		}

		key, value, found := strings.Cut(
			line,
			"=",
		)

		if found && strings.TrimSpace(key) == "nowalkfn" {
			value = strings.TrimSpace(value)

			if inSection || marker != "" || !validRecollMarker(value) {
				return "", errors.New(
					"recoll needs one global literal nowalkfn filename",
				)
			}

			marker = value
		}
	}

	if marker == "" {
		return "", errors.New("no explicit Recoll nowalkfn marker configured")
	}

	return marker, ctx.Err()
}

func validRecollMarker(name string) bool {
	return name != "" && name != "." && name != ".." && !strings.ContainsAny(
		name,
		"/\\",
	) &&
		strings.IndexFunc(
			name,
			func(r rune) bool {
				return !unicode.IsLetter(r) && !unicode.IsNumber(r) &&
					!strings.ContainsRune(
						"._-",
						r,
					)
			},
		) == -1
}
