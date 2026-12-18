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
	"cmp"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

type diagnostic struct {
	pos syntax.Pos
	id  string
	msg string
}

type analysis struct {
	findings []diagnostic
	source   []byte
}

func (a *analysis) report(
	pos syntax.Pos,
	id,
	msg string,
) {
	a.findings = append(
		a.findings,
		diagnostic{pos, id, msg},
	)
}

func inspect(
	source []byte,
	name string,
) ([]diagnostic, error) {
	tree, parseErr := parseSource(
		source,
		name,
	)

	if parseErr != nil {
		return nil, parseErr
	}

	a := &analysis{source: source}
	a.checkLines(
		source,
		tree,
	)
	a.checkStatementSpacing(tree)
	a.checkScope(tree)
	slices.SortFunc(
		a.findings,
		func(
			left,
			right diagnostic,
		) int {
			return cmp.Or(
				cmp.Compare(
					left.pos.Offset(),
					right.pos.Offset(),
				),
				cmp.Compare(
					left.id,
					right.id,
				),
			)
		},
	)
	return a.findings, nil
}

func parseSource(
	source []byte,
	name string,
) (*syntax.File, error) {
	dialect := syntax.LangBash
	shebang, _, _ := bytes.Cut(
		source,
		[]byte("\n"),
	)

	if bytes.HasPrefix(
		shebang,
		[]byte("#!"),
	) {
		fields := strings.Fields(string(shebang[2:]))

		if len(fields) > 0 && (fields[0] == "/bin/sh" || slices.Contains(
			fields,
			"sh",
		)) {
			dialect = syntax.LangPOSIX
		}
	}

	return syntax.NewParser(syntax.Variant(dialect)).
		Parse(
			bytes.NewReader(source),
			name,
		)
}

func run(
	paths []string,
	output,
	stderr io.Writer,
) (status int) {
	fix, paths := parseArguments(paths)

	if len(paths) == 0 {
		return writeError(
			stderr,
			errors.New("usage: shellstyle [--fix] FILE [FILE ...]"),
		)
	}

	root, openErr := os.OpenRoot(".")

	if openErr != nil {
		return invalidInput
	}

	defer func() {
		if closeErr := root.Close(); closeErr != nil {
			status = invalidInput
		}
	}()
	slices.Sort(paths)
	status = 0

	for _, path := range slices.Compact(paths) {
		status = max(
			status,
			processPath(
				root,
				path,
				fix,
				output,
				stderr,
			),
		)
	}

	return status
}

func parseArguments(paths []string) (bool, []string) {
	if len(paths) > 0 && paths[0] == "--fix" {
		return true, paths[1:]
	}

	return false, paths
}

func processPath(
	root *os.Root,
	path string,
	fix bool,
	output,
	stderr io.Writer,
) int {
	if fix {
		if err := fixPath(
			root,
			path,
		); err != nil {
			return writeError(
				stderr,
				err,
			)
		}

		return 0
	}

	return reportPath(
		root,
		path,
		output,
		stderr,
	)
}

func reportPath(
	root *os.Root,
	path string,
	output,
	stderr io.Writer,
) int {
	findings, err := inspectPath(
		root,
		path,
	)

	switch {
	case err != nil:
		return writeError(
			stderr,
			err,
		)
	default:
		return writeFindings(
			output,
			path,
			findings,
		)
	}
}

func writeError(
	stderr io.Writer,
	err error,
) int {
	if _, writeErr := fmt.Fprintln(
		stderr,
		err,
	); writeErr != nil {
		return invalidInput
	}

	return invalidInput
}

func writeFindings(
	output io.Writer,
	path string,
	findings []diagnostic,
) int {
	status := 0

	for _, finding := range findings {
		if _, err := fmt.Fprintf(
			output,
			"%s:%d:%d: %s %s\n",
			path,
			finding.pos.Line(),
			finding.pos.Col(),
			finding.id,
			finding.msg,
		); err != nil {
			return invalidInput
		}

		status = max(
			1,
			status,
		)
	}

	return status
}

func inspectPath(
	root *os.Root,
	path string,
) ([]diagnostic, error) {
	source, readErr := root.ReadFile(path)

	if readErr != nil {
		return nil, readErr
	}

	return inspect(
		source,
		path,
	)
}

func main() {
	os.Exit(
		run(
			os.Args[1:],
			os.Stdout,
			os.Stderr,
		),
	)
}
