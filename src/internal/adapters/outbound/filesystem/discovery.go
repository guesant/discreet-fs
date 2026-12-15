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

package filesystem

import (
	"context"
	"os"
)

type Discovery struct{}

func (Discovery) Directories(
	ctx context.Context,
	source string,
) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(source)

	if err != nil {
		return nil, err
	}

	names := make(
		[]string,
		0,
		len(entries),
	)

	for _, entry := range entries {
		if entry.IsDir() {
			names = append(
				names,
				entry.Name(),
			)
		}
	}

	return names, nil
}
