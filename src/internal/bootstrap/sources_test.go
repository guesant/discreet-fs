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

package bootstrap

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

func TestMultipleSourceProfile(t *testing.T) {
	base := t.TempDir()
	t.Setenv(
		xdgConfigHomeFixture,
		filepath.Join(
			base,
			"config",
		),
	)
	root := filepath.Join(
		base,
		"PrivateRoot",
	)
	nested := filepath.Join(
		root,
		teamFixture,
		appAPIFixture,
	)
	direct := filepath.Join(
		base,
		"PrivateDirect",
	)
	target := filepath.Join(
		base,
		privatetargetFixture,
	)

	for _, dir := range []string{
		nested,
		filepath.Join(
			root,
			"team",
			appOldFixture,
		),
		filepath.Join(
			root,
			"archive",
			appOtherFixture,
		),
		direct,
		target,
	} {
		if err := os.MkdirAll(
			dir,
			0o700,
		); err != nil {
			t.Fatal(err)
		}
	}

	profile := mount.Profile{
		Name: multipleFixture,
		Config: mount.Config{
			Target: target,
			Sources: []mount.Source{
				{
					Path:     root,
					Selector: "glob",
					Pattern:  "**/app-*",
					Include:  []string{"team/**"},
					Exclude:  []string{"**/app-old"},
					Aliases: map[string]string{
						"team/app-api": privatealiasFixture,
					},
				},
				{
					Path:     direct,
					Selector: "directory",
					Aliases:  map[string]string{".": "Docs"},
				},
				{
					Path: filepath.Join(
						base,
						"missing",
					),
					Selector: "children",
					Optional: true,
				},
			},
		},
	}
	data, err := json.Marshal(profile)

	if err != nil {
		t.Fatal(err)
	}

	runStage(
		t,
		0,
		string(data),
		profileCommand,
		"import",
		"-",
	)
	runStage(
		t,
		0,
		"",
		profileCommand,
		"duplicate",
		"multiple",
		copyFixture,
	)
	tree := runStage(
		t,
		0,
		"",
		"tree",
		profileFixture,
		copyFixture,
		jsonFixture,
	)

	if !strings.Contains(
		tree,
		"PrivateAlias",
	) || !strings.Contains(
		tree,
		nested,
	) ||
		!strings.Contains(
			tree,
			direct,
		) ||
		strings.Contains(
			tree,
			appOldFixture,
		) ||
		strings.Contains(
			tree,
			"app-other",
		) {
		t.Fatal(tree)
	}

	assertMultipleSourcePaths(
		t,
		nested,
	)
}

const (
	jsonFixture          = "--json"
	profileFixture       = "--profile"
	redactFixture        = "--redact"
	privateFixture       = "Private"
	privatealiasFixture  = "PrivateAlias"
	privatetargetFixture = "PrivateTarget"
	xdgConfigHomeFixture = "XDG_CONFIG_HOME"
	appAPIFixture        = "app-api"
	appOldFixture        = "app-old"
	appOtherFixture      = "app-other"
	copyFixture          = "copy"
	multipleFixture      = "multiple"
	teamFixture          = "team"
)

func assertMultipleSourcePaths(
	t *testing.T,
	nested string,
) {
	t.Helper()

	var paths []string
	output := runStage(
		t,
		0,
		"",
		"find",
		profileFixture,
		copyFixture,
		nested,
		jsonFixture,
	)

	if err := json.Unmarshal(
		[]byte(output),
		&paths,
	); err != nil || len(paths) != 1 {
		t.Fatalf(
			"unexpected paths: %s",
			output,
		)
	}

	output = runStage(
		t,
		0,
		"",
		"resolve",
		profileFixture,
		copyFixture,
		paths[0]+"/README",
		"--json",
	)
	var resolved string

	if err := json.Unmarshal(
		[]byte(output),
		&resolved,
	); err != nil ||
		resolved != filepath.Join(
			nested,
			"README",
		) {
		t.Fatal(output)
	}

	hidden := runStage(
		t,
		0,
		"",
		"profile",
		"export",
		"copy",
		redactFixture,
	)

	for _, private := range []string{privateFixture, "app-api", "app-old", "team/"} {
		if strings.Contains(
			hidden,
			private,
		) {
			t.Fatal(hidden)
		}
	}
}
