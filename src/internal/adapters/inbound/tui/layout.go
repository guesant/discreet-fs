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
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"
)

const (
	railMinWidth     = 72
	splitMinWidth    = 100
	railWidth        = 22
	panelGap         = 1
	frameColumns     = 4
	frameRows        = 2
	chromeRows       = 3
	fieldLabelWidth  = 15
	comparisonPanels = 2
	selectionColumns = 2
)

type terminalTheme struct {
	heading  lipgloss.Style
	border   lipgloss.Style
	accent   lipgloss.Style
	selected lipgloss.Style
	dim      lipgloss.Style
	warning  lipgloss.Style
	failure  lipgloss.Style
}

func newTerminalTheme(isDark bool) terminalTheme {
	color := lipgloss.LightDark(isDark)
	style := lipgloss.NewStyle()
	return terminalTheme{
		heading: style.Bold(true),
		border: style.Foreground(
			color(
				lipgloss.Color("24"),
				lipgloss.Color("67"),
			),
		),
		accent: style.Bold(true).
			Foreground(
				color(
					lipgloss.Color("30"),
					lipgloss.Color("80"),
				),
			),
		selected: style.Bold(true).Reverse(true),
		dim:      style.Faint(true),
		warning: style.Bold(true).
			Foreground(
				color(
					lipgloss.Color("130"),
					lipgloss.Color("221"),
				),
			),
		failure: style.Bold(true).
			Foreground(
				color(
					lipgloss.Color("124"),
					lipgloss.Color("203"),
				),
			),
	}
}

func fit(
	value string,
	width int,
) string {
	if width <= 0 {
		return ""
	}

	return ansi.Truncate(
		value,
		width,
		"…",
	)
}

func fill(
	value string,
	width int,
) string {
	value = fit(
		value,
		width,
	)
	return value + strings.Repeat(
		" ",
		max(
			0,
			width-lipgloss.Width(value),
		),
	)
}

func (t terminalTheme) panel(
	title string,
	rows []string,
	width,
	height int,
) string {
	inner := width - frameColumns

	if inner < 1 || height < frameRows+1 {
		return fit(
			title,
			width,
		)
	}

	title = fit(
		" "+title+" ",
		width-frameRows,
	)
	top := t.border.Render("┌") + t.accent.Render(title) +
		t.border.Render(
			strings.Repeat(
				"─",
				width-frameRows-lipgloss.Width(title),
			)+"┐",
		)
	side := t.border.Render("│")
	var out strings.Builder
	out.WriteString(top + "\n")

	for row := range height - frameRows {
		var value string

		if row < len(rows) {
			value = rows[row]
		}

		out.WriteString(
			side + " " + fill(
				value,
				inner,
			) + " " + side + "\n",
		)
	}

	out.WriteString(
		t.border.Render(
			"└" + strings.Repeat(
				"─",
				width-frameRows,
			) + "┘",
		),
	)
	return out.String()
}

func (m *model) contentWidth() int {
	if m.width >= railMinWidth {
		return m.width - railWidth - panelGap
	}

	return m.width
}

func (m *model) pageSize() int {
	return max(
		1,
		m.height-chromeRows-frameRows,
	)
}

const (
	browseButton         = "[ Browse ]"
	inlineBrowseMinWidth = 46
)

func inlineBrowse(width int) bool { return width >= inlineBrowseMinWidth }

func (m *model) resizeInputs() {
	width := max(
		1,
		m.contentWidth()-frameColumns-fieldLabelWidth,
	)

	for index, field := range m.form.fields {
		if field.input != nil {
			inputWidth := width

			if (index == sourceField || index == targetField) &&
				inlineBrowse(m.contentWidth()-frameColumns) {
				inputWidth -= len(browseButton) + panelGap
			}

			field.input.SetWidth(inputWidth)
		}
	}
}

func windowStart(
	cursor,
	size int,
) int {
	return max(
		0,
		cursor-size+1,
	)
}

func (t terminalTheme) item(
	label string,
	focused bool,
	width int,
) string {
	if focused {
		return t.selected.Render(
			fill(
				"› "+label,
				width,
			),
		)
	}

	return fit(
		"  "+label,
		width,
	)
}
