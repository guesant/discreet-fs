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

package mount

import (
	"fmt"
	"path"
	"path/filepath"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

type Source struct {
	Path     string            `json:"path"`
	Selector string            `json:"selector"`
	Pattern  string            `json:"pattern,omitempty"`
	Include  []string          `json:"include,omitempty"`
	Exclude  []string          `json:"exclude,omitempty"`
	Aliases  map[string]string `json:"aliases,omitempty"`
	Optional bool              `json:"optional,omitempty"`
}

func ValidateSources(sources []Source) error {
	for i, source := range sources {
		if !validSource(source) {
			return fmt.Errorf(
				"invalid configuration for source %d",
				i+1,
			)
		}
	}

	return nil
}

func validPattern(pattern string) bool {
	if pattern == "." {
		return true
	}

	for part := range strings.SplitSeq(
		pattern,
		"/",
	) {
		if part == "" || part == "." || part == ".." {
			return false
		}

		if _, err := path.Match(
			part,
			"",
		); err != nil {
			return false
		}
	}

	return true
}

// MatchPattern matches slash-separated paths. A whole ** segment spans any
// number of components.
func MatchPattern(
	pattern,
	name string,
) bool {
	matched, _ := MatchSubtree(
		pattern,
		name,
	)
	return matched
}

// MatchSubtree also reports whether a directory can have matching descendants.
func MatchSubtree(
	pattern,
	name string,
) (matched, descendants bool) {
	if pattern == "." {
		return name == ".", false
	}

	segments := strings.Split(
		pattern,
		"/",
	)
	parts := strings.Split(
		name,
		"/",
	)

	if name == "." {
		parts = nil
	}

	states := make(
		[]bool,
		len(segments)+1,
	)
	next := make(
		[]bool,
		len(states),
	)
	states[0] = true
	expandRecursive(
		segments,
		states,
	)

	for _, part := range parts {
		clear(next)

		for i, segment := range segments {
			if !states[i] {
				continue
			}

			if segment == "**" {
				next[i] = true
			} else if matches, err := path.Match(
				segment,
				part,
			); err == nil && matches {
				next[i+1] = true
			}
		}

		states, next = next, states
		expandRecursive(
			segments,
			states,
		)
	}

	for _, active := range states[:len(segments)] {
		if active {
			return states[len(segments)], true
		}
	}

	return states[len(segments)], false
}

func expandRecursive(
	segments []string,
	states []bool,
) {
	for i, segment := range segments {
		if segment == "**" && states[i] {
			states[i+1] = true
		}
	}
}

func validSource(source Source) bool {
	if !filepath.IsAbs(source.Path) {
		return false
	}

	switch source.Selector {
	case "directory", "children":
		if source.Pattern != "" {
			return false
		}
	case "glob":
		if !validPattern(source.Pattern) {
			return false
		}
	default:
		return false
	}

	for _, patterns := range [][]string{source.Include, source.Exclude} {
		for _, pattern := range patterns {
			if !validPattern(pattern) {
				return false
			}
		}
	}

	for name, alias := range source.Aliases {
		if name == "" || path.IsAbs(name) || path.Clean(name) != name ||
			name == ".." || strings.HasPrefix(
			name,
			"../",
		) || !projection.ValidName(alias) {
			return false
		}
	}

	return true
}
