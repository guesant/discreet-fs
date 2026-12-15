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

package tui

import (
	"path/filepath"

	tea "github.com/charmbracelet/bubbletea"
)

type directoryPicker struct {
	directory string
	names     []string
	cursor    int
}

func (m *model) browseField() tea.Cmd {
	row := m.form.row

	switch row {
	case browseSource:
		row = sourceField
	case browseTarget:
		row = targetField
	}

	input := m.form.fields[row].input
	input.Blur()
	m.form.editing = false
	m.form.row = row
	directory := expandHome(input.Value())

	if directory == "" {
		directory = "."
	}

	return m.browse(directory)
}

func (m *model) returnFromPicker() {
	m.screen = editor
}

func (m *model) browse(path string) tea.Cmd {
	m.busy = true
	return func() tea.Msg {
		directory, err := filepath.Abs(path)

		if err != nil {
			return result{err: err, status: "Could not open directory."}
		}

		names, err := m.services.Paths.Discover(
			m.ctx,
			directory,
		)

		if err != nil {
			return result{err: err, status: "Could not list directories at this path."}
		}

		picker := directoryPicker{
			directory: directory,
			names: append(
				[]string{".."},
				names...,
			),
		}
		return result{screen: pickDirectory, picker: &picker}
	}
}

func (m *model) pickKey(key string) tea.Cmd {
	picker := &m.picker

	switch key {
	case "up", "k":
		picker.cursor = max(
			0,
			picker.cursor-1,
		)
	case keyDown, "j":
		picker.cursor = min(
			len(picker.names)-1,
			picker.cursor+1,
		)
	case keyEnter, keyRight:
		return m.browse(
			filepath.Join(
				picker.directory,
				picker.names[picker.cursor],
			),
		)
	case keyLeft:
		return m.browse(filepath.Dir(picker.directory))
	case " ":
		input := m.form.fields[m.form.row].input
		input.SetValue(picker.directory)
		input.CursorEnd()
		m.returnFromPicker()
	}

	return nil
}
