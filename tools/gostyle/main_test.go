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
	"go/format"
	"strings"
	"testing"
)

func TestFormatting(t *testing.T) {
	const file = "demo.go"
	const input = `// SPDX-License-Identifier` + `: GPL-3.0-or-later

package demo

//go:noinline
func add(a, b int) int {
	return a+b
}

func run() int {
	n := add(1, /* keep */ 2)
	if n > 0 {
		n = add(n, 1)
	}
	return n
}
`

	current := []byte(input)

	for _, mode := range []string{"lists", "spacing"} {
		result, err := transform(
			file,
			current,
			mode,
		)

		if err != nil || bytes.Equal(
			result,
			current,
		) {
			t.Fatalf(
				"%s: expected a change: %v",
				mode,
				err,
			)
		}

		again, err := transform(
			file,
			result,
			mode,
		)

		if err != nil || !bytes.Equal(
			result,
			again,
		) {
			t.Fatalf(
				"%s: second pass changed output: %v",
				mode,
				err,
			)
		}

		current = result
	}

	want := []string{
		"func add(\n\ta,\n\tb int,\n)",
		"/* keep */",
		"2,\n\t)",
		")\n\n\tif n > 0",
		"}\n\n\treturn n",
		"//go:noinline\nfunc add(",
		"// SPDX-License-Identifier" + ": GPL-3.0-or-later",
	}

	for _, part := range want {
		if !strings.Contains(
			string(current),
			part,
		) {
			t.Errorf(
				"missing %q in:\n%s",
				part,
				current,
			)
		}
	}

	formatted, err := format.Source(current)

	if err != nil || !bytes.Equal(
		current,
		formatted,
	) {
		t.Fatalf(
			"gofmt changed the output: %v",
			err,
		)
	}
}

func TestNestedLists(t *testing.T) {
	const input = `package demo

func f(
 value int,
) {}

func run(a, b int) {
 f(
  max(a, b),
 )
}
`

	result, err := transform(
		"nested.go",
		[]byte(input),
		modeLists,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		string(result),
		"max(\n\t\t\ta,\n\t\t\tb,\n",
	) {
		t.Fatalf(
			"nested arguments were not split:\n%s",
			result,
		)
	}
}

func TestCallbackList(t *testing.T) {
	const input = `package demo

func visit(callback func(int, int)) {}

func run() {
	visit(
		func(a, b int) {},
	)
}
`
	const path = "callback.go"

	result, err := transform(
		path,
		[]byte(input),
		modeLists,
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		string(result),
		"func(\n\t\t\ta,\n\t\t\tb int,",
	) {
		t.Fatalf(
			"callback parameters were not split:\n%s",
			result,
		)
	}

	again, err := transform(
		path,
		result,
		modeLists,
	)

	if err != nil || !bytes.Equal(
		result,
		again,
	) {
		t.Fatalf(
			"callback formatting changed on the second pass: %v",
			err,
		)
	}
}
