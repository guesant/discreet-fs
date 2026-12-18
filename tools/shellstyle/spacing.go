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
	"os"
	"slices"

	"mvdan.cc/sh/v3/syntax"
)

const spacingRule = "SH026"

func (a *analysis) checkStatementSpacing(root syntax.Node) {
	visitStatementLists(
		root,
		func(statements []*syntax.Stmt) {
			for index := 1; index < len(statements); index++ {
				previous := statements[index-1]
				current := statements[index]

				if needsBlankLine(
					a.source,
					previous,
					current,
				) {
					a.report(
						current.Pos(),
						spacingRule,
						"Separate commands with a blank line.",
					)
				}
			}
		},
	)
}

func fixPath(
	root *os.Root,
	path string,
) error {
	source, readErr := root.ReadFile(path)

	if readErr != nil {
		return readErr
	}

	tree, parseErr := parseSource(
		source,
		path,
	)

	if parseErr != nil {
		return parseErr
	}

	fixed := fixStatementSpacing(
		source,
		tree,
	)

	if bytes.Equal(
		source,
		fixed,
	) {
		return nil
	}

	file, openErr := root.OpenFile(
		path,
		os.O_WRONLY|os.O_TRUNC,
		0,
	)

	if openErr != nil {
		return openErr
	}

	_, writeErr := file.Write(fixed)
	closeErr := file.Close()

	if writeErr != nil {
		return writeErr
	}

	return closeErr
}

func fixStatementSpacing(
	source []byte,
	tree syntax.Node,
) []byte {
	insertions := make(
		[]int,
		0,
	)
	visitStatementLists(
		tree,
		func(statements []*syntax.Stmt) {
			for index := 1; index < len(statements); index++ {
				previous := statements[index-1]
				current := statements[index]

				if !needsBlankLine(
					source,
					previous,
					current,
				) {
					continue
				}

				startLine := statementStartLine(
					source,
					previous,
					current,
				)
				insertions = append(
					insertions,
					lineOffset(
						source,
						startLine,
					),
				)
			}
		},
	)

	slices.Sort(insertions)
	insertions = slices.Compact(insertions)
	newline := []byte("\n")

	if bytes.Contains(
		source,
		[]byte("\r\n"),
	) {
		newline = []byte("\r\n")
	}

	for index := range slices.Backward(insertions) {
		position := insertions[index]
		fixed := make(
			[]byte,
			0,
			len(source)+len(newline),
		)
		fixed = append(
			fixed,
			source[:position]...,
		)
		fixed = append(
			fixed,
			newline...,
		)
		fixed = append(
			fixed,
			source[position:]...,
		)
		source = fixed
	}

	return source
}

func needsBlankLine(
	source []byte,
	previous,
	current *syntax.Stmt,
) bool {
	startLine := statementStartLine(
		source,
		previous,
		current,
	)

	if previous.End().Line() >= startLine {
		return false
	}

	return !hasBlankLine(
		source,
		previous.End().Line(),
		startLine,
	)
}

func visitStatementLists(
	root syntax.Node,
	visit func([]*syntax.Stmt),
) {
	syntax.Walk(
		root,
		func(node syntax.Node) bool {
			switch list := node.(type) {
			case *syntax.File:
				visit(list.Stmts)
			case *syntax.Block:
				visit(list.Stmts)
			case *syntax.Subshell:
				visit(list.Stmts)
			case *syntax.IfClause:
				visit(list.Cond)
				visit(list.Then)
			case *syntax.ForClause:
				visit(list.Do)
			case *syntax.WhileClause:
				visit(list.Cond)
				visit(list.Do)
			case *syntax.CaseItem:
				visit(list.Stmts)
			}

			return true
		},
	)
}

func statementStartLine(
	source []byte,
	previous,
	current *syntax.Stmt,
) uint {
	commandLine := current.Pos().Line()
	lines := bytes.Split(
		source,
		[]byte("\n"),
	)

	for line := previous.End().Line() + 1; line < commandLine; line++ {
		if line > uint(len(lines)) {
			break
		}

		trimmed := bytes.TrimSpace(lines[line-1])

		if bytes.HasPrefix(
			trimmed,
			[]byte("#"),
		) {
			return line
		}
	}

	return commandLine
}

func hasBlankLine(
	source []byte,
	previousLine,
	nextLine uint,
) bool {
	lines := bytes.Split(
		source,
		[]byte("\n"),
	)

	for line := previousLine + 1; line < nextLine; line++ {
		if line <= uint(len(lines)) && len(bytes.TrimSpace(lines[line-1])) == 0 {
			return true
		}
	}

	return false
}

func lineOffset(
	source []byte,
	line uint,
) int {
	if line <= 1 {
		return 0
	}

	offset := 0

	for current := uint(1); current < line; current++ {
		newline := bytes.IndexByte(
			source[offset:],
			'\n',
		)

		if newline < 0 {
			return len(source)
		}

		offset += newline + 1
	}

	return offset
}
