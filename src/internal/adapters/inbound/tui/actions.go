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
	"io"
	"os"
	"os/signal"
	"strconv"
	"strings"
	"syscall"

	tea "charm.land/bubbletea/v2"

	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/filesystem"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const (
	profileReadFailure       = "Could not read profile."
	profileProjectionFailure = "Could not build profile projection."
)

func (m *model) loadPreview(
	source string,
	options projection.Options,
) tea.Cmd {
	m.busy = true
	return func() tea.Msg {
		tree, err := m.services.Preview.Preview(
			m.ctx,
			source,
			options,
		)

		if err != nil {
			return result{err: err, status: "Could not build projection."}
		}

		return previewResult(tree)
	}
}

func previewResult(tree *projection.Node) result {
	lines := flatten(
		tree,
		"",
	)

	if len(lines) == 0 {
		lines = []string{emptyProjection}
	}

	return result{screen: preview, lines: lines}
}

func (m *model) previewProfile(name string) tea.Cmd {
	m.busy = true
	return func() tea.Msg {
		_, tree, failure := m.loadProfilePreview(name)

		if failure.err != nil {
			return failure
		}

		return previewResult(tree)
	}
}

func (m *model) reviewProfile(
	name string,
	mode mount.Mode,
) result {
	safe, temporary := mode == "safe", mode == "temporary"

	if safe || temporary {
		mode = mount.Foreground
	}

	if mode != mount.Foreground && mode != mount.Background {
		return result{
			err:    errors.New("invalid execution mode"),
			status: "Enter foreground, background, safe, or temporary.",
		}
	}

	saved, err := m.services.Profiles.Get(
		m.ctx,
		name,
	)

	if err != nil {
		return result{err: err, status: profileReadFailure}
	}

	saved.Config.Mode = mode
	saved.Config.ReadOnly = saved.Config.ReadOnly || safe || temporary

	if temporary {
		saved.Config.Target = ""
		return result{screen: review, config: &saved.Config, temporary: true}
	}

	validated, err := m.services.Validate.Validate(
		m.ctx,
		saved.Config,
	)

	if err != nil {
		return result{
			err:    err,
			status: "Could not validate profile. " + mount.Recovery(err),
		}
	}

	return result{screen: review, config: &validated}
}

func flatten(
	tree *projection.Node,
	indent string,
) []string {
	lines := make(
		[]string,
		0,
		len(tree.Children),
	)

	for index, child := range tree.Children {
		branch, continuation := "├─ ", "│  "

		if index == len(tree.Children)-1 {
			branch, continuation = "└─ ", "   "
		}

		lines = append(
			lines,
			indent+branch+strconv.Quote(child.Name)+"/",
		)
		lines = append(
			lines,
			flatten(
				child,
				indent+continuation,
			)...,
		)
	}

	return lines
}

func describe(config mount.Config) string {
	access := readWriteLabel

	if config.ReadOnly {
		access = readOnlyLabel
	}

	var sources strings.Builder

	if config.Source != "" {
		fmt.Fprintf(
			&sources,
			"Source: %q\n",
			config.Source,
		)
	}

	for _, source := range config.Sources {
		fmt.Fprintf(
			&sources,
			"Source (%s): %q\n",
			source.Selector,
			source.Path,
		)
	}

	text := sources.String() + fmt.Sprintf(
		"Mount point: %q\nStrategy: %s\nExecution: %s\nAccess: %s",
		config.Target,
		config.Projection.Strategy,
		config.Mode,
		access,
	)

	if config.Projection.Strategy == projection.Both {
		text += fmt.Sprintf(
			"\nCompact: %q\nExpanded: %q",
			config.Projection.CompactName,
			config.Projection.ExpandedName,
		)
	}

	return text
}

func (m *model) reviewDescription() string {
	config := m.config

	if m.temporary {
		config.Target = "(created for this session)"
	}

	return describe(config)
}

func (m *model) startMount() tea.Cmd {
	m.busy = true
	config, temporary := m.config, m.temporary
	serve := func(
		config mount.Config,
		out io.Writer,
	) error {
		ctx, stop := signal.NotifyContext(
			m.ctx,
			os.Interrupt,
			syscall.SIGTERM,
		)
		defer stop()
		return m.services.Start.Start(
			ctx,
			config,
			func() error {
				if out != nil {
					if temporary {
						if _, err := fmt.Fprintf(
							out,
							"Mount point %q\n",
							config.Target,
						); err != nil {
							return err
						}
					}

					_, err := fmt.Fprintln(
						out,
						"Mount ready. Press Ctrl+C to unmount.",
					)
					return err
				}

				return nil
			},
		)
	}
	execute := func(out io.Writer) error {
		if !temporary {
			return serve(
				config,
				out,
			)
		}

		return filesystem.WithTemporaryMountPoint(
			config.Source,
			func(target string) error {
				config.Target = target
				return serve(
					config,
					out,
				)
			},
		)
	}
	finished := func(err error) tea.Msg {
		if err != nil {
			return result{
				err:    err,
				status: "Could not mount projection. " + mount.Recovery(err),
			}
		}

		status := "Mount ready."

		if config.Mode == mount.Foreground {
			status = "Foreground mount stopped."
		}

		return result{screen: editor, status: status}
	}

	if config.Mode == mount.Foreground {
		return tea.Exec(
			&foreground{execute: execute},
			finished,
		)
	}

	return func() tea.Msg { return finished(execute(nil)) }
}

type foreground struct {
	execute func(io.Writer) error
	output  io.Writer
}

func (f *foreground) Run() error              { return f.execute(f.output) }
func (*foreground) SetStdin(io.Reader)        {}
func (f *foreground) SetStdout(out io.Writer) { f.output = out }
func (*foreground) SetStderr(io.Writer)       {}

type mountListResult struct {
	visit  uint64
	mounts []mount.Active
	err    error
}

func (m *model) refresh() tea.Cmd {
	if m.loadingMounts {
		return nil
	}

	m.loadingMounts = true
	visit := m.visit
	return func() tea.Msg {
		active, err := m.services.Active.List(m.ctx)
		return mountListResult{visit: visit, mounts: active, err: err}
	}
}

func (m *model) applyMountList(message mountListResult) {
	if message.visit != m.visit || m.page != manageMenuIndex {
		return
	}

	m.loadingMounts = false

	if message.err != nil {
		m.status, m.statusError = "Could not list mounts.", true
		return
	}

	var target string

	if len(m.mounts) > 0 {
		target = m.mounts[m.cursor].Target
	}

	m.mounts = message.mounts
	m.cursor = min(
		m.cursor,
		max(
			0,
			len(m.mounts)-1,
		),
	)

	for index, item := range m.mounts {
		if item.Target == target {
			m.cursor = index
			break
		}
	}

	m.status, m.statusError = "", false
}

func (m *model) unmount() tea.Cmd {
	m.busy = true
	target := m.selected.Target
	return func() tea.Msg {
		if err := m.services.Stop.Unmount(
			m.ctx,
			target,
		); err != nil {
			return result{
				err:    err,
				status: "Could not unmount projection. " + mount.Recovery(err),
			}
		}

		active, err := m.services.Active.List(m.ctx)

		if err != nil {
			return result{err: err, status: "Unmounted. Could not refresh mount list."}
		}

		return result{screen: manage, mounts: active, status: "Unmounted."}
	}
}

func (m *model) manageKey(key string) tea.Cmd {
	switch key {
	case "up", "k":
		m.cursor = max(
			0,
			m.cursor-1,
		)
	case keyDown, "j":
		m.cursor = max(
			0,
			min(
				len(m.mounts)-1,
				m.cursor+1,
			),
		)
	case "r":
		return m.refresh()
	case keyEnter, "u", "l", "o", "d", "t":
		if !m.loadingMounts && len(m.mounts) > 0 {
			m.selected = m.mounts[m.cursor]

			switch key {
			case "o":
				return m.openMount()
			case "t":
				return m.openTerminal()
			case "d":
				m.screen = doctorPage
				return m.runDoctor(m.selected.Target)
			case "u":
				m.screen = confirmUnmount
			case "l":
				return m.reload()
			case keyEnter:
				return m.inspect()
			}
		}
	}

	return nil
}

func (m *model) inspect() tea.Cmd {
	m.busy = true
	target := m.selected.Target
	active := m.mounts
	return func() tea.Msg {
		selected, err := m.services.Active.Inspect(
			m.ctx,
			target,
		)

		if err != nil {
			return result{
				err:    err,
				status: "Could not inspect mount. " + mount.Recovery(err),
			}
		}

		return result{screen: inspect, mounts: active, selected: &selected}
	}
}

func (m *model) reload() tea.Cmd {
	m.busy = true
	target := m.selected.Target
	active := m.mounts
	return func() tea.Msg {
		if err := m.services.Reload.Reload(
			m.ctx,
			target,
		); err != nil {
			return result{err: err, status: "Could not refresh projection."}
		}

		return result{screen: manage, mounts: active, status: "Projection refreshed."}
	}
}

func (m *model) loadProfilePreview(name string) (mount.Config, *projection.Node, result) {
	saved, err := m.services.Profiles.Get(
		m.ctx,
		name,
	)

	if err != nil {
		return mount.Config{}, nil, result{err: err, status: profileReadFailure}
	}

	tree, err := m.services.Preview.PreviewConfig(
		m.ctx,
		saved.Config,
	)

	if err != nil {
		return mount.Config{}, nil, result{err: err, status: profileProjectionFailure}
	}

	return saved.Config, tree, result{}
}
