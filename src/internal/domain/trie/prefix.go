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

// Package trie indexes normalized names for shortest-prefix queries.
package trie

type node struct {
	count    int
	children map[rune]*node
}

type Prefixes struct {
	root node
}

func (p *Prefixes) Add(name string) {
	current := &p.root

	for _, char := range name {
		if current.children == nil {
			current.children = make(map[rune]*node)
		}

		child := current.children[char]

		if child == nil {
			child = &node{}
			current.children[char] = child
		}

		child.count++
		current = child
	}
}

// Shortest returns the shortest distinguishing prefix of an indexed name.
// When the entire name is shared, it returns the entire name.
func (p *Prefixes) Shortest(name string) string {
	current := &p.root

	for offset, char := range name {
		if current != &p.root && current.count == 1 {
			return name[:offset]
		}

		current = current.children[char]
	}

	return name
}
