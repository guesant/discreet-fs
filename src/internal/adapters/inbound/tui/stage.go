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
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strconv"

	"charm.land/bubbles/v2/textinput"
	tea "charm.land/bubbletea/v2"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/diagnostic"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	profile "github.com/guesant/discreet-fs/src/internal/application/commands/profile"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	stageFieldMinWidth = 8
	stageFieldPadding  = 2
	stageFieldRows     = 2
	profilesMenuIndex  = 3
	doctorMenuIndex    = 4
)

const (
	installCompletionLabel = "Install completion"
	importProfileLabel     = "Import profile"
	duplicateProfileLabel  = "Duplicate profile"
	exportProfileLabel     = "Export profile"
	exportRedactedLabel    = "Export redacted profile"
	newFileLabel           = "New JSON file"
	newProfileNameLabel    = "New profile name"
	originalPathField      = "Original path"
)

type stageState struct {
	names         []string
	checks        []desktop.Check
	index         int
	operation     string
	labels        []string
	fields        []textinput.Model
	field         int
	from          screen
	pending       tea.Cmd
	preview       string
	previewOffset int
}

type stageResult struct {
	pending tea.Cmd
	preview string
	names   []string
	checks  []desktop.Check
	status  string
	failed  bool
	err     error
}

func (m *model) applyStage(message stageResult) {
	m.busy = false

	if message.preview != "" {
		m.stage.pending, m.stage.preview = message.pending, message.preview
		m.stage.previewOffset = 0
		m.screen = stageFormPage
	}

	m.status, m.statusError = message.status, message.failed

	if message.err != nil {
		entry := diagnostic.For(message.err)
		m.status = fmt.Sprintf(
			sSText,
			entry.Code,
			message.status,
		)
	}

	if message.names != nil {
		m.stage.names = message.names
		m.stage.index = min(
			m.stage.index,
			max(
				0,
				len(message.names)-1,
			),
		)
	}

	if message.checks != nil {
		m.stage.checks = message.checks
	}
}

func (m *model) listProfiles() tea.Cmd {
	m.busy = true
	return func() tea.Msg {
		names, err := m.services.Profiles.List(m.ctx)
		return stageResult{
			names: names,
			status: profileStatus(
				err,
				"",
			),
			failed: err != nil,
			err:    err,
		}
	}
}

func (m *model) runDoctor(target string) tea.Cmd {
	m.busy = true
	return func() tea.Msg {
		return stageResult{
			checks: desktop.Doctor(
				m.ctx,
				m.services.Profiles,
				m.services.Active,
				target,
			),
		}
	}
}

func (m *model) openMount() tea.Cmd {
	m.busy = true
	target := m.selected.Target
	return func() tea.Msg {
		if err := desktop.Open(
			m.ctx,
			m.services.Active,
			target,
		); err != nil {
			return stageResult{status: err.Error(), failed: true, err: err}
		}

		return stageResult{status: "File manager opened."}
	}
}

func (m *model) stageKey(key tea.KeyPressMsg) tea.Cmd {
	if m.screen == stageFormPage {
		return m.stageFormKey(key)
	}

	name := key.String()

	if name == keyLeft || name == keyEscape {
		if m.screen == doctorPage && m.page == manageMenuIndex {
			m.screen = manage
			return nil
		}

		m.sidebar = true
		return nil
	}

	if m.screen == doctorPage {
		return m.doctorKey(name)
	}

	switch name {
	case keyEnter:
		if len(m.stage.names) != 0 {
			return m.previewProfile(m.stage.names[m.stage.index])
		}
	case "m":
		if !m.services.PreviewOnly && len(m.stage.names) != 0 {
			return m.startStageForm(
				mountProfileLabel,
				"Execution (foreground, background, safe, or temporary)",
			)
		}
	case "s", "p":
		if m.services.PreviewOnly || len(m.stage.names) == 0 {
			return nil
		}

		return m.startPrivacyStage(name)
	case "up", "k":
		m.stage.index = max(
			0,
			m.stage.index-1,
		)
	case keyDown, "j":
		m.stage.index = min(
			max(
				0,
				len(m.stage.names)-1,
			),
			m.stage.index+1,
		)
	case "i":
		return m.startStageForm(
			importProfileLabel,
			"JSON file",
			"New name (optional)",
			"Source override (optional)",
			"Target override (optional)",
		)
	case "a":
		if !m.services.PreviewOnly && len(m.stage.names) > 0 {
			return m.confirmMountAll()
		}
	case "d", "n", "x", "X", "v", "b", "c":
		return m.profileAction(name)
	case "r":
		return m.listProfiles()
	}

	return nil
}

func (m *model) profileAction(name string) tea.Cmd {
	if len(m.stage.names) == 0 {
		return nil
	}

	switch name {
	case "n":
		return m.startStageForm(
			renameProfileLabel,
			newProfileNameLabel,
		)
	case "v":
		return m.startStageForm(
			virtualPathLabel,
			originalPathField,
		)
	case "b":
		return m.startStageForm(
			originalPathLabel,
			"Virtual path",
		)
	case "c":
		return m.startStageForm(
			copyPathLabel,
			originalPathField,
			"Virtual path index (if multiple)",
		)
	case "d":
		return m.startStageForm(
			duplicateProfileLabel,
			newProfileNameLabel,
		)
	case "x":
		return m.startStageForm(
			exportProfileLabel,
			newFileLabel,
		)
	case "X":
		return m.startStageForm(
			exportRedactedLabel,
			newFileLabel,
		)
	}

	return nil
}

func (m *model) startStageForm(
	operation string,
	labels ...string,
) tea.Cmd {
	m.stage.operation, m.stage.labels = operation, labels
	m.stage.from = m.screen
	m.stage.fields = make(
		[]textinput.Model,
		len(labels),
	)

	for i := range labels {
		field := textinput.New()
		field.SetWidth(
			max(
				stageFieldMinWidth,
				m.contentWidth()-frameColumns-stageFieldPadding,
			),
		)
		m.stage.fields[i] = field
	}

	m.stage.field = 0
	m.screen = stageFormPage
	return m.stage.fields[0].Focus()
}

func (m *model) stageFormKey(key tea.KeyPressMsg) tea.Cmd {
	if m.stage.preview != "" {
		switch key.String() {
		case "up", "k":
			m.stage.previewOffset = max(
				0,
				m.stage.previewOffset-1,
			)
		case keyDown, "j":
			m.stage.previewOffset = min(
				m.stage.previewOffset+1,
				m.stagePreviewLimit(),
			)
		case keyEnter, keyEscape:
			pending := m.stage.pending
			m.stage.pending, m.stage.preview = nil, ""
			m.screen = m.stage.from

			if key.String() == keyEnter && pending != nil {
				m.busy = true
				return pending
			}
		}

		return nil
	}

	switch key.String() {
	case keyEscape:
		m.screen = m.stage.from
	case keyTab, keyBackTab:
		m.stage.fields[m.stage.field].Blur()
		delta := 1

		if key.String() == keyBackTab {
			delta = -1
		}

		count := len(m.stage.fields)
		m.stage.field = (m.stage.field + delta + count) % count
		return m.stage.fields[m.stage.field].Focus()
	case keyEnter:
		if m.stage.fields[0].Value() == "" {
			m.status, m.statusError = "Complete the first field.", true
			return nil
		}

		return m.submitStage()
	default:
		field, cmd := m.stage.fields[m.stage.field].Update(key)
		m.stage.fields[m.stage.field] = field
		return cmd
	}

	return nil
}

func reviewNative(
	action string,
	operation func(bool) (string, error),
) stageResult {
	output, err := operation(false)

	if err != nil || action == statusText {
		return integrationResult(
			output,
			err,
		)
	}

	if action == generateText || action == "logs" {
		return stageResult{preview: output}
	}

	return stageResult{
		preview: output,
		pending: func() tea.Msg {
			output, err := operation(true)
			return integrationResult(
				output,
				err,
			)
		},
	}
}

func (m *model) submitStage() tea.Cmd {
	fields := make(
		[]string,
		len(m.stage.fields),
	)

	for i, field := range m.stage.fields {
		fields[i] = field.Value()
	}

	operation := m.stage.operation
	var selected string

	if len(m.stage.names) > 0 {
		selected = m.stage.names[m.stage.index]
	}

	m.busy = true
	m.screen = m.stage.from
	return func() tea.Msg {
		var err error

		switch operation {
		case mountProfileLabel:
			return m.reviewProfile(
				selected,
				mount.Mode(fields[0]),
			)
		case virtualPathLabel, originalPathLabel, copyPathLabel:
			return m.profilePaths(
				selected,
				operation,
				fields,
			)
		case renameProfileLabel:
			if err := desktop.CheckProfileRename(selected); err != nil {
				return stageResult{status: err.Error(), failed: true, err: err}
			}

			err = m.services.Transfer.Commands.Rename(
				m.ctx,
				selected,
				fields[0],
			)
		case desktopIntegrationLabel:
			return m.stageDesktop(fields)
		case systemdServiceLabel:
			return m.stageSystemd(
				selected,
				fields,
			)
		case sourceExclusionLabel:
			return m.stageSourceExclusion(
				selected,
				fields,
			)
		case installCompletionLabel:
			if err = m.services.InstallCompletion(
				m.ctx,
				fields[0],
			); err != nil {
				return stageResult{status: err.Error(), failed: true, err: err}
			}

			return stageResult{
				status: "Completion installed. Start a new shell to load it.",
			}
		case importProfileLabel:
			err = m.services.Transfer.ImportFile(
				m.ctx,
				fields[0],
				fields[1],
				fields[2],
				fields[3],
			)
		case duplicateProfileLabel:
			err = m.services.Transfer.Duplicate(
				m.ctx,
				selected,
				fields[0],
			)
		case exportProfileLabel, exportRedactedLabel:
			err = m.services.Transfer.Export(
				m.ctx,
				selected,
				fields[0],
				nil,
				operation == exportRedactedLabel,
			)
		}

		if err != nil {
			return stageResult{
				status: profileStatus(
					err,
					"",
				),
				failed: true,
				err:    err,
			}
		}

		names, err := m.services.Profiles.List(m.ctx)
		return stageResult{
			names: names,
			status: profileStatus(
				err,
				"Profile operation completed.",
			),
			failed: err != nil,
			err:    err,
		}
	}
}

func integrationResult(
	output string,
	err error,
) stageResult {
	if err != nil {
		return stageResult{
			status: "Integration failed. Run the equivalent CLI command for details.",
			failed: true,
			err:    err,
		}
	}

	if output == "" {
		output = "Done."
	}

	return stageResult{status: output}
}

func profileStatus(
	err error,
	success string,
) string {
	switch {
	case err == nil:
		return success
	case errors.Is(
		err,
		os.ErrExist,
	):
		return "Destination already exists. Choose a new name or file."
	case errors.Is(
		err,
		os.ErrNotExist,
	):
		return "Profile or file unavailable. Check the name or path."
	}

	if safe, ok := errors.AsType[profile.TransferError](err); ok {
		return safe.Error()
	}

	return "Check the profile name, configuration values, and file permissions."
}

func (m *model) stagePreviewRows() []string {
	return wrapRows(
		m.stage.preview,
		max(
			1,
			m.contentWidth()-frameColumns,
		),
	)
}

func (m *model) stagePreviewLimit() int {
	return max(
		0,
		len(m.stagePreviewRows())-max(
			1,
			m.pageSize(),
		),
	)
}

func (m *model) stageView() screenView {
	switch m.screen {
	case stageFormPage:
		if m.stage.preview != "" {
			rows := m.stagePreviewRows()
			first := min(
				m.stage.previewOffset,
				m.stagePreviewLimit(),
			)
			last := min(
				first+max(
					1,
					m.pageSize(),
				),
				len(rows),
			)
			help := "↑↓ Scroll  Esc Back"

			if m.stage.pending != nil {
				help = "↑↓ Scroll  Enter Apply  Esc Cancel"
			}

			return screenView{"Review " + m.stage.operation, help, rows[first:last]}
		}

		var rows []string

		visible := max(
			1,
			m.pageSize()/stageFieldRows,
		)
		first := max(
			0,
			m.stage.field-visible+1,
		)
		last := min(
			len(m.stage.labels),
			first+visible,
		)

		for i := first; i < last; i++ {
			label := m.stage.labels[i]
			rows = append(
				rows,
				label,
				m.stage.fields[i].View(),
			)
		}

		return screenView{m.stage.operation, "Tab Next  Enter Confirm  Esc Cancel", rows}
	case doctorPage:
		var rows []string

		for _, check := range m.stage.checks {
			rows = append(
				rows,
				check.Status+" "+check.Name+" · "+check.Message,
			)
		}

		return screenView{
			navigation[doctorMenuIndex],
			"← Back  r Run checks  c Completion  n Desktop integrations",
			rows,
		}
	default:
		rows := []string{"No saved profiles."}

		if len(m.stage.names) > 0 {
			rows = nil
			start := max(
				0,
				m.stage.index-max(
					1,
					m.pageSize()-1,
				)+1,
			)

			for i, name := range m.stage.names[start:] {
				rows = append(
					rows,
					m.theme.item(
						strconv.Quote(name),
						start+i == m.stage.index,
						m.contentWidth()-frameColumns,
					),
				)
			}
		}

		help := "← Sidebar  ↑↓ Select  Enter Preview  i Import  d Duplicate  n Rename  " +
			"x/X Export  v Virtual  b Original  c Clipboard"

		if !m.services.PreviewOnly {
			help += "  m Mount  a Mount all  s Systemd  p Privacy"
		}

		return screenView{
			navigation[profilesMenuIndex],
			help,
			rows,
		}
	}
}

const (
	mountProfileLabel       = "Mount profile"
	desktopIntegrationLabel = "Desktop integration"
	systemdServiceLabel     = "Systemd user service"
	sourceExclusionLabel    = "Source exclusion"
)

func (m *model) doctorKey(name string) tea.Cmd {
	switch name {
	case "r":
		return m.runDoctor("")
	case "n":
		if !m.services.PreviewOnly {
			return m.startStageForm(
				desktopIntegrationLabel,
				"Operation (generate, status, install, remove, settings)",
				"Entry (launcher, icon, shortcut, dolphin, thunar, nemo, "+
					"nautilus, autostart) or panel (startup, search)",
				"Saved profile or absolute mount target (for shortcut)",
			)
		}
	case "c":
		return m.startStageForm(
			installCompletionLabel,
			"Shell (bash, zsh, fish, powershell)",
		)
	}

	return nil
}

const (
	sSText       = "[%s] %s"
	generateText = "generate"
	statusText   = "status"
)

func (m *model) stageDesktop(fields []string) tea.Msg {
	if fields[0] == "settings" {
		return reviewNative(
			fields[0],
			func(apply bool) (string, error) {
				return desktop.Settings(
					m.ctx,
					fields[1],
					apply,
				)
			},
		)
	}

	options, err := m.stageDesktopOptions(fields)

	if err != nil {
		return integrationResult(
			"",
			err,
		)
	}

	return reviewNative(
		fields[0],
		func(apply bool) (string, error) {
			options.Apply = apply
			return desktop.Desktop(
				m.ctx,
				fields[0],
				fields[1],
				options,
			)
		},
	)
}

func (m *model) stageSystemd(
	selected string,
	fields []string,
) tea.Msg {
	restart := fields[1]

	if restart == "" {
		restart = "no"
	}

	return reviewNative(
		fields[0],
		func(apply bool) (string, error) {
			return desktop.Systemd(
				m.ctx,
				fields[0],
				selected,
				restart,
				apply,
			)
		},
	)
}

func (m *model) stageSourceExclusion(
	selected string,
	fields []string,
) tea.Msg {
	saved, err := m.services.Profiles.Get(
		m.ctx,
		selected,
	)

	if err != nil {
		return integrationResult(
			"",
			err,
		)
	}

	if len(saved.Config.Sources) != 0 {
		return integrationResult(
			"",
			errors.New(
				"use the CLI with an explicit path for source "+
					"privacy operations",
			),
		)
	}

	output, err := desktop.Privacy(
		m.ctx,
		fields[0],
		fields[1],
		saved.Config.Source,
		fields[2],
		false,
	)

	if err != nil || fields[0] == "status" {
		return integrationResult(
			output,
			err,
		)
	}

	return stageResult{
		preview: output,
		pending: func() tea.Msg {
			result, err := desktop.Privacy(
				m.ctx,
				fields[0],
				fields[1],
				saved.Config.Source,
				fields[2],
				true,
			)
			return integrationResult(
				result,
				err,
			)
		},
	}
}

func (m *model) stageDesktopOptions(fields []string) (desktop.EntryOptions, error) {
	if fields[1] != "shortcut" {
		return desktop.EntryOptions{}, nil
	}

	if filepath.IsAbs(fields[2]) {
		return desktop.EntryOptions{Target: fields[2]}, nil
	}

	options := desktop.EntryOptions{Profile: fields[2]}

	if options.Profile == "" || (fields[0] != "install" && fields[0] != "generate") {
		return options, nil
	}

	_, err := m.services.Profiles.Get(
		m.ctx,
		options.Profile,
	)
	return options, err
}

func (m *model) startPrivacyStage(name string) tea.Cmd {
	if name == "s" {
		return m.startStageForm(
			systemdServiceLabel,
			"Operation (status, logs, generate, install, start, stop, "+
				"restart, enable, disable, remove)",
			"Restart policy (no or on-failure, for generate or install)",
		)
	}

	return m.startStageForm(
		sourceExclusionLabel,
		"Operation (status, exclude, restore)",
		"Provider (baloo, localsearch, zoxide)",
		"Shell (for zoxide)",
	)
}
