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
	"errors"
	"path"
	"strings"
)

func (n *Node) Resolve(relative string) (string, error) {
	if path.IsAbs(relative) {
		return "", errors.New("virtual path must be relative to the projection root")
	}

	segments := strings.Split(
		path.Clean(relative),
		"/",
	)
	current := n

	for i, segment := range segments {
		current = current.Child(segment)

		if current == nil {
			break
		}

		if current.Source != "" {
			return path.Join(
				append(
					[]string{current.Source},
					segments[i+1:]...,
				)...,
			), nil
		}
	}

	return "", errors.New("virtual path has no matching source directory")
}

func (n *Node) Find(source string) []string {
	paths := []string{}
	n.find(
		source,
		"",
		&paths,
	)
	return paths
}

func (n *Node) find(
	source,
	prefix string,
	paths *[]string,
) {
	for _, child := range n.Children {
		virtual := path.Join(
			prefix,
			child.Name,
		)

		switch child.Source {
		case source:
			*paths = append(
				*paths,
				virtual,
			)
		case "":
			child.find(
				source,
				virtual,
				paths,
			)
		}
	}
}
