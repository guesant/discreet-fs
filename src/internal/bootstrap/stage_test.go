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
	"bytes"
	"encoding/json"
	"path/filepath"
	"strings"
	"testing"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	profileCommand   = "profile"
	originalName     = "PrivateProfile"
	duplicateCommand = "duplicate"
	copyName         = "Copy"
	exportCommand    = "export"
	importCommand    = "import"
	importedName     = "Imported"
)

func TestProfileTransferAndRedaction(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(
		xdgConfigHomeFixture,
		dir,
	)
	source := filepath.Join(
		dir,
		privatesourceFixture,
	)
	target := filepath.Join(
		dir,
		privatetargetFixture,
	)
	runStage(
		t,
		0,
		"",
		profileCommand,
		saveFixture,
		originalName,
		source,
		target,
	)
	runStage(
		t,
		0,
		"",
		profileCommand,
		duplicateCommand,
		originalName,
		copyName,
	)
	runStage(
		t,
		1,
		"",
		profileCommand,
		duplicateCommand,
		originalName,
		copyName,
	)

	exported := runStage(
		t,
		0,
		"",
		profileCommand,
		exportCommand,
		originalName,
	)
	replacement := filepath.Join(
		dir,
		"NewSource",
	)
	runStage(
		t,
		0,
		exported,
		profileCommand,
		importCommand,
		"-",
		"--name",
		importedName,
		"--source",
		replacement,
	)

	var result mount.Profile

	if err := json.Unmarshal(
		[]byte(
			runStage(
				t,
				0,
				"",
				profileCommand,
				showFixture,
				importedName,
			),
		),
		&result,
	); err != nil {
		t.Fatal(err)
	}

	if result.Config.Source != replacement || result.Config.Target != target {
		t.Fatalf(
			"unexpected imported profile: %#v",
			result,
		)
	}

	hidden := runStage(
		t,
		0,
		"",
		profileCommand,
		exportCommand,
		originalName,
		redactFixture,
	)

	if strings.Contains(
		hidden,
		privateFixture,
	) || !strings.Contains(
		hidden,
		"[redacted]",
	) {
		t.Fatalf(
			"unexpected redacted export: %q",
			hidden,
		)
	}

	runStage(
		t,
		1,
		hidden,
		profileCommand,
		importCommand,
		"-",
	)
	runStage(
		t,
		1,
		exported+"{}",
		profileCommand,
		importCommand,
		"-",
	)
	runStage(
		t,
		2,
		"",
		"doctor",
		"one",
		"two",
	)
}

func TestRenamePreservesConfiguration(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(
		"XDG_CONFIG_HOME",
		dir,
	)
	t.Setenv(
		"HOME",
		dir,
	)
	const rename = "rename"
	const renamed = "Renamed"
	source, target := filepath.Join(
		dir,
		"source",
	), filepath.Join(
		dir,
		"target",
	)
	runStage(
		t,
		0,
		"",
		profileCommand,
		"save",
		originalName,
		source,
		target,
		"--strategy",
		"both",
		"--read-only",
	)
	expected := runStage(
		t,
		0,
		"",
		profileCommand,
		exportCommand,
		originalName,
	)
	runStage(
		t,
		0,
		"",
		profileCommand,
		duplicateCommand,
		originalName,
		copyName,
	)
	runStage(
		t,
		1,
		"",
		profileCommand,
		rename,
		originalName,
		copyName,
	)

	if got := runStage(
		t,
		0,
		"",
		profileCommand,
		exportCommand,
		originalName,
	); got != expected {
		t.Fatalf(
			"collision altered the original profile: %s",
			got,
		)
	}

	runStage(
		t,
		0,
		"",
		profileCommand,
		rename,
		originalName,
		renamed,
	)
	runStage(
		t,
		1,
		"",
		profileCommand,
		"show",
		originalName,
	)

	if got := runStage(
		t,
		0,
		"",
		profileCommand,
		exportCommand,
		renamed,
	); got != strings.Replace(
		expected,
		originalName,
		renamed,
		1,
	) {
		t.Fatalf(
			"rename altered the saved configuration: %s",
			got,
		)
	}
}

func runStage(
	t *testing.T,
	want int,
	input string,
	args ...string,
) string {
	t.Helper()
	var out, diagnostics bytes.Buffer

	if code := Execute(
		args,
		strings.NewReader(input),
		&out,
		&diagnostics,
	); code != want {
		t.Fatalf(
			"Execute(%v) = %d, want %d; stderr: %s",
			args,
			code,
			want,
			diagnostics.String(),
		)
	}

	return out.String()
}

const (
	privatesourceFixture = "PrivateSource"
	saveFixture          = "save"
	showFixture          = "show"
)
