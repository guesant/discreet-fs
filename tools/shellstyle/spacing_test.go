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
	"bytes"
	"slices"
	"testing"

	"mvdan.cc/sh/v3/syntax"
)

func TestFixStatementSpacing(t *testing.T) {
	source := []byte("#!/bin/bash\ncp a b\ncp c d\nchmod 0644 x y z\n")
	want := []byte("#!/bin/bash\ncp a b\n\ncp c d\n\nchmod 0644 x y z\n")
	tree := parseFixture(
		t,
		source,
	)

	fixed := fixStatementSpacing(
		source,
		tree,
	)

	if !bytes.Equal(
		fixed,
		want,
	) {
		t.Fatalf(
			"unexpected fixed source:\n%s",
			fixed,
		)
	}

	fixedTree := parseFixture(
		t,
		fixed,
	)

	if again := fixStatementSpacing(
		fixed,
		fixedTree,
	); !bytes.Equal(
		again,
		fixed,
	) {
		t.Fatal("spacing fix is not idempotent")
	}

	findings, inspectErr := inspect(
		fixed,
		fixtureName,
	)

	if inspectErr != nil {
		t.Fatal(inspectErr)
	}

	if slices.ContainsFunc(
		findings,
		func(item diagnostic) bool {
			return item.id == spacingRule
		},
	) {
		t.Fatalf(
			"spacing violation remains: %#v",
			findings,
		)
	}
}

func TestFixStatementSpacingKeepsCommentsWithCommand(t *testing.T) {
	source := []byte("run() {\n  first\n  # explain second\n  second\n}\n")
	want := []byte("run() {\n  first\n\n  # explain second\n  second\n}\n")
	tree := parseFixture(
		t,
		source,
	)

	fixed := fixStatementSpacing(
		source,
		tree,
	)

	if !bytes.Equal(
		fixed,
		want,
	) {
		t.Fatalf(
			"unexpected comment placement:\n%s",
			fixed,
		)
	}
}

func TestFixStatementSpacingPreservesCRLF(t *testing.T) {
	source := []byte("#!/bin/sh\r\necho first\r\necho second\r\n")
	want := []byte("#!/bin/sh\r\necho first\r\n\r\necho second\r\n")
	tree := parseFixture(
		t,
		source,
	)

	if fixed := fixStatementSpacing(
		source,
		tree,
	); !bytes.Equal(
		fixed,
		want,
	) {
		t.Fatalf(
			"unexpected CRLF output: %q",
			fixed,
		)
	}
}

func parseFixture(
	t *testing.T,
	source []byte,
) *syntax.File {
	t.Helper()

	if tree, err := parseSource(
		source,
		fixtureName,
	); err != nil {
		t.Fatal(err)
	} else {
		return tree
	}

	return nil
}
