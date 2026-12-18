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
	"errors"
	"io"
	"log"
	"log/slog"
	"os"
	"time"

	"github.com/fsnotify/fsnotify"
	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const (
	logErrorKey = "error"
)

type Session struct{}

func (Session) Serve(
	ctx context.Context,
	config mount.Config,
	build func(context.Context) (*projection.Node, error),
	ready func() error,
) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	options, combined := mountOptions(config)
	var watcher *fsnotify.Watcher
	var initial os.FileInfo

	if config.Source != "" {
		watcher = watchSource(
			ctx,
			config.Source,
		)

		if watcher != nil {
			defer closeWatcher(
				ctx,
				watcher,
			)
		}

		var err error
		initial, err = os.Stat(config.Source)

		if err != nil {
			slog.DebugContext(
				ctx,
				"could not read initial projection metadata",
				logErrorKey,
				err,
			)
		}
	}

	tree, err := build(ctx)

	if err != nil {
		return err
	}

	live := &liveProjection{config: config, build: build}
	root := &synthetic{projection: live, source: config.Source}
	live.rootNode = root
	live.root.Store(tree)
	watchCtx, cancel := context.WithCancel(context.WithoutCancel(ctx))
	defer cancel()
	go live.watch(
		watchCtx,
		watcher,
		initial,
	)
	lock, err := lockMountPoint(config.Target)

	if err != nil {
		return err
	}

	raw := &identifiedFS{
		RawFileSystem: fs.NewNodeFS(
			root,
			options,
		),
		identities: &live.identities,
		directIO:   combined,
	}
	server, err := fuse.NewServer(
		raw,
		config.Target,
		&options.MountOptions,
	)

	if err != nil {
		return errors.Join(
			err,
			lock.Close(),
		)
	}

	go server.Serve()
	err = errors.Join(
		server.WaitMount(),
		lock.Close(),
	)

	if err != nil {
		return errors.Join(
			err,
			server.Unmount(),
		)
	}

	return serveUntilUnmount(
		ctx,
		server,
		ready,
	)
}

func serveUntilUnmount(
	ctx context.Context,
	server *fuse.Server,
	ready func() error,
) error {
	stopped := make(chan struct{})
	go func() {
		server.Wait()
		close(stopped)
	}()

	if err := ready(); err != nil {
		return errors.Join(
			err,
			server.Unmount(),
		)
	}

	select {
	case <-stopped:
		return nil
	case <-ctx.Done():
	}

	for {
		if err := server.Unmount(); err == nil {
			<-stopped
			return nil
		}

		// A busy mount keeps serving until its users release open files.
		select {
		case <-stopped:
			return nil
		case <-time.After(time.Second):
		}
	}
}

func mountOptions(config mount.Config) (*fs.Options, bool) {
	zero := time.Duration(0)
	options := &fs.Options{
		MountOptions: fuse.MountOptions{
			DisableReadDirPlus: true,
			EnableLocks:        true,
			Name:               mount.FilesystemName,
			FsName:             mount.FilesystemName,
			Options:            []string{"default_permissions"},
			Logger: log.New(
				io.Discard,
				"",
				0,
			),
		},
		EntryTimeout:    &zero,
		AttrTimeout:     &zero,
		NegativeTimeout: &zero,
	}
	combined := config.Projection.Strategy == projection.Both

	if combined {
		options.ExtraCapabilities |= fuse.CAP_DIRECT_IO_ALLOW_MMAP
	}

	if config.ReadOnly {
		options.Options = append(
			options.Options,
			"ro",
		)
	}

	return options, combined
}

func watchSource(
	ctx context.Context,
	source string,
) *fsnotify.Watcher {
	watcher, err := fsnotify.NewWatcher()

	if err != nil {
		slog.DebugContext(
			ctx,
			"could not start projection watcher",
			logErrorKey,
			err,
		)
		return nil
	}

	if err := watcher.Add(source); err != nil {
		slog.DebugContext(
			ctx,
			"could not watch projection source",
			logErrorKey,
			err,
		)
		closeWatcher(
			ctx,
			watcher,
		)
		return nil
	}

	return watcher
}

func closeWatcher(
	ctx context.Context,
	watcher *fsnotify.Watcher,
) {
	if err := watcher.Close(); err != nil {
		slog.DebugContext(
			ctx,
			"could not close projection watcher",
			logErrorKey,
			err,
		)
	}
}
