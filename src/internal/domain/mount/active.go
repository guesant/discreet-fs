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

package mount

const FilesystemName = "discreetfs"

type Active struct {
	ID              int     `json:"id"`
	Target          string  `json:"target"`
	ReadOnly        bool    `json:"readOnly"`
	State           string  `json:"state"`
	Config          *Config `json:"config,omitempty"`
	ProjectionStale bool    `json:"projectionStale,omitempty"`
}

const (
	ConfigAttribute = "user.discreetfs.config"
	ReloadAttribute = "user.discreetfs.reload"
)

const StatusAttribute = "user.discreetfs.status"

const (
	StateMounted      = "mounted"
	StateDisconnected = "disconnected"
	StateCovered      = "covered"
	StateInaccessible = "inaccessible"
	StateInvalid      = "invalid"
)
