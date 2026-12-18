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
)

func TestSupportReportConcealsLocalIdentifiers(t *testing.T) {
	dir := t.TempDir()
	t.Setenv(
		xdgConfigHomeFixture,
		dir,
	)
	t.Setenv(
		"SHELL",
		filepath.Join(
			dir,
			"PrivateShell",
		),
	)
	t.Setenv(
		"XDG_CURRENT_DESKTOP",
		"PrivateDesktop",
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

	preview := runStage(
		t,
		0,
		"",
		diagnosticsFixture,
		"preview",
		profileFixture,
		originalName,
	)

	if !json.Valid([]byte(preview)) || !strings.Contains(
		preview,
		"cannot resolve directory",
	) {
		t.Fatalf(
			"expected JSON with the saved profile audit: %s",
			preview,
		)
	}

	file := filepath.Join(
		dir,
		"bundle.json",
	)
	runStage(
		t,
		0,
		"",
		diagnosticsFixture,
		bundleFixture,
		profileFixture,
		originalName,
		outputFixture,
		file,
	)
	// #nosec G304 -- The file is created in the test temporary directory.
	bundle, err := os.ReadFile(file)

	if err != nil {
		t.Fatal(err)
	}

	runStage(
		t,
		1,
		"",
		diagnosticsFixture,
		"bundle",
		"--output",
		file,
	)
	issue := runStage(
		t,
		0,
		"",
		"diagnostics",
		"issue",
		profileFixture,
		originalName,
	)

	if !json.Valid(bundle) || !strings.Contains(
		issue,
		"## Steps to reproduce",
	) {
		t.Fatal("expected a JSON bundle and a Markdown issue draft")
	}

	for _, output := range []string{preview, string(bundle), issue} {
		if strings.Contains(
			output,
			privateFixture,
		) || strings.Contains(
			output,
			dir,
		) {
			t.Fatalf(
				"report contains a local identifier: %s",
				output,
			)
		}
	}
}

const (
	outputFixture      = "--output"
	bundleFixture      = "bundle"
	diagnosticsFixture = "diagnostics"
)
