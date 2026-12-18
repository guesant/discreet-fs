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
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func TestSourceSelection(t *testing.T) {
	base := t.TempDir()
	root := filepath.Join(
		base,
		"root",
	)
	target := filepath.Join(
		base,
		targetFixture,
	)
	direct := filepath.Join(
		root,
		projectFixture,
	)
	nested := filepath.Join(
		root,
		"deep",
		"Project",
	)

	for _, dir := range []string{target, direct, nested} {
		if err := os.MkdirAll(
			dir,
			0o700,
		); err != nil {
			t.Fatal(err)
		}
	}

	if err := os.Symlink(
		direct,
		filepath.Join(
			root,
			linkedFixture,
		),
	); err != nil {
		t.Skip(err)
	}

	sources := make(
		[]mount.Source,
		1,
		2,
	)
	sources[0] = mount.Source{Path: root, Selector: "glob", Pattern: "**/Project"}
	discovery := Discovery{}

	if _, err := discovery.Projects(
		t.Context(),
		sources,
		target,
	); !strings.Contains(
		errorText(err),
		"sources 1 and 1",
	) {
		t.Fatalf(
			"expected duplicate name diagnostic, got %v",
			err,
		)
	}

	sources[0].Aliases = map[string]string{"deep/Project": "Other"}
	sources = append(
		sources,
		mount.Source{Path: direct, Selector: "directory"},
	)
	projects, err := discovery.Projects(
		t.Context(),
		sources,
		target,
	)

	if err != nil || len(projects) != 2 {
		t.Fatalf(
			"expected two unique projects, got %v (%v)",
			projects,
			err,
		)
	}

	sources[0].Pattern = "linked"
	projects, err = discovery.Projects(
		t.Context(),
		sources[:1],
		target,
	)

	if err != nil || len(projects) != 0 {
		t.Fatalf(
			"selector followed a symlink: %v (%v)",
			projects,
			err,
		)
	}
}

func TestOptionalSourceOverlap(t *testing.T) {
	base := t.TempDir()
	target := filepath.Join(
		base,
		"target",
	)

	if err := os.Mkdir(
		target,
		0o700,
	); err != nil {
		t.Fatal(err)
	}

	link := filepath.Join(
		base,
		"link",
	)

	if err := os.Symlink(
		target,
		link,
	); err != nil {
		t.Skip(err)
	}

	config := []mount.Source{
		{
			Path: filepath.Join(
				link,
				"missing",
			),
			Selector: "children",
			Optional: true,
		},
	}

	if _, err := (Discovery{}).Projects(
		t.Context(),
		config,
		target,
	); !strings.Contains(
		errorText(err),
		"disjoint",
	) {
		t.Fatalf(
			"expected overlap, got %v",
			err,
		)
	}

	config[0].Path = filepath.Join(
		base,
		"optional",
	)
	projects, err := (Discovery{}).Projects(
		t.Context(),
		config,
		target,
	)

	if err != nil || len(projects) != 0 {
		t.Fatalf(
			"expected empty projection, got %v (%v)",
			projects,
			err,
		)
	}

	if err := os.MkdirAll(
		filepath.Join(
			config[0].Path,
			"Recovered",
		),
		0o700,
	); err != nil {
		t.Fatal(err)
	}

	projects, err = (Discovery{}).Projects(
		t.Context(),
		config,
		target,
	)

	if err != nil || len(projects) != 1 {
		t.Fatalf(
			"expected recovered project, got %v (%v)",
			projects,
			err,
		)
	}
}

func errorText(err error) string {
	if err != nil {
		return err.Error()
	}

	return ""
}

const (
	projectFixture = "Project"
	linkedFixture  = "linked"
	targetFixture  = "target"
)
