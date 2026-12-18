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

package tui

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/config"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/filesystem"
	mountquery "github.com/guesant/discreet-fs/src/internal/application/queries/mount"
	profilequery "github.com/guesant/discreet-fs/src/internal/application/queries/profile"
	projectionquery "github.com/guesant/discreet-fs/src/internal/application/queries/projection"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func TestProfileProjectionAndReview(t *testing.T) {
	base := t.TempDir()
	t.Setenv(
		"XDG_CONFIG_HOME",
		filepath.Join(
			base,
			"config",
		),
	)
	first := filepath.Join(
		base,
		"first",
	)
	second := filepath.Join(
		base,
		"second",
	)
	target := filepath.Join(
		base,
		"view",
	)

	for _, dir := range []string{first, second, target} {
		if err := os.Mkdir(
			dir,
			0o700,
		); err != nil {
			t.Fatal(err)
		}
	}

	store := config.Profiles{}
	profile := mount.Profile{
		Name: "work",
		Config: mount.Config{
			Target: target,
			Sources: []mount.Source{
				{
					Path:     first,
					Selector: directoryFixture,
					Aliases:  map[string]string{".": alphaFixture},
				},
				{
					Path:     second,
					Selector: "directory",
					Aliases:  map[string]string{".": betaFixture},
				},
			},
		},
	}

	if err := store.Save(
		t.Context(),
		profile,
	); err != nil {
		t.Fatal(err)
	}

	handler := projectionquery.Handler{Discovery: filesystem.Discovery{}}
	m := &model{
		ctx: t.Context(),
		services: Services{
			Profiles: profilequery.Queries{Store: store},
			Preview:  handler,
			Validate: mountquery.Validation{
				Paths:      filesystem.MountPaths{},
				Projection: handler,
			},
		},
	}
	message, ok := m.previewProfile(profile.Name)().(result)

	if !ok {
		t.Fatal("unexpected preview message")
	}

	if message.err != nil || message.screen != preview {
		t.Fatalf(
			"preview failed: %+v",
			message,
		)
	}

	lines := strings.Join(
		message.lines,
		"\n",
	)

	if !strings.Contains(
		lines,
		"Alpha",
	) || !strings.Contains(
		lines,
		"Beta",
	) {
		t.Fatal(lines)
	}

	reviewMessage := m.reviewProfile(
		profile.Name,
		mount.Background,
	)

	if reviewMessage.err != nil || reviewMessage.screen != review {
		t.Fatalf(
			"review failed: %+v",
			reviewMessage,
		)
	}

	if len(reviewMessage.config.Sources) != 2 || reviewMessage.config.Mode != mount.Background {
		t.Fatalf(
			"unexpected mount config: %+v",
			reviewMessage.config,
		)
	}
}

const (
	alphaFixture     = "Alpha"
	betaFixture      = "Beta"
	directoryFixture = "directory"
)
