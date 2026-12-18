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

package projection

import (
	"sort"
	"strings"

	"golang.org/x/text/unicode/norm"

	"github.com/guesant/discreet-fs/src/internal/domain/trie"
)

const maxPathBytes = 4096

// Node is a virtual directory. Source is set only on terminal directories.
type Node struct {
	Name     string  `json:"name"`
	Source   string  `json:"source,omitempty"`
	RealPath string  `json:"-"`
	Children []*Node `json:"children,omitempty"`
	index    map[string]*Node
}

func Build(
	names []string,
	options Options,
) (*Node, error) {
	projects := make(
		[]Project,
		len(names),
	)

	for i, name := range names {
		projects[i] = Project{Name: name, Source: name}
	}

	return BuildProjects(
		projects,
		options,
	)
}

type Project struct {
	Name     string
	Source   string
	RealPath string
}

func BuildProjects(
	projects []Project,
	options Options,
) (*Node, error) {
	options, err := options.Validated()

	if err != nil {
		return nil, err
	}

	var prefixes trie.Prefixes
	normalized := make(
		[]string,
		len(projects),
	)

	for i, project := range projects {
		name := project.Name

		if !ValidName(name) {
			return nil, TreeError("source directory name cannot be projected")
		}

		normalized[i] = norm.NFC.String(strings.ToUpper(norm.NFC.String(name)))
		prefixes.Add(normalized[i])
	}

	root := &Node{}
	compact, expanded := root, root

	if options.Strategy == Both {
		compact = root.add(
			options.CompactName,
			"",
		)
		expanded = root.add(
			options.ExpandedName,
			"",
		)
	}

	for i, project := range projects {
		if options.Strategy != Expanded {
			if err := compact.insert(
				prefixes.Shortest(normalized[i]),
				project,
			); err != nil {
				return nil, err
			}
		}

		if options.Strategy != Compact {
			if err := expanded.insert(
				normalized[i],
				project,
			); err != nil {
				return nil, err
			}
		}
	}

	root.order()
	return root, nil
}

func (n *Node) Child(name string) *Node { return n.index[name] }

func (n *Node) add(
	name,
	source string,
) *Node {
	if n.index == nil {
		n.index = make(map[string]*Node)
	}

	child := &Node{Name: name, Source: source}
	n.index[name] = child
	n.Children = append(
		n.Children,
		child,
	)
	return child
}

func (n *Node) insert(
	prefix string,
	project Project,
) error {
	source := project.Name
	length := len(n.Name)

	for _, char := range prefix {
		part := string(char)

		// A literal dot would address the parent lookup directory itself.
		if char == '.' {
			part = "%2E"
		}

		length += len(part) + 1
		child := n.Child(part)

		if child == nil {
			child = n.add(
				part,
				"",
			)
		} else if child.Source != "" {
			return TreeError("synthetic directory conflicts with a projected source")
		}

		n = child
	}

	if length+len(source)+1 >= maxPathBytes {
		return TreeError("projected path exceeds the Linux path limit")
	}

	if n.Child(source) != nil {
		return TreeError("projected source conflicts with an existing virtual entry")
	}

	n.add(
		source,
		project.Source,
	).RealPath = project.RealPath
	return nil
}

func (n *Node) order() {
	sort.Slice(
		n.Children,
		func(
			i,
			j int,
		) bool {
			return n.Children[i].Name < n.Children[j].Name
		},
	)

	for _, child := range n.Children {
		child.order()
	}
}

// TreeError reports a projection conflict without naming the source entries.
type TreeError string

func (e TreeError) Error() string { return string(e) }
