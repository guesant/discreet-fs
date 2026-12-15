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
	"fmt"
	"go/ast"
	"go/format"
	"go/parser"
	"go/scanner"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sort"
	"strings"
	"unicode/utf8"
)

const (
	ellipsisWidth = token.Pos(len("..."))
	ownerWrite    = 0o600
	modeLists     = "lists"
	modeFix       = "fix"
	lineLimit     = 100
	blankGap      = 2
	usageExit     = 2
)

type edit struct {
	start, end int
	text       string
}

type source struct {
	data     []byte
	file     *token.File
	edits    []edit
	tokens   map[int]token.Token
	comments []*ast.CommentGroup
}

func (s *source) offset(pos token.Pos) int { return s.file.Offset(pos) }

func (s *source) line(pos token.Pos) int { return s.file.Line(pos) }

func (s *source) insert(
	pos token.Pos,
	text string,
) {
	offset := s.offset(pos)
	s.edits = append(
		s.edits,
		edit{offset, offset, text},
	)
}

func (s *source) next(pos token.Pos) token.Token {
	for offset := s.offset(pos); offset < len(s.data); offset++ {
		tok, found := s.tokens[offset]

		if found && tok != token.COMMENT {
			return tok
		}
	}

	return token.EOF
}

type span struct{ start, end token.Pos }

func (s *source) hasEditsInside(
	start,
	end int,
) bool {
	for _, change := range s.edits {
		if change.start >= start && change.start <= end {
			return true
		}
	}

	return false
}

func (s *source) list(
	open,
	closing token.Pos,
	items []span,
	force bool,
) {
	if len(items) == 0 || !open.IsValid() || !closing.IsValid() {
		return
	}

	if !force && s.line(open) == s.line(closing) && !s.hasEditsInside(
		s.offset(open)+1,
		s.offset(closing),
	) {
		return
	}

	previous := open

	for _, item := range items {
		if s.line(previous) == s.line(item.start) {
			s.insert(
				item.start,
				"\n",
			)
		}

		previous = item.end
	}

	last := items[len(items)-1].end

	if s.next(last) != token.COMMA {
		s.insert(
			last,
			",",
		)
	}

	if s.line(last) == s.line(closing) {
		s.insert(
			closing,
			"\n",
		)
	}
}

func (s *source) fields(
	fields *ast.FieldList,
	force bool,
) {
	if fields == nil {
		return
	}

	var items []span

	for _, field := range fields.List {
		for _, name := range field.Names[:max(
			0,
			len(field.Names)-1,
		)] {
			items = append(
				items,
				span{name.Pos(), name.End()},
			)
		}

		start := field.Pos()

		if len(field.Names) > 0 {
			start = field.Names[len(field.Names)-1].Pos()
		}

		items = append(
			items,
			span{start, field.End()},
		)
	}

	s.list(
		fields.Opening,
		fields.Closing,
		items,
		force && len(items) > 1,
	)
}

func expressions(nodes []ast.Expr) []span {
	items := make(
		[]span,
		0,
		len(nodes),
	)

	for _, node := range nodes {
		items = append(
			items,
			span{node.Pos(), node.End()},
		)
	}

	return items
}

func (s *source) compact(call *ast.CallExpr) bool {
	if len(call.Args) > 1 || s.line(call.Lparen) == s.line(call.Rparen) {
		return false
	}

	from, to := s.offset(call.Lparen)+1, s.offset(call.Rparen)

	if s.hasEditsInside(
		from,
		to,
	) {
		return false
	}

	for _, group := range s.comments {
		if group.Pos() < call.Rparen && group.End() > call.Lparen {
			return false
		}
	}

	value := ""

	if len(call.Args) == 1 {
		arg := call.Args[0]
		end := arg.End()

		if call.Ellipsis.IsValid() {
			end = call.Ellipsis + ellipsisWidth
		}

		value = string(s.data[s.offset(arg.Pos()):s.offset(end)])

		if strings.ContainsAny(
			value,
			"\r\n",
		) {
			return false
		}
	}

	start := s.offset(s.file.LineStart(s.line(call.Lparen)))
	end := to + 1

	for end < len(s.data) && s.data[end] != '\n' {
		end++
	}

	line := string(s.data[start:from]) + value + string(s.data[to:end])

	if utf8.RuneCountInString(
		strings.ReplaceAll(
			line,
			"\t",
			"        ",
		),
	) > lineLimit {
		return false
	}

	s.edits = append(
		s.edits,
		edit{from, to, value},
	)
	return true
}

func (s *source) lists(node ast.Node) {
	switch n := node.(type) {
	case *ast.CallExpr:
		if s.compact(n) {
			return
		}

		items := expressions(n.Args)

		if n.Ellipsis.IsValid() {
			items[len(items)-1].end = n.Ellipsis + ellipsisWidth
		}

		s.list(
			n.Lparen,
			n.Rparen,
			items,
			len(items) > 1,
		)
	case *ast.FuncType:
		s.fields(
			n.Params,
			true,
		)
		s.fields(
			n.Results,
			false,
		)
		s.fields(
			n.TypeParams,
			false,
		)
	case *ast.TypeSpec:
		s.fields(
			n.TypeParams,
			false,
		)
	case *ast.CompositeLit:
		s.list(
			n.Lbrace,
			n.Rbrace,
			expressions(n.Elts),
			false,
		)
	case *ast.IndexListExpr:
		s.list(
			n.Lbrack,
			n.Rbrack,
			expressions(n.Indices),
			false,
		)
	case *ast.IndexExpr:
		if s.next(n.Index.End()) == token.COMMA {
			s.list(
				n.Lbrack,
				n.Rbrack,
				[]span{{n.Index.Pos(), n.Index.End()}},
				false,
			)
		}
	}
}

func control(stmt ast.Stmt) bool {
	switch n := stmt.(type) {
	case *ast.IfStmt,
		*ast.ForStmt,
		*ast.RangeStmt,
		*ast.SwitchStmt,
		*ast.TypeSwitchStmt,
		*ast.SelectStmt:
		return true
	case *ast.LabeledStmt:
		return control(n.Stmt)
	default:
		return false
	}
}

func (s *source) separate(stmts []ast.Stmt) {
	for i := 1; i < len(stmts); i++ {
		left, right := stmts[i-1], stmts[i]

		if !control(left) && !control(right) {
			continue
		}

		start := right.Pos()

		for _, group := range slices.Backward(s.comments) {
			if group.End() <= start && group.Pos() > left.End() &&
				s.line(group.Pos()) > s.line(left.End()) &&
				s.line(start)-s.line(group.End()) <= 1 {
				start = group.Pos()
			}
		}

		gap := s.line(start) - s.line(left.End())

		if gap < blankGap {
			s.insert(
				start,
				strings.Repeat(
					"\n",
					blankGap-gap,
				),
			)
		}
	}
}

func (s *source) spacing(node ast.Node) {
	switch n := node.(type) {
	case *ast.BlockStmt:
		s.separate(n.List)
	case *ast.CaseClause:
		s.separate(n.Body)
	case *ast.CommClause:
		s.separate(n.Body)
	}
}

func (s *source) planEdits(
	tree *ast.File,
	mode string,
) {
	if mode != modeLists {
		for node := range ast.Preorder(tree) {
			s.spacing(node)
		}

		return
	}

	var nodes []ast.Node

	for node := range ast.Preorder(tree) {
		nodes = append(
			nodes,
			node,
		)
	}

	for _, node := range slices.Backward(nodes) {
		s.lists(node)
	}
}

func transform(
	path string,
	data []byte,
	mode string,
) ([]byte, error) {
	files := token.NewFileSet()
	tree, err := parser.ParseFile(
		files,
		path,
		data,
		parser.ParseComments,
	)

	if err != nil || ast.IsGenerated(tree) {
		return data, err
	}

	s := source{
		data:     data,
		file:     files.File(tree.Pos()),
		comments: tree.Comments,
		tokens:   make(map[int]token.Token),
	}
	var scan scanner.Scanner
	scan.Init(
		s.file,
		data,
		nil,
		scanner.ScanComments,
	)

	for {
		pos, tok, _ := scan.Scan()

		if tok == token.EOF {
			break
		}

		s.tokens[s.offset(pos)] = tok
	}

	s.planEdits(
		tree,
		mode,
	)

	if len(s.edits) == 0 {
		return data, nil
	}

	for _, group := range tree.Comments {
		for _, comment := range group.List {
			if strings.HasPrefix(
				comment.Text,
				"//line ",
			) || strings.HasPrefix(
				comment.Text,
				"/*line ",
			) {
				return nil, fmt.Errorf(
					"%s: %s manual formatting required for line directives",
					path,
					mode,
				)
			}
		}
	}

	sort.SliceStable(
		s.edits,
		func(
			i,
			j int,
		) bool {
			return s.edits[i].start < s.edits[j].start
		},
	)
	var output bytes.Buffer
	end := 0

	for _, change := range s.edits {
		if change.start < end {
			return nil, fmt.Errorf(
				"%s: overlapping %s edits",
				path,
				mode,
			)
		}

		output.Write(data[end:change.start])
		output.WriteString(change.text)
		end = change.end
	}

	output.Write(data[end:])
	return format.Source(output.Bytes())
}

func process(
	root *os.Root,
	path,
	mode string,
	fix bool,
) (bool, error) {
	data, err := root.ReadFile(path)

	if err != nil {
		return false, err
	}

	output, err := transform(
		path,
		data,
		mode,
	)

	if err != nil {
		return false, fmt.Errorf(
			"%s: %w",
			path,
			err,
		)
	}

	if bytes.Equal(
		data,
		output,
	) {
		return false, nil
	}

	if fix {
		return false, root.WriteFile(
			path,
			output,
			ownerWrite,
		)
	}

	line := bytes.Count(
		data[:commonPrefix(
			data,
			output,
		)],
		[]byte{'\n'},
	) + 1
	fmt.Fprintf(
		os.Stderr,
		"%s:%d: Go %s formatting required\n",
		path,
		line,
		mode,
	)
	return true, nil
}

func commonPrefix(
	a,
	b []byte,
) int {
	for i := range min(
		len(a),
		len(b),
	) {
		if a[i] != b[i] {
			return i
		}
	}

	return min(
		len(a),
		len(b),
	)
}

func run(
	mode string,
	fix bool,
) error {
	root, err := os.OpenRoot(".")

	if err != nil {
		return err
	}

	defer func() {
		if err := root.Close(); err != nil {
			fmt.Fprintln(
				os.Stderr,
				err,
			)
		}
	}()

	var dirty bool
	err = fs.WalkDir(
		root.FS(),
		".",
		func(
			path string,
			entry fs.DirEntry,
			walkErr error,
		) error {
			if walkErr != nil {
				return walkErr
			}

			name := entry.Name()

			if entry.IsDir() && path != "." && (strings.HasPrefix(
				name,
				".",
			) ||
				name == "vendor" || name == "testdata" || name == "node_modules") {
				return filepath.SkipDir
			}

			if !entry.Type().IsRegular() || strings.HasPrefix(
				name,
				".",
			) || filepath.Ext(name) != ".go" {
				return nil
			}

			changed, err := process(
				root,
				path,
				mode,
				fix,
			)
			dirty = dirty || changed
			return err
		},
	)

	if err == nil && dirty {
		return fmt.Errorf(
			"go %s check failed",
			mode,
		)
	}

	return err
}

func main() {
	if len(os.Args) != 3 || (os.Args[1] != modeLists && os.Args[1] != "spacing") ||
		(os.Args[2] != "check" && os.Args[2] != modeFix) {
		fmt.Fprintln(
			os.Stderr,
			"usage: gostyle {lists|spacing} {check|fix}",
		)
		os.Exit(usageExit)
	}

	if err := run(
		os.Args[1],
		os.Args[2] == modeFix,
	); err != nil {
		fmt.Fprintln(
			os.Stderr,
			err,
		)
		os.Exit(1)
	}
}
