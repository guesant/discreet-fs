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
	"path/filepath"
	"strconv"

	tea "charm.land/bubbletea/v2"

	"github.com/guesant/discreet-fs/src/internal/adapters/inbound/diagnostic"
	"github.com/guesant/discreet-fs/src/internal/adapters/outbound/desktop"
	mountcommand "github.com/guesant/discreet-fs/src/internal/application/commands/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const (
	renameProfileLabel = "Rename profile"
	virtualPathLabel   = "Translate to virtual"
	originalPathLabel  = "Translate to original"
	copyPathLabel      = "Copy virtual path"
)

func (m *model) openTerminal() tea.Cmd {
	m.busy = true
	target := m.selected.Target
	return func() tea.Msg {
		if err := desktop.OpenTerminal(
			m.ctx,
			m.services.Active,
			target,
		); err != nil {
			return stageResult{status: err.Error(), failed: true, err: err}
		}

		return stageResult{status: "Terminal opened."}
	}
}

func (m *model) confirmMountAll() tea.Cmd {
	names := append(
		[]string(nil),
		m.stage.names...,
	)
	m.stage.from = m.screen
	m.applyStage(
		stageResult{
			preview: fmt.Sprintf(
				"Start %d saved profiles in the background?",
				len(names),
			),
			pending: func() tea.Msg {
				var mounted, failed int
				var firstFailure string
				err := mountcommand.Batch(
					m.ctx,
					m.services.Start,
					m.services.Profiles,
					names,
					false,
					func(
						_ string,
						err error,
					) error {
						if err != nil {
							failed++

							if firstFailure == "" {
								entry := diagnostic.For(err)
								firstFailure = fmt.Sprintf(
									" [%s] %s",
									entry.Code,
									entry.Hint,
								)
							}
						} else {
							mounted++
						}

						return nil
					},
				)
				return stageResult{
					status: fmt.Sprintf(
						"Mounted %d, failed %d.%s",
						mounted,
						failed,
						firstFailure,
					),
					failed: failed != 0 || err != nil,
					err:    err,
				}
			},
		},
	)
	return nil
}

func (m *model) profilePaths(
	name,
	operation string,
	fields []string,
) tea.Msg {
	config, tree, failure := m.loadProfilePreview(name)

	if failure.err != nil {
		return failure
	}

	if operation == originalPathLabel {
		virtual, err := projection.RelativeVirtualPath(
			config.Target,
			fields[0],
		)

		if err != nil {
			return result{
				err:    err,
				status: "Enter a path within the profile mount point.",
			}
		}

		original, err := tree.Resolve(virtual)

		if err != nil {
			return result{
				err: err,
				status: "Enter a relative virtual path inside a projected " +
					"directory.",
			}
		}

		if config.Source != "" {
			original = filepath.Join(
				config.Source,
				original,
			)
		}

		return result{
			screen: preview,
			lines: []string{
				fmt.Sprintf(
					"%q",
					original,
				),
			},
		}
	}

	paths, err := tree.VirtualPaths(
		config.Source,
		expandHome(fields[0]),
	)

	if err != nil {
		return result{
			err:    err,
			status: "Enter an existing original path inside a projected directory.",
		}
	}

	for i, virtual := range paths {
		paths[i] = filepath.Join(
			config.Target,
			filepath.FromSlash(virtual),
		)
	}

	if operation == copyPathLabel {
		return m.copyTranslatedPath(
			paths,
			fields[1],
		)
	}

	for i, virtual := range paths {
		paths[i] = fmt.Sprintf(
			"%d  %q",
			i+1,
			virtual,
		)
	}

	return result{screen: preview, lines: paths}
}

func (m *model) copyTranslatedPath(
	paths []string,
	choice string,
) tea.Msg {
	var err error
	index := 1

	if choice != "" {
		index, err = strconv.Atoi(choice)
	} else if len(paths) != 1 {
		return result{
			err:    errors.New("multiple virtual paths"),
			status: "Press v to list virtual paths, then c with a 1-based index.",
		}
	}

	if err != nil || index < 1 || index > len(paths) {
		return result{
			err:    errors.New("invalid virtual path index"),
			status: "Choose a path by its position in the virtual paths list.",
		}
	}

	if err := desktop.CopyPath(
		m.ctx,
		paths[index-1],
	); err != nil {
		return result{err: err, status: err.Error()}
	}

	return stageResult{status: "Virtual path copied."}
}
