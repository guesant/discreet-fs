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
	"os"
	"path/filepath"
	"slices"
	"strings"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/filesystem"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const (
	sourceField = iota
	targetField
	strategyField
	compactNameField
	expandedNameField
	executionField
	accessField
	browseSource
	browseTarget
	confirmForm
)

type field struct {
	label   string
	input   *textinput.Model
	options []string
	value   int
}

type form struct {
	fields  []field
	row     int
	preview bool
	editing bool
}

func newForm(preview bool) form {
	f := form{
		preview: preview,
		fields: []field{
			pathField(
				"Source",
				"",
			),
			pathField(
				"Mount point",
				"",
			),
			{label: "Strategy", options: []string{"compact", "expanded", "both"}},
			pathField(
				"Compact name",
				"Compact",
			),
			pathField(
				"Expanded name",
				"Expanded",
			),
			{
				label:   "Execution",
				options: []string{"Select a mode", "foreground", "background"},
			},
			{label: "Access", options: []string{readWriteLabel, readOnlyLabel}},
		},
	}
	return f
}

const defaultInputWidth = 48

func pathField(
	label,
	placeholder string,
) field {
	input := textinput.New()
	input.Placeholder = placeholder
	input.Prompt = ""
	input.SetWidth(defaultInputWidth)
	return field{label: label, input: &input}
}

func (f *form) visible(index int) bool {
	switch index {
	case targetField, browseTarget, executionField, accessField:
		return !f.preview
	case compactNameField, expandedNameField:
		strategy := f.fields[strategyField]
		return projection.Strategy(strategy.options[strategy.value]) == projection.Both
	default:
		return true
	}
}

func (f *form) controls() []int {
	order := []int{
		sourceField,
		browseSource,
		targetField,
		browseTarget,
		strategyField,
		compactNameField,
		expandedNameField,
		executionField,
		accessField,
		confirmForm,
	}
	visible := make(
		[]int,
		0,
		len(order),
	)

	for _, control := range order {
		if f.visible(control) {
			visible = append(
				visible,
				control,
			)
		}
	}

	return visible
}

func (f *form) moveFocus(direction int) {
	controls := f.controls()
	index := slices.Index(
		controls,
		f.row,
	)
	f.row = controls[(index+direction+len(controls))%len(controls)]
}

func (m *model) edit(key tea.KeyPressMsg) tea.Cmd {
	f := m.form
	name := key.String()

	if f.editing {
		return m.editInput(key)
	}

	switch name {
	case "ctrl+t":
		if !f.preview {
			return m.reviewForm(true)
		}
	case "ctrl+s":
		if !f.preview {
			suggestion, err := filesystem.SuggestMountPoint(
				m.ctx,
				"discreetfs",
				expandHome(f.fields[sourceField].input.Value()),
			)

			if err != nil {
				m.status, m.statusError = "Could not suggest a mount point. "+
					"Check directory access or choose a target outside "+
					"the source.", true
				return nil
			}

			m.status, m.statusError = "Create this directory before mounting, or "+
				"choose an existing empty directory.", false
			f.fields[targetField].input.SetValue(suggestion)
			f.row = targetField
		}
	case keyTab, keyDown:
		f.moveFocus(1)
	case keyBackTab, "up":
		f.moveFocus(-1)
	case keyBrowse:
		if f.row == sourceField || f.row == targetField {
			return m.browseField()
		}
	case keyEnter:
		return m.activateControl()
	case keySpace:
		if f.row < len(f.fields) {
			field := &f.fields[f.row]

			if len(field.options) > 0 {
				field.value = (field.value + 1) % len(field.options)
			}
		}
	}

	return nil
}

func (m *model) editInput(key tea.KeyPressMsg) tea.Cmd {
	f := m.form
	input := f.fields[f.row].input

	switch key.String() {
	case keyBrowse:
		if f.row == sourceField || f.row == targetField {
			return m.browseField()
		}
	case keyEnter, keyEscape, keyTab, keyBackTab:
		f.editing = false
		input.Blur()

		switch key.String() {
		case keyTab:
			f.moveFocus(1)
		case keyBackTab:
			f.moveFocus(-1)
		}

		return nil
	}

	return m.updateInput(key)
}

func (m *model) updateInput(message tea.Msg) tea.Cmd {
	input := m.form.fields[m.form.row].input
	updated, cmd := input.Update(message)
	*input = updated
	return cmd
}

func (m *model) activateControl() tea.Cmd {
	f := m.form

	switch f.row {
	case confirmForm:
		m.status, m.statusError = "", false
		return m.reviewForm(false)
	case browseSource, browseTarget:
		return m.browseField()
	default:
		if input := f.fields[f.row].input; input != nil {
			f.editing = true
			return input.Focus()
		}
	}

	return nil
}

func (m *model) reviewForm(temporary bool) tea.Cmd {
	f := m.form
	options := projection.Options{
		Strategy: projection.Strategy(
			f.fields[strategyField].options[f.fields[strategyField].value],
		),
	}

	if options.Strategy == projection.Both {
		options.CompactName = f.fields[compactNameField].input.Value()
		options.ExpandedName = f.fields[expandedNameField].input.Value()
	}

	options, err := options.Validated()

	if err != nil {
		m.statusError = true
		m.status = err.Error()
		return nil
	}

	source := expandHome(f.fields[sourceField].input.Value())

	if source == "" {
		m.statusError = true
		m.status = "Source directory is required."
		return nil
	}

	if f.preview {
		return m.loadPreview(
			source,
			options,
		)
	}

	if temporary {
		config := mount.Config{
			Source:     source,
			Projection: options,
			Mode:       mount.Foreground,
			ReadOnly:   true,
		}
		m.applyResult(result{screen: review, config: &config, temporary: true})
		return nil
	}

	mode := mount.Mode(f.fields[executionField].options[f.fields[executionField].value])
	config, err := (mount.Config{
		Source:     source,
		Target:     expandHome(f.fields[targetField].input.Value()),
		Projection: options,
		Mode:       mode,
		ReadOnly:   f.fields[accessField].value == 1,
	}).Validated()

	if err != nil {
		m.statusError = true
		m.status = err.Error()
		return nil
	}

	m.busy = true
	return func() tea.Msg {
		validated, err := m.services.Validate.Validate(
			m.ctx,
			config,
		)

		if err != nil {
			return result{
				err: err,
				status: "Could not validate mount configuration. " + mount.Recovery(
					err,
				),
			}
		}

		return result{screen: review, config: &validated}
	}
}

func expandHome(path string) string {
	if path == "~" || strings.HasPrefix(
		path,
		"~/",
	) {
		if home, err := os.UserHomeDir(); err == nil {
			return filepath.Join(
				home,
				strings.TrimPrefix(
					path,
					"~",
				),
			)
		}
	}

	return path
}
