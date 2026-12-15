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
	"context"
	"errors"
	"path/filepath"

	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

func (h Handler) Resolve(
	ctx context.Context,
	source string,
	options projection.Options,
	virtualPath string,
) (string, error) {
	tree, err := h.Preview(
		ctx,
		source,
		options,
	)

	if err != nil {
		return "", err
	}

	relative, err := tree.Resolve(virtualPath)

	if err != nil {
		return "", err
	}

	return filepath.Abs(
		filepath.Join(
			source,
			relative,
		),
	)
}

func (h Handler) Find(
	ctx context.Context,
	source string,
	options projection.Options,
	directory string,
) ([]string, error) {
	if directory == "" {
		return nil, errors.New("directory name is required")
	}

	tree, err := h.Preview(
		ctx,
		source,
		options,
	)

	if err != nil {
		return nil, err
	}

	return tree.Find(directory), nil
}

func (h Handler) Discover(
	ctx context.Context,
	source string,
) ([]string, error) {
	return h.Discovery.Directories(
		ctx,
		source,
	)
}
