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
	"math"
	"path/filepath"
	"slices"
	"sync"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"

	"github.com/guesant/discreet-fs/src/internal/domain/projection"
)

const (
	syntheticDirectoryMode = syscall.S_IFDIR | 0o555
	directoryBaseLinks     = 2
)

func directoryLinks(children []*projection.Node) uint32 {
	links := uint64(len(children)) + directoryBaseLinks

	if links > math.MaxUint32 {
		return math.MaxUint32
	}

	return uint32(links)
}

type cachedNode struct {
	inode  *fs.Inode
	source string
	dev    uint64
	ino    uint64
}

type synthetic struct {
	fs.Inode
	projection *liveProjection
	path       []string
	source     string

	mu    sync.Mutex
	nodes map[string]cachedNode
}

func (n *synthetic) Getattr(
	_ context.Context,
	_ fs.FileHandle,
	out *fuse.AttrOut,
) syscall.Errno {
	node := n.projection.find(n.path)

	if node == nil {
		return syscall.ENOENT
	}

	out.Mode = syntheticDirectoryMode
	out.Nlink = directoryLinks(node.Children)
	return 0
}

func (n *synthetic) Readdir(context.Context) (fs.DirStream, syscall.Errno) {
	node := n.projection.find(n.path)

	if node == nil {
		return nil, syscall.ENOENT
	}

	entries := make(
		[]fuse.DirEntry,
		0,
		len(node.Children),
	)

	for _, child := range node.Children {
		entries = append(
			entries,
			fuse.DirEntry{Name: child.Name, Mode: syscall.S_IFDIR},
		)
	}

	return fs.NewListDirStream(entries), 0
}

func (n *synthetic) Lookup(
	ctx context.Context,
	name string,
	out *fuse.EntryOut,
) (*fs.Inode, syscall.Errno) {
	n.mu.Lock()
	defer n.mu.Unlock()
	tree := n.projection.find(n.path)

	if tree == nil {
		return nil, syscall.ENOENT
	}

	child := tree.Child(name)

	if child == nil {
		return nil, syscall.ENOENT
	}

	if n.nodes == nil {
		n.nodes = make(map[string]cachedNode)
	}

	cached := n.nodes[name]

	if child.Source == "" {
		out.Mode = syntheticDirectoryMode
		out.Nlink = directoryLinks(child.Children)

		if cached.inode == nil || cached.source != "" {
			if cached.inode != nil {
				cached.inode.ForgetPersistent()
			}

			node := &synthetic{
				projection: n.projection,
				path: append(
					slices.Clone(n.path),
					name,
				),
				source: n.source,
			}
			cached = cachedNode{
				inode: n.NewPersistentInode(
					ctx,
					node,
					fs.StableAttr{Mode: syscall.S_IFDIR},
				),
			}
			n.nodes[name] = cached
		}

		return cached.inode, 0
	}

	source := child.RealPath

	if source == "" {
		source = filepath.Join(
			n.source,
			child.Source,
		)
	}

	var stat syscall.Stat_t

	if err := syscall.Lstat(
		source,
		&stat,
	); err != nil {
		return nil, fs.ToErrno(err)
	}

	if stat.Mode&syscall.S_IFMT != syscall.S_IFDIR {
		return nil, syscall.ENOENT
	}

	out.FromStat(&stat)

	if cached.inode == nil || cached.source != child.Source || cached.dev != stat.Dev ||
		cached.ino != stat.Ino {
		if cached.inode != nil {
			cached.inode.ForgetPersistent()
		}

		// Distinct projection aliases need distinct Go-FUSE inode identities so
		// their loopback descendants always resolve relative to the correct alias.
		backing := &fs.LoopbackRoot{
			Path: source,
			Dev:  stat.Dev ^ n.projection.namespace.Add(1),
		}
		loopback := &identifiedLoopback{
			LoopbackNode: &fs.LoopbackNode{RootData: backing},
			identities:   &n.projection.identities,
		}
		backing.RootNode = loopback
		cached = cachedNode{
			inode: n.NewPersistentInode(
				ctx,
				loopback,
				fs.StableAttr{Mode: syscall.S_IFDIR},
			),
			source: child.Source,
			dev:    stat.Dev,
			ino:    stat.Ino,
		}
		n.nodes[name] = cached
	}

	n.projection.identities.remember(
		cached.inode.StableAttr().Ino,
		&stat,
	)
	return cached.inode, 0
}

func (*synthetic) Rmdir(
	context.Context,
	string,
) syscall.Errno {
	return syscall.EROFS
}

func (*synthetic) Unlink(
	context.Context,
	string,
) syscall.Errno {
	return syscall.EROFS
}

func (*synthetic) Rename(
	context.Context,
	string,
	fs.InodeEmbedder,
	string,
	uint32,
) syscall.Errno {
	return syscall.EROFS
}

func (n *synthetic) prune(tree *projection.Node) {
	n.mu.Lock()
	defer n.mu.Unlock()

	for name, cached := range n.nodes {
		var next *projection.Node

		if tree != nil {
			next = tree.Child(name)
		}

		if next == nil || next.Source != cached.source {
			if child, ok := cached.inode.Operations().(*synthetic); ok {
				child.prune(nil)
			}

			cached.inode.ForgetPersistent()
			delete(
				n.nodes,
				name,
			)
		} else if next.Source == "" {
			if child, ok := cached.inode.Operations().(*synthetic); ok {
				child.prune(next)
			}
		}
	}
}

func (n *synthetic) Statfs(
	_ context.Context,
	out *fuse.StatfsOut,
) syscall.Errno {
	source := n.source

	if source == "" {
		source = filepath.Dir(n.projection.config.Target)
	}

	var stat syscall.Statfs_t

	if err := syscall.Statfs(
		source,
		&stat,
	); err != nil {
		return fs.ToErrno(err)
	}

	out.FromStatfsT(&stat)
	return 0
}
