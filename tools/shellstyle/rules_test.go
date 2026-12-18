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

package main

import (
	"slices"
	"strings"
	"testing"
)

const fixtureName = "fixture.sh"

func TestRules(t *testing.T) {
	const conditional = "if true; then\n  echo item\nfi\n"
	cases := []struct {
		rule   string
		source string
	}{
		{"SH001", "echo one two three four\n"},
		{"SH002", "echo \"$(pwd)\"\n"},
		{"SH003", "if [[ -f a && -f b || -f c ]]; then\n  echo bad\nfi\n"},
		{"SH005", "case x in\n  x) echo bad ;;\nesac\n"},
		{"SH007", "bash -c 'echo one; echo two'\n"},
		{
			"SH008",
			"#" + strings.Repeat(
				"x",
				80,
			),
		},
		{
			"SH009",
			"many() {\n" + strings.Repeat(
				"  echo item\n",
				21,
			) + "}\n",
		},
		{
			"SH010",
			strings.Repeat(
				"echo item\n",
				151,
			),
		},
		{
			"SH011",
			strings.Repeat(
				conditional,
				5,
			),
		},
		{
			"SH012",
			strings.Repeat(
				conditional,
				6,
			),
		},
		{
			"SH013",
			"if true; then\n  if true; then\n    if true; then\n" +
				"      echo item\n    fi\n  fi\nfi\n",
		},
		{"SH014", "if true; then echo item; fi\n"},
		{"SH018", "show() {\n  echo \"$4\"\n}\n"},
		{"SH019", "path=$(dirname \"$(pwd)\")\n"},
		{"SH020", "show() {\n  local path=$(pwd)\n}\n"},
		{"SH023", "printf '%s' one | cat | cat | cat\n"},
		{"SH026", "cp a b\ncp c d\nchmod 0644 x y z\n"},
	}

	for _, test := range cases {
		t.Run(
			test.rule,
			func(t *testing.T) {
				findings, parseErr := inspect(
					[]byte(test.source),
					fixtureName,
				)

				if parseErr != nil {
					t.Fatal(parseErr)
				}

				if !slices.ContainsFunc(
					findings,
					func(f diagnostic) bool { return f.id == test.rule },
				) {
					t.Fatalf(
						"missing diagnostic %s: %#v",
						test.rule,
						findings,
					)
				}
			},
		)
	}
}

func TestCleanPOSIXWithHeredoc(t *testing.T) {
	source := "#!/bin/sh\n# " + strings.Repeat(
		"x",
		78,
	) + "\n" +
		"if true; then\n  cat <<'DATA'\n" +
		strings.Repeat(
			"a; b; c\n",
			151,
		) + "DATA\nfi\n"
	findings, err := inspect(
		[]byte(source),
		"fixture.command",
	)

	if err != nil || len(findings) != 0 {
		t.Fatalf(
			"expected clean POSIX fixture, got %#v, %v",
			findings,
			err,
		)
	}
}
