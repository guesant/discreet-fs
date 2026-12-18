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

package fusefs

import (
	"context"
	"log/slog"
	"os"
	"sync"
	"sync/atomic"
	"time"

	"github.com/fsnotify/fsnotify"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const projectionPollInterval = 2 * time.Second

type liveProjection struct {
	identities  inodeIdentities
	config      mount.Config
	build       func(context.Context) (*projection.Node, error)
	refreshLock sync.Mutex
	root        atomic.Pointer[projection.Node]
	rootNode    *synthetic
	namespace   atomic.Uint64
	stale       atomic.Bool
}

func (p *liveProjection) find(path []string) *projection.Node {
	node := p.root.Load()

	for _, part := range path {
		node = node.Child(part)

		if node == nil || node.Source != "" {
			return nil
		}
	}

	return node
}

func (p *liveProjection) watch(
	ctx context.Context,
	watcher *fsnotify.Watcher,
	last os.FileInfo,
) {
	// Poll metadata as a fallback for filesystems that cannot deliver inotify
	// events, including changes from outside a guest's shared checkout.
	ticker := time.NewTicker(projectionPollInterval)
	defer ticker.Stop()
	var events <-chan fsnotify.Event
	var failures <-chan error

	if watcher != nil {
		events, failures = watcher.Events, watcher.Errors
	}

	for {
		select {
		case <-ctx.Done():
			return
		case event, open := <-events:
			if !open {
				events = nil
				continue
			}

			if event.Op&(fsnotify.Create|fsnotify.Remove|fsnotify.Rename) == 0 {
				continue
			}
		case err, open := <-failures:
			if !open {
				failures = nil
				continue
			}

			slog.DebugContext(
				ctx,
				"projection watcher reported an error",
				logErrorKey,
				err,
			)
		case <-ticker.C:
			if len(p.config.Sources) > 0 {
				p.refreshAfterChange(ctx)
				continue
			}

			if !p.sourceChanged(last) {
				continue
			}
		}

		last = p.refreshAfterChange(ctx)
	}
}

func (p *liveProjection) refreshAfterChange(ctx context.Context) os.FileInfo {
	var current os.FileInfo
	var err error

	if p.config.Source != "" {
		current, err = os.Stat(p.config.Source)
	}

	if err != nil {
		slog.DebugContext(
			ctx,
			"could not read projection source metadata",
			logErrorKey,
			err,
		)
	}

	if err := p.refresh(ctx); err != nil {
		slog.DebugContext(
			ctx,
			"could not refresh projection",
			logErrorKey,
			err,
		)
	}

	return current
}

func (p *liveProjection) refresh(ctx context.Context) error {
	p.refreshLock.Lock()
	defer p.refreshLock.Unlock()
	root, err := p.build(ctx)
	p.stale.Store(err != nil)

	if err != nil {
		return err
	}

	p.root.Store(root)
	p.rootNode.prune(root)
	return nil
}

func (p *liveProjection) sourceChanged(last os.FileInfo) bool {
	current, err := os.Stat(p.config.Source)

	if err != nil {
		p.stale.Store(true)
		return false
	}

	return last == nil || !os.SameFile(
		last,
		current,
	) || !last.ModTime().Equal(current.ModTime())
}
