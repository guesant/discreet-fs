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
	"fmt"
	"strconv"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/diagnostic"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

var navigation = [...]string{
	"Create mount",
	"Preview projection",
	"Manage mounts",
	"Profiles",
	"Doctor",
}

type screenView struct {
	title string
	keys  string
	rows  []string
}

func (m *model) View() tea.View {
	view := tea.NewView(m.render())
	view.AltScreen = true
	return view
}

func (m *model) render() string {
	view := m.screenView()
	title := "DiscreetFS"

	if m.services.PreviewOnly {
		title = "DiscreetFS Preview"
	}

	header := m.theme.heading.Render(title) + "  " + m.theme.dim.Render(view.title)

	if m.height < chromeRows+frameRows+1 {
		return fit(
			header,
			m.width,
		)
	}

	height := m.height - chromeRows

	if m.sidebar && !m.help {
		view.keys = "↑↓ Page  → Content  Ctrl+R Privacy  q Quit"
	}

	body := m.workArea(
		view,
		height,
	)

	if m.width >= railMinWidth {
		side := m.theme.panel(
			m.panelTitle(
				"Workspace",
				m.sidebar,
			),
			m.navigationRows(railWidth-frameColumns),
			railWidth,
			height,
		)
		body = lipgloss.JoinHorizontal(
			lipgloss.Top,
			side,
			" ",
			body,
		)
	} else if m.sidebar && !m.help {
		body = m.theme.panel(
			"Workspace •",
			m.navigationRows(m.width-frameColumns),
			m.width,
			height,
		)
	}

	return strings.Join(
		[]string{
			fit(
				header,
				m.width,
			),
			body,
			fit(
				m.statusLine(),
				m.width,
			),
			fit(
				m.theme.accent.Render("F1 Help")+"  "+view.keys,
				m.width,
			),
		},
		"\n",
	)
}

func (m *model) workArea(
	view screenView,
	height int,
) string {
	width := m.contentWidth()
	view.title = m.panelTitle(
		view.title,
		!m.sidebar,
	)

	if !m.help && !m.private && m.screen == manage && m.width >= splitMinWidth {
		listWidth := width / comparisonPanels
		infoWidth := width - listWidth - panelGap
		list := m.theme.panel(
			view.title,
			m.mountRows(listWidth-frameColumns),
			listWidth,
			height,
		)
		details := []string{"Select a mount to see its details."}

		if len(m.mounts) > 0 {
			details = m.mountDetails(
				m.mounts[m.cursor],
				infoWidth-frameColumns,
			)
		}

		info := m.theme.panel(
			"Selected mount",
			details,
			infoWidth,
			height,
		)
		return lipgloss.JoinHorizontal(
			lipgloss.Top,
			list,
			" ",
			info,
		)
	}

	return m.theme.panel(
		view.title,
		view.rows,
		width,
		height,
	)
}

func (m *model) panelTitle(
	title string,
	focused bool,
) string {
	if focused {
		return title + " •"
	}

	return title
}

func (m *model) navigationRows(width int) []string {
	rows := make(
		[]string,
		0,
		len(navigation),
	)

	for index, label := range navigation {
		if m.services.PreviewOnly && (index == 0 || index == manageMenuIndex) {
			continue
		}

		rows = append(
			rows,
			m.theme.item(
				label,
				index == m.page,
				width,
			),
		)
	}

	return rows
}

func (m *model) statusLine() string {
	switch {
	case m.busy || (m.page == manageMenuIndex && m.loadingMounts):
		return m.theme.warning.Render("Working…")
	case m.private:
		return m.theme.dim.Render("Privacy mode · Ctrl+R shows data")
	case m.status != "" && m.statusError:
		return m.theme.failure.Render("Error · " + m.status)
	case m.status != "":
		return m.theme.heading.Render(m.status)
	default:
		return ""
	}
}

func (m *model) screenView() screenView {
	if m.help {
		entries := diagnostic.All()
		rows := make(
			[]string,
			0,
			len(entries)-m.helpOffset,
		)

		for _, entry := range entries[m.helpOffset:] {
			rows = append(
				rows,
				wrapRows(
					entry.Code+"  "+entry.Hint,
					max(
						1,
						m.contentWidth()-frameColumns,
					),
				)...,
			)
		}

		return screenView{"Offline error help", "↑↓ Scroll  F1/Esc Back", rows}
	}

	width := max(
		1,
		m.contentWidth()-frameColumns,
	)

	if m.private {
		return screenView{
			"DiscreetFS privacy mode",
			"Ctrl+R Show data  ← Sidebar",
			[]string{"[redacted]", "Paths and identifying names are hidden."},
		}
	}

	switch m.screen {
	case profilesPage, doctorPage, stageFormPage:
		return m.stageView()
	case editor:
		title := navigation[0]

		if m.form.preview {
			title = navigation[previewMenuIndex]
		}

		keys := m.formKeys()

		if !m.form.preview && !m.form.editing {
			keys += "  Ctrl+S Suggest  Ctrl+T Temporary read-only"
		}

		return screenView{title, keys, m.formRows(width)}
	case pickDirectory:
		return screenView{
			"Choose directory",
			"↑↓ Move  Enter Open  Space Select  Esc Back",
			m.pickerRows(width),
		}
	case review:
		return screenView{
			"Review mount",
			"↑↓ Scroll  Enter Mount  Esc Edit",
			m.reviewRows(width),
		}
	case preview:
		return screenView{"Projection preview", "↑↓ Scroll  Esc Edit", m.previewRows(width)}
	case manage:
		keys := "← Sidebar  r Refresh"

		if len(m.mounts) > 0 {
			keys = "↑↓ Move  ↵ Inspect  o Open  t Terminal  d Doctor  l Reload  u " +
				"Unmount  r List"
		}

		return screenView{"Active mounts", keys, m.mountRows(width)}
	case inspect:
		return screenView{
			"Mount details",
			"↑↓ Scroll  o Open  t Terminal  u Unmount  Esc Back",
			m.inspectRows(width),
		}
	case confirmUnmount:
		rows := wrapRows(
			"Unmount "+strconv.Quote(m.selected.Target)+"?",
			width,
		)
		rows[0] = m.theme.warning.Render(rows[0])
		return screenView{"Confirm unmount", "Enter Confirm  Esc Cancel", rows}
	default:
		return screenView{}
	}
}

func (m *model) formKeys() string {
	f := m.form

	if f.editing {
		if f.row == sourceField || f.row == targetField {
			return "←→ Cursor  Enter Done  Tab Next  Ctrl+D Browse"
		}

		return "←→ Cursor  Enter Done  Tab Next"
	}

	switch f.row {
	case browseSource, browseTarget:
		return "← Sidebar  Tab Move  Enter Browse"
	case confirmForm:
		return "← Sidebar  Tab Move  Enter Confirm"
	case sourceField, targetField:
		return "← Sidebar  Tab Move  Enter Edit  Ctrl+D Browse"
	case compactNameField, expandedNameField:
		return "← Sidebar  Tab Move  Enter Edit"
	default:
		return "← Sidebar  Tab Move  Space Choose"
	}
}

func (m *model) formRows(width int) []string {
	var focused int
	controls := m.form.controls()
	rows := make(
		[]string,
		0,
		len(controls),
	)

	for _, control := range controls {
		selected := control == m.form.row

		if inlineBrowse(width) {
			switch control {
			case browseSource, browseTarget:
				continue
			case sourceField, targetField:
				browse := m.form.row == browseSource && control == sourceField ||
					m.form.row == browseTarget && control == targetField

				if selected || browse {
					focused = len(rows)
				}

				rows = append(
					rows,
					m.inlinePathRow(
						control,
						width,
						selected,
						browse,
					),
				)
				continue
			}
		}

		if selected {
			focused = len(rows)
		}

		rows = append(
			rows,
			m.theme.item(
				m.formLabel(control),
				selected && !m.sidebar,
				width,
			),
		)
	}

	start := windowStart(
		focused,
		m.pageSize(),
	)
	return rows[start:]
}

func (m *model) inlinePathRow(
	control,
	width int,
	selected,
	browse bool,
) string {
	buttonWidth := len(browseButton)
	label := m.theme.item(
		m.formLabel(control),
		selected && !m.sidebar,
		width-buttonWidth-panelGap,
	)
	button := browseButton

	if browse && !m.sidebar {
		button = m.theme.selected.Render(button)
	}

	return fill(
		label,
		width-buttonWidth-panelGap,
	) + " " + button
}

func (m *model) formLabel(control int) string {
	switch control {
	case confirmForm:
		return "[ Confirm ]"
	case browseSource:
		return strings.Repeat(
			" ",
			fieldLabelWidth-selectionColumns,
		) + "[ Browse source ]"
	case browseTarget:
		return strings.Repeat(
			" ",
			fieldLabelWidth-selectionColumns,
		) + "[ Browse mount point ]"
	default:
		field := m.form.fields[control]
		var value string

		if field.input != nil {
			value = field.input.View()
		} else {
			value = "‹ " + field.options[field.value] + " ›"
		}

		return fill(
			field.label,
			fieldLabelWidth-selectionColumns,
		) + value
	}
}

func (m *model) pickerRows(width int) []string {
	picker := m.picker
	size := max(
		1,
		m.pageSize()-frameRows,
	)
	start := windowStart(
		picker.cursor,
		size,
	)
	rows := []string{
		m.theme.heading.Render(strconv.Quote(picker.directory)),
		position(
			picker.cursor,
			len(picker.names),
		),
	}

	for index := start; index < min(
		len(picker.names),
		start+size,
	); index++ {
		rows = append(
			rows,
			m.theme.item(
				strconv.Quote(picker.names[index]),
				index == picker.cursor,
				width,
			),
		)
	}

	return rows
}

func position(
	index,
	count int,
) string {
	return fmt.Sprintf(
		"%d / %d",
		index+1,
		count,
	)
}

func (m *model) wrappedPreview(width int) []string {
	return wrapRows(
		strings.Join(
			m.lines,
			"\n",
		),
		width,
	)
}

func (m *model) previewRows(width int) []string {
	if len(m.lines) == 0 {
		return []string{emptyProjection}
	}

	size := max(
		1,
		m.pageSize()-1,
	)
	lines := m.wrappedPreview(width)
	start := min(
		m.offset,
		max(
			0,
			len(lines)-size,
		),
	)
	return append(
		[]string{
			m.theme.dim.Render(
				position(
					start,
					len(lines),
				),
			),
		},
		lines[start:min(
			start+size,
			len(lines),
		)]...,
	)
}

func (m *model) mountRows(width int) []string {
	if len(m.mounts) == 0 {
		return []string{"No managed mounts."}
	}

	size := max(
		1,
		m.pageSize()-1,
	)
	start := windowStart(
		m.cursor,
		size,
	)
	rows := []string{
		m.theme.dim.Render(
			position(
				m.cursor,
				len(m.mounts),
			),
		),
	}

	for index := start; index < min(
		len(m.mounts),
		start+size,
	); index++ {
		item := m.mounts[index]
		access := "rw"

		if item.ReadOnly {
			access = "ro"
		}

		label := fmt.Sprintf(
			"[%s · %s] %q",
			access,
			item.State,
			item.Target,
		)
		rows = append(
			rows,
			m.theme.item(
				label,
				index == m.cursor,
				width,
			),
		)
	}

	return rows
}

func (m *model) mountDetails(
	item mount.Active,
	width int,
) []string {
	rows := wrapRows(
		fmt.Sprintf(
			"Target  %q\nMount ID  %d\nState  %s\nRead-only  %t",
			item.Target,
			item.ID,
			item.State,
			item.ReadOnly,
		),
		width,
	)

	if item.Config != nil {
		rows = append(
			rows,
			"",
		)
		rows = append(
			rows,
			wrapRows(
				describe(*item.Config),
				width,
			)...,
		)
	}

	if item.ProjectionStale {
		rows = append(
			rows,
			m.theme.warning.Render("Projection refresh failed."),
		)
	}

	return rows
}

func (m *model) reviewRows(width int) []string {
	rows := wrapRows(
		m.reviewDescription(),
		width,
	)
	size := max(
		0,
		m.pageSize()-1,
	)
	start := min(
		m.offset,
		max(
			0,
			len(rows)-size,
		),
	)
	return append(
		rows[start:min(
			len(rows),
			start+size,
		)],
		m.theme.selected.Render("[ Mount ]"),
	)
}

func (m *model) inspectRows(width int) []string {
	return m.scrolled(
		m.mountDetails(
			m.selected,
			width,
		),
	)
}

func (m *model) scrolled(rows []string) []string {
	start := min(
		m.offset,
		max(
			0,
			len(rows)-m.pageSize(),
		),
	)
	return rows[start:]
}

func wrapRows(
	value string,
	width int,
) []string {
	return strings.Split(
		ansi.Hardwrap(
			value,
			width,
			false,
		),
		"\n",
	)
}
