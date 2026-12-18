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
	"errors"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/mountinfo"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func verify(item mount.Active) error {
	if err := mountinfo.Verify(item); err != nil {
		return errors.New(
			"mount changed or is covered; refresh the mount list and try again",
		)
	}

	return nil
}
