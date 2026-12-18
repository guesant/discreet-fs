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
	"fmt"
	"io"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/diagnostic"

	profilecommand "github.com/guesant/discreet-fs/src/internal/application/commands/profile"

	tea "charm.land/bubbletea/v2"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	keyPrivacy      = "ctrl+r"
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
	StartPrivate      bool
	InitialSource     string
	InitialTarget     string
	Profiles          inbound.ProfileQueries
	Transfer          profilecommand.Transfer
	InstallCompletion func(
		context.Context,
		string,
	) error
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
	profilesPage
	doctorPage
	stageFormPage
)

type model struct {
	services      Services
	private       bool
	help          bool
	helpOffset    int
	stage         stageState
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
	temporary     bool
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
		private:  services.StartPrivate,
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

	if services.InitialSource != "" {
		m.form.fields[sourceField].input.SetValue(services.InitialSource)
		m.form.row = targetField
		m.sidebar = false
	}

	if services.InitialTarget != "" {
		m.page, m.screen, m.sidebar = manageMenuIndex, manage, false
		m.selected.Target = services.InitialTarget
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

func (m *model) Init() tea.Cmd {
	if m.services.InitialTarget != "" {
		m.mounts = []mount.Active{m.selected}
		return tea.Batch(
			tea.RequestBackgroundColor,
			m.inspect(),
		)
	}

	return tea.RequestBackgroundColor
}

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
	case stageResult:
		m.applyStage(message)
	case result:
		m.applyResult(message)
	case tea.PasteMsg:
		if !m.busy && !m.private && m.screen == stageFormPage && m.stage.preview == "" {
			field, cmd := m.stage.fields[m.stage.field].Update(message)
			m.stage.fields[m.stage.field] = field
			return m, cmd
		}

		if !m.busy && !m.private && !m.sidebar && m.screen == editor && m.form.editing {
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

	if m.statusError {
		entry := diagnostic.For(message.err)
		m.status = fmt.Sprintf(
			sSText,
			entry.Code,
			m.status,
		)
	}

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
			m.temporary = message.temporary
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

	if m.helpKey(name) {
		return nil
	}

	if handled, cmd := m.stageInput(key); handled {
		return cmd
	}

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
		m.leaveScreen()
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
	case preview:
		m.scroll(name)
	case inspect:
		return m.inspectKey(name)
	case manage:
		return m.manageKey(key.String())
	case confirmUnmount:
		if key.String() == keyEnter {
			return m.unmount()
		}
	}

	return nil
}

func (m *model) helpKey(name string) bool {
	if name == keyPrivacy {
		m.help = false
		return false
	}

	if name == "f1" && !m.private {
		if m.help {
			m.help = false
		} else if m.screen != stageFormPage && (m.screen != editor || !m.form.editing) {
			m.help, m.helpOffset = true, 0

			for i, entry := range diagnostic.All() {
				if strings.HasPrefix(
					m.status,
					"["+entry.Code+"]",
				) {
					m.helpOffset = i
					break
				}
			}
		}

		return true
	}

	if m.help {
		switch name {
		case keyEscape:
			m.help = false
		case "up", "k":
			m.helpOffset = max(
				0,
				m.helpOffset-1,
			)
		case keyDown, "j":
			m.helpOffset = min(
				len(diagnostic.All())-1,
				m.helpOffset+1,
			)
		}

		return true
	}

	return false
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
				m.reviewDescription(),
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
			len(navigation)-1,
			page+1,
		)
	}

	if m.services.PreviewOnly {
		if page == manageMenuIndex {
			if page > m.page {
				page++
			} else {
				page--
			}
		}

		page = max(
			previewMenuIndex,
			page,
		)
	}

	if page == m.page {
		return nil
	}

	m.page = page
	m.visit++
	m.loadingMounts = false
	m.status, m.statusError = "", false
	m.offset = 0

	if page == profilesMenuIndex {
		m.screen = profilesPage
		return m.listProfiles()
	}

	if page == doctorMenuIndex {
		m.screen = doctorPage
		return m.runDoctor("")
	}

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
	temporary bool
	config    *mount.Config
	picker    *directoryPicker
	selected  *mount.Active
	screen    screen
	mounts    []mount.Active
	lines     []string
	status    string
	err       error
}

func (m *model) stageInput(key tea.KeyPressMsg) (bool, tea.Cmd) {
	name := key.String()

	if name == keyPrivacy {
		m.private = !m.private

		if m.private && m.screen == pickDirectory {
			m.returnFromPicker()
		}

		return true, nil
	}

	if m.private && !m.sidebar {
		if name == keyEscape || name == keyLeft {
			m.sidebar = true
		}

		return true, nil
	}

	if !m.sidebar &&
		(m.screen == profilesPage || m.screen == doctorPage || m.screen == stageFormPage) {
		return true, m.stageKey(key)
	}

	return false, nil
}

func (m *model) inspectKey(name string) tea.Cmd {
	switch name {
	case "o":
		return m.openMount()
	case "t":
		return m.openTerminal()
	case "u":
		m.screen = confirmUnmount
	default:
		m.scroll(name)
	}

	return nil
}

func (m *model) leaveScreen() {
	switch m.screen {
	case pickDirectory:
		m.returnFromPicker()
	case review, preview:
		if m.page == profilesMenuIndex {
			m.screen = profilesPage
		} else {
			m.screen = editor
		}
	case inspect, confirmUnmount:
		m.screen = manage
	}

	m.status = ""
}
