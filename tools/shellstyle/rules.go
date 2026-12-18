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
	"path/filepath"
	"strconv"
	"strings"

	"mvdan.cc/sh/v3/syntax"
)

func (a *analysis) checkLines(
	source []byte,
	tree *syntax.File,
) {
	heredoc := map[uint]bool{}
	syntax.Walk(
		tree,
		func(node syntax.Node) bool {
			if redirect, ok := node.(*syntax.Redirect); ok && redirect.Hdoc != nil {
				end := redirect.Hdoc.End().Line()

				for line := redirect.Hdoc.Pos().Line(); line <= end; line++ {
					heredoc[line] = true
				}
			}

			return true
		},
	)
	offset, codeLines := uint(0), 0

	for i, line := range bytes.Split(
		source,
		[]byte("\n"),
	) {
		number := uint(i + 1)
		columns := 0

		for _, char := range string(line) {
			if char == '\t' {
				columns += tabWidth - columns%tabWidth
			} else {
				columns++
			}
		}

		if columns > maxColumns {
			a.report(
				syntax.NewPos(
					offset,
					number,
					1,
				),
				"SH008",
				"Line exceeds 80 columns.",
			)
		}

		trimmed := bytes.TrimSpace(line)

		if !heredoc[number] && len(trimmed) > 0 && trimmed[0] != '#' {
			codeLines++
		}

		offset += uint(len(line) + 1)
	}

	if codeLines > maxFileLines {
		a.report(
			tree.Pos(),
			"SH010",
			"File exceeds 150 lines of code.",
		)
	}
}

const (
	maxColumns                = 80
	tabWidth                  = 8
	maxFileLines              = 150
	maxStatements             = 20
	maxComplexity             = 5
	maxNesting                = 2
	maxPipeline               = 3
	maxParameters             = 3
	verticalArgumentThreshold = 5
	invalidInput              = 2
	inlineRule                = "SH014"
)

type scope struct {
	statements    int
	decisions     int
	cognitive     int
	depth         int
	substitutions int
}

func (a *analysis) checkScope(root syntax.Node) {
	c := scope{decisions: 1}
	stack := make(
		[]syntax.Node,
		0,
	)
	syntax.Walk(
		root,
		func(node syntax.Node) bool {
			if node == nil {
				last := stack[len(stack)-1]
				stack = stack[:len(stack)-1]

				switch last.(type) {
				case *syntax.IfClause,
					*syntax.ForClause,
					*syntax.WhileClause,
					*syntax.CaseClause:
					c.depth--
				case *syntax.CmdSubst:
					c.substitutions--
				}

				return true
			}

			if function, ok := node.(*syntax.FuncDecl); ok {
				a.multiline(
					function,
					inlineRule,
					"Expand function bodies across lines.",
				)
				a.checkScope(function.Body)
				return false
			}

			stack = append(
				stack,
				node,
			)
			var parent syntax.Node

			if len(stack) > 1 {
				parent = stack[len(stack)-2]
			}

			_, function := root.(*syntax.Stmt)
			a.checkStructure(
				node,
				&c,
			)
			a.checkExpressions(
				node,
				parent,
				function,
				&c,
			)
			return true
		},
	)

	if _, topLevel := root.(*syntax.File); !topLevel && c.statements > maxStatements {
		a.report(
			root.Pos(),
			"SH009",
			"Function exceeds 20 statements.",
		)
	}

	if c.decisions > maxComplexity {
		a.report(
			root.Pos(),
			"SH011",
			"Cyclomatic complexity exceeds five.",
		)
	}

	if c.cognitive > maxComplexity {
		a.report(
			root.Pos(),
			"SH012",
			"Cognitive complexity exceeds five.",
		)
	}
}

func (a *analysis) checkStructure(
	node syntax.Node,
	c *scope,
) {
	switch command := node.(type) {
	case *syntax.Stmt:
		c.statements++
		line := command.Pos().Line()

		if command.Semicolon.IsValid() && command.Semicolon.Line() == line &&
			a.hasTrailingStatement(command.Semicolon) {
			a.report(
				command.Semicolon,
				inlineRule,
				"Use one statement per line.",
			)
		}
	case *syntax.IfClause, *syntax.ForClause, *syntax.WhileClause, *syntax.CaseClause:
		a.multiline(
			node,
			inlineRule,
			"Expand control flow across lines.",
		)

		if clause, ok := command.(*syntax.IfClause); ok &&
			!clause.ThenPos.IsValid() {
			break
		}

		c.cognitive += 1 + c.depth
		c.depth++

		if c.depth > maxNesting {
			a.report(
				node.Pos(),
				"SH013",
				"Control flow exceeds two levels of nesting.",
			)
		}

		if _, isCase := node.(*syntax.CaseClause); !isCase {
			c.decisions++
		}
	case *syntax.CaseItem:
		if len(command.Patterns) != 1 || command.Patterns[0].Lit() != "*" {
			c.decisions++
		}

		if len(command.Stmts) > 0 &&
			command.Stmts[0].Pos().Line() == command.Pos().Line() {
			a.report(
				command.Pos(),
				"SH005",
				"Put the case body on a separate line.",
			)
		}
	case *syntax.CmdSubst:
		c.substitutions++

		if c.substitutions > 1 {
			a.report(
				node.Pos(),
				"SH019",
				"Avoid nested command substitutions.",
			)
		}
	}
}

func (a *analysis) checkExpressions(
	node,
	parent syntax.Node,
	function bool,
	c *scope,
) {
	switch command := node.(type) {
	case *syntax.BinaryCmd:
		if command.Op == syntax.AndStmt || command.Op == syntax.OrStmt {
			c.decisions++

			if !isSameLogicalOperator(
				parent,
				command.Op,
			) {
				c.cognitive++
			}
		}

		if (command.Op == syntax.Pipe || command.Op == syntax.PipeAll) &&
			pipelineSize(command) > maxPipeline {
			a.report(
				command.Pos(),
				"SH023",
				"Pipeline exceeds three commands.",
			)
		}
	case *syntax.BinaryTest:
		if command.Op == syntax.AndTest || command.Op == syntax.OrTest {
			c.decisions++
			c.cognitive++

			if logicalTestCount(command) > 1 {
				a.report(
					command.Pos(),
					"SH003",
					"Use at most one logical operator per condition.",
				)
			}
		}
	case *syntax.DeclClause:
		a.checkDeclaration(command)
	case *syntax.CallExpr:
		a.checkCall(command)
		a.checkEmbeddedProgram(command)
	case *syntax.ParamExp:
		if function &&
			isNumberedParameterBeyondThree(command.Param.Value) {
			a.report(
				node.Pos(),
				"SH018",
				"Use at most three numbered function parameters.",
			)
		}
	}
}

func (a *analysis) multiline(
	node syntax.Node,
	id,
	message string,
) {
	if node.Pos().Line() == node.End().Line() {
		a.report(
			node.Pos(),
			id,
			message,
		)
	}
}

func pipelineSize(command syntax.Command) int {
	pipeline, ok := command.(*syntax.BinaryCmd)

	if !ok || (pipeline.Op != syntax.Pipe && pipeline.Op != syntax.PipeAll) {
		return 1
	}

	return pipelineSize(pipeline.X.Cmd) + pipelineSize(pipeline.Y.Cmd)
}

func (a *analysis) checkCall(call *syntax.CallExpr) {
	if len(call.Args) == 0 {
		return
	}

	if len(call.Args) >= verticalArgumentThreshold {
		for i, word := range call.Args[1:] {
			if word.Pos().Line() == call.Args[i].End().Line() {
				a.report(
					word.Pos(),
					"SH001",
					"Put each argument on a separate line.",
				)
				break
			}
		}
	}

	for _, argument := range call.Args[1:] {
		syntax.Walk(
			argument,
			func(node syntax.Node) bool {
				if substitution, ok := node.(*syntax.CmdSubst); ok {
					a.report(
						substitution.Pos(),
						"SH002",
						"Assign substitutions before passing them.",
					)
					return false
				}

				return true
			},
		)
	}
}

func (a *analysis) hasTrailingStatement(pos syntax.Pos) bool {
	rest, _, _ := bytes.Cut(
		a.source[pos.Offset()+1:],
		[]byte("\n"),
	)
	fields := strings.Fields(string(rest))

	if len(fields) == 0 || strings.HasPrefix(
		fields[0],
		"#",
	) {
		return false
	}

	switch fields[0] {
	case "then", "do", "fi", "done", "}", ")", ";;":
		return len(fields) > 1 && fields[0] != ";;" && !strings.HasPrefix(
			fields[1],
			"#",
		)
	default:
		return true
	}
}

func isNumberedParameterBeyondThree(name string) bool {
	value, err := strconv.Atoi(name)
	return err == nil && value > maxParameters
}

func logicalTestCount(expression syntax.TestExpr) int {
	switch node := expression.(type) {
	case *syntax.BinaryTest:
		count := logicalTestCount(node.X) + logicalTestCount(node.Y)

		if node.Op == syntax.AndTest || node.Op == syntax.OrTest {
			count++
		}

		return count
	case *syntax.ParenTest:
		return logicalTestCount(node.X)
	default:
		return 0
	}
}

func hasSubstitution(word *syntax.Word) bool {
	if word == nil {
		return false
	}

	found := false
	syntax.Walk(
		word,
		func(node syntax.Node) bool {
			if _, ok := node.(*syntax.CmdSubst); ok {
				found = true
			}

			return !found
		},
	)
	return found
}

func isSameLogicalOperator(
	parent syntax.Node,
	operator syntax.BinCmdOperator,
) bool {
	binary, ok := parent.(*syntax.BinaryCmd)
	return ok && binary.Op == operator
}

func (a *analysis) checkEmbeddedProgram(call *syntax.CallExpr) {
	const minShellArgs = 3

	if len(call.Args) < minShellArgs {
		return
	}

	switch filepath.Base(call.Args[0].Lit()) {
	case "bash", "sh":
	default:
		return
	}

	for i := 1; i < len(call.Args)-1; i++ {
		option := call.Args[i].Lit()

		if option == "" || !strings.HasPrefix(
			option,
			"-",
		) {
			return
		}

		if strings.HasPrefix(
			option,
			"--",
		) || !strings.ContainsRune(
			option,
			'c',
		) {
			continue
		}

		program, ok := staticShellWord(call.Args[i+1])

		if !ok {
			return
		}

		tree, parseErr := syntax.NewParser().
			Parse(
				strings.NewReader(program),
				"embedded program",
			)

		if parseErr != nil {
			return
		}

		count := 0
		syntax.Walk(
			tree,
			func(node syntax.Node) bool {
				if _, ok := node.(*syntax.Stmt); ok {
					count++
				}

				return true
			},
		)

		if count > 1 {
			a.report(
				call.Args[i+1].Pos(),
				"SH007",
				"Move the embedded shell program to a script.",
			)
		}

		return
	}
}

func staticShellWord(word *syntax.Word) (string, bool) {
	if len(word.Parts) != 1 {
		return "", false
	}

	switch part := word.Parts[0].(type) {
	case *syntax.SglQuoted:
		return part.Value, !part.Dollar
	case *syntax.DblQuoted:
		if len(part.Parts) == 1 {
			if literal, ok := part.Parts[0].(*syntax.Lit); ok {
				return literal.Value, true
			}
		}
	}

	return "", false
}

func (a *analysis) checkDeclaration(command *syntax.DeclClause) {
	if command.Variant.Value != "local" && command.Variant.Value != "readonly" {
		return
	}

	for _, assignment := range command.Args {
		if hasSubstitution(assignment.Value) {
			a.report(
				assignment.Pos(),
				"SH020",
				"Separate declaration from command substitution.",
			)
		}
	}
}
