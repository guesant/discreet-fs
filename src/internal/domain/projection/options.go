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

package projection

import (
	"errors"
	"strings"
	"unicode/utf8"
)

type Strategy string

const (
	Compact  Strategy = "compact"
	Expanded Strategy = "expanded"
	Both     Strategy = "both"
)

type Options struct {
	Strategy     Strategy `json:"strategy"`
	CompactName  string   `json:"compactName,omitempty"`
	ExpandedName string   `json:"expandedName,omitempty"`
}

func (o Options) Validated() (Options, error) {
	if o.Strategy == "" {
		o.Strategy = Compact
	}

	switch o.Strategy {
	case Compact, Expanded:
		if o.CompactName != "" || o.ExpandedName != "" {
			return Options{}, errors.New(
				"custom projection names require --strategy both",
			)
		}
	case Both:
		if o.CompactName == "" {
			o.CompactName = "Compact"
		}

		if o.ExpandedName == "" {
			o.ExpandedName = "Expanded"
		}

		if !ValidName(o.CompactName) || !ValidName(o.ExpandedName) {
			return Options{}, errors.New("invalid custom projection name")
		}

		if o.CompactName == o.ExpandedName {
			return Options{}, errors.New("projection names must be distinct")
		}
	default:
		return Options{}, errors.New("strategy must be compact, expanded or both")
	}

	return o, nil
}

func ValidName(name string) bool {
	return len(name) > 0 && len(name) <= 255 && utf8.ValidString(name) &&
		name != "." && name != ".." && !strings.ContainsAny(
		name,
		"/\x00",
	)
}
