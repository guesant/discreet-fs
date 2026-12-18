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
	"fmt"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"

	"github.com/guesant/discreet-fs/src/internal/application/ports/outbound"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

type Handler struct {
	Discovery outbound.DirectoryDiscovery
}

func (h Handler) Preview(
	ctx context.Context,
	source string,
	options projection.Options,
) (*projection.Node, error) {
	names, err := h.Discovery.Directories(
		ctx,
		source,
	)

	if err != nil {
		return nil, fmt.Errorf(
			"discover source directories: %w",
			err,
		)
	}

	return projection.Build(
		names,
		options,
	)
}

func (h Handler) PreviewConfig(
	ctx context.Context,
	config mount.Config,
) (*projection.Node, error) {
	config, err := config.WithProjectionDefaults()

	if err != nil {
		return nil, err
	}

	if len(config.Sources) == 0 {
		return h.Preview(
			ctx,
			config.Source,
			config.Projection,
		)
	}

	projects, err := h.Discovery.Projects(
		ctx,
		config.Sources,
		config.Target,
	)

	if err != nil {
		return nil, err
	}

	return projection.BuildProjects(
		projects,
		config.Projection,
	)
}

func (h Handler) DiscoverConfig(
	ctx context.Context,
	config mount.Config,
) ([]string, error) {
	config, err := config.WithProjectionDefaults()

	if err != nil {
		return nil, err
	}

	if len(config.Sources) == 0 {
		return h.Discover(
			ctx,
			config.Source,
		)
	}

	projects, err := h.Discovery.Projects(
		ctx,
		config.Sources,
		config.Target,
	)

	if err != nil {
		return nil, err
	}

	paths := make(
		[]string,
		0,
		len(projects),
	)
	seen := make(map[string]bool)

	for _, project := range projects {
		if !seen[project.RealPath] {
			paths = append(
				paths,
				project.RealPath,
			)
			seen[project.RealPath] = true
		}
	}

	return paths, nil
}
