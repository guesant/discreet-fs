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
	"context"
	"io"

	tea "charm.land/bubbletea/v2"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	emptyProjection = "No directories to project."
	readWriteLabel  = "read-write"
	readOnlyLabel   = "read-only"
	keyDown         = "down"
	keyEnter        = "enter"
	keyTab          = "tab"
	keySpace        = "space"
	keyBackTab      = "shift+tab"
	keyBrowse       = "ctrl+d"
	keyEscape       = "esc"
	keyRight        = "right"
	keyLeft         = "left"
)

type Services struct {
	PreviewOnly bool
	Preview     inbound.ProjectionPreview
	Paths       inbound.ProjectionPaths
	Validate    inbound.MountValidator
	Reload      inbound.MountReloader
	Start       inbound.MountStarter
	Active      inbound.MountQueries
	Stop        inbound.MountStopper
}

type screen int

const (
	editor screen = iota
	review
	preview
	manage
	inspect
	confirmUnmount
	pickDirectory
)

type model struct {
	services      Services
	ctx           context.Context
	screen        screen
	cursor        int
	form          *form
	drafts        [2]form
	page          int
	sidebar       bool
	visit         uint64
	loadingMounts bool
	picker        directoryPicker
	config        mount.Config
	mounts        []mount.Active
	selected      mount.Active
	lines         []string
	offset        int
	width         int
	height        int
	theme         terminalTheme
	status        string
	statusError   bool
	busy          bool
}

const (
	defaultTerminalHeight = 24
	defaultTerminalWidth  = 80
	previewMenuIndex      = 1
	manageMenuIndex       = 2
)

func Run(
	services Services,
	input io.Reader,
	output io.Writer,
) error {
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	m := &model{
		services: services,
		ctx:      ctx,
		width:    defaultTerminalWidth,
		height:   defaultTerminalHeight,
		theme:    newTerminalTheme(true),
		sidebar:  true,
	}
	m.drafts[0], m.drafts[1] = newForm(false), newForm(true)
	m.form = &m.drafts[0]

	if services.PreviewOnly {
		m.page = previewMenuIndex
		m.form = &m.drafts[previewMenuIndex]
	}

	m.resizeInputs()
	_, err := tea.NewProgram(
		m,
		tea.WithInput(input),
		tea.WithOutput(output),
	).
		Run()
	return err
}

func (*model) Init() tea.Cmd { return tea.RequestBackgroundColor }

func (m *model) Update(message tea.Msg) (tea.Model, tea.Cmd) {
	switch message := message.(type) {
	case tea.BackgroundColorMsg:
		m.theme = newTerminalTheme(message.IsDark())
	case tea.WindowSizeMsg:
		m.width, m.height = message.Width, message.Height
		m.scroll("resize")
		m.resizeInputs()
	case mountListResult:
		m.applyMountList(message)
	case result:
		m.applyResult(message)
	case tea.PasteMsg:
		if !m.busy && !m.sidebar && m.screen == editor && m.form.editing {
			return m, m.updateInput(message)
		}
	case tea.KeyPressMsg:
		key := message.String()

		if key == "ctrl+c" || (m.sidebar && !m.busy && key == "q") {
			return m, tea.Quit
		}

		if !m.busy {
			return m, m.key(message)
		}
	}

	return m, nil
}

func (m *model) applyResult(message result) {
	m.busy = false
	m.status = message.status
	m.statusError = message.err != nil

	if message.err == nil {
		if message.screen == manage && m.cursor >= len(message.mounts) {
			m.cursor = max(
				0,
				len(message.mounts)-1,
			)
		}

		m.screen, m.mounts, m.lines, m.offset = message.screen,
			message.mounts, message.lines, 0

		if message.config != nil {
			m.config = *message.config
		}

		if message.picker != nil {
			m.picker = *message.picker
		}

		if message.selected != nil {
			m.selected = *message.selected
		}
	}
}

func (m *model) key(key tea.KeyPressMsg) tea.Cmd {
	name := key.String()

	if m.sidebar {
		return m.sidebarKey(name)
	}

	if m.screen == editor && m.form.editing {
		return m.edit(key)
	}

	if m.screen == editor || m.screen == manage {
		if name == keyLeft || name == keyEscape {
			m.sidebar = true
			return nil
		}
	}

	if name == keyEscape {
		switch m.screen {
		case pickDirectory:
			m.returnFromPicker()
		case review, preview:
			m.screen = editor
		case inspect, confirmUnmount:
			m.screen = manage
		}

		m.status = ""
		return nil
	}

	switch m.screen {
	case editor:
		return m.edit(key)
	case pickDirectory:
		return m.pickKey(key.String())
	case review:
		if key.String() == keyEnter {
			return m.startMount()
		}

		m.scroll(key.String())
	case preview, inspect:
		m.scroll(key.String())
	case manage:
		return m.manageKey(key.String())
	case confirmUnmount:
		if key.String() == keyEnter {
			return m.unmount()
		}
	}

	return nil
}

func (m *model) scroll(key string) {
	width := max(
		1,
		m.contentWidth()-frameColumns,
	)
	var limit int

	switch m.screen {
	case preview:
		limit = len(m.wrappedPreview(width)) - max(
			1,
			m.pageSize()-1,
		)
	case inspect:
		limit = len(
			m.mountDetails(
				m.selected,
				width,
			),
		) - m.pageSize()
	case review:
		limit = len(
			wrapRows(
				describe(m.config),
				width,
			),
		) - max(
			0,
			m.pageSize()-1,
		)
	}

	limit = max(
		0,
		limit,
	)
	m.offset = min(
		limit,
		m.offset,
	)

	switch key {
	case "up", "k":
		m.offset = max(
			0,
			min(
				limit,
				m.offset,
			)-1,
		)
	case keyDown, "j":
		m.offset = min(
			limit,
			m.offset+1,
		)
	}
}

func (m *model) sidebarKey(key string) tea.Cmd {
	page := m.page

	switch key {
	case keyRight, keyEnter:
		m.sidebar = false
	case "up", "k":
		page = max(
			0,
			page-1,
		)
	case keyDown, "j":
		page = min(
			manageMenuIndex,
			page+1,
		)
	}

	if m.services.PreviewOnly || page == m.page {
		return nil
	}

	m.page = page
	m.visit++
	m.loadingMounts = false
	m.status, m.statusError = "", false
	m.offset = 0

	if page == manageMenuIndex {
		m.screen = manage
		return m.refresh()
	}

	m.screen = editor
	m.form = &m.drafts[page]
	m.resizeInputs()
	return nil
}

type result struct {
	config   *mount.Config
	picker   *directoryPicker
	selected *mount.Active
	screen   screen
	mounts   []mount.Active
	lines    []string
	status   string
	err      error
}
