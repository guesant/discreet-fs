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
	"os"
	"path"
	"path/filepath"
	"strings"
)

// RelativeVirtualPath accepts a mount-relative path or an absolute path within the mount.
func RelativeVirtualPath(
	target,
	virtual string,
) (string, error) {
	if !filepath.IsAbs(virtual) {
		return filepath.ToSlash(virtual), nil
	}

	target, err := filepath.Abs(target)

	if err != nil {
		return "", err
	}

	relative, err := filepath.Rel(
		target,
		virtual,
	)

	if err != nil || relative == ".." || strings.HasPrefix(
		relative,
		".."+string(filepath.Separator),
	) {
		return "", errors.New("provide a path within the profile mount point")
	}

	return filepath.ToSlash(relative), nil
}

func (n *Node) Resolve(relative string) (string, error) {
	if filepath.IsAbs(relative) || filepath.VolumeName(relative) != "" {
		return "", errors.New("virtual path must be relative to the projection root")
	}

	segments := strings.Split(
		path.Clean(filepath.ToSlash(relative)),
		"/",
	)
	current := n

	for i, segment := range segments {
		current = current.Child(segment)

		if current == nil {
			break
		}

		if current.RealPath != "" {
			return filepath.Join(
				append(
					[]string{current.RealPath},
					segments[i+1:]...,
				)...,
			), nil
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

// VirtualPaths maps an existing original file or directory to every projected path.
func (n *Node) VirtualPaths(
	root,
	original string,
) ([]string, error) {
	original, err := filepath.Abs(original)

	if err != nil {
		return nil, err
	}

	original, err = filepath.EvalSymlinks(original)

	if err != nil {
		return nil, err
	}

	if root != "" {
		root, err = filepath.EvalSymlinks(root)

		if err != nil {
			return nil, err
		}

		original, err = filepath.Rel(
			root,
			original,
		)

		if err != nil {
			return nil, err
		}
	}

	paths := []string{}
	n.virtualPaths(
		original,
		"",
		&paths,
	)

	if len(paths) == 0 {
		return nil, os.ErrNotExist
	}

	return paths, nil
}

func (n *Node) virtualPaths(
	original,
	prefix string,
	paths *[]string,
) {
	for _, child := range n.Children {
		virtual := path.Join(
			prefix,
			child.Name,
		)
		source := child.RealPath

		if source == "" {
			source = child.Source
		}

		if source == "" {
			child.virtualPaths(
				original,
				virtual,
				paths,
			)
			continue
		}

		relative, err := filepath.Rel(
			source,
			original,
		)

		if err == nil && relative != ".." && !strings.HasPrefix(
			relative,
			".."+string(filepath.Separator),
		) {
			*paths = append(
				*paths,
				path.Join(
					virtual,
					filepath.ToSlash(relative),
				),
			)
		}
	}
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
