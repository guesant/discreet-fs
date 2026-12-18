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

import (
	"errors"

	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

type Mode string

const (
	Foreground Mode = "foreground"
	Background Mode = "background"
)

type Config struct {
	Source     string             `json:"source,omitempty"`
	Sources    []Source           `json:"sources,omitempty"`
	Target     string             `json:"target"`
	Projection projection.Options `json:"projection"`
	Mode       Mode               `json:"mode,omitempty"`
	ReadOnly   bool               `json:"readOnly"`
}

func (c Config) Validated() (Config, error) {
	if c.Mode != Foreground && c.Mode != Background {
		return Config{}, errors.New("select exactly one execution mode")
	}

	return c.WithProjectionDefaults()
}

func (c Config) WithProjectionDefaults() (Config, error) {
	if c.Target == "" {
		return Config{}, errors.New("mount point is required")
	}

	if (c.Source == "") == (len(c.Sources) == 0) {
		return Config{}, errors.New("provide either source or sources")
	}

	if err := ValidateSources(c.Sources); err != nil {
		return Config{}, err
	}

	options, err := c.Projection.Validated()

	if err != nil {
		return Config{}, err
	}

	c.Projection = options
	return c, nil
}
