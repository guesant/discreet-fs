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
	"math/bits"
	"sync"
	"syscall"

	"github.com/hanwen/go-fuse/v2/fs"
	"github.com/hanwen/go-fuse/v2/fuse"
)

const deviceIdentityRotation = 32

// Go-FUSE uses StableAttr.Ino to deduplicate internal nodes. Loopback nodes
// must keep that identity local to their projection, but applications need
// stat to identify the same backing file through every projection.
type inodeIdentities struct {
	visible sync.Map
}

func (i *inodeIdentities) remember(
	internal uint64,
	stat *syscall.Stat_t,
) {
	number := bits.RotateLeft64(
		stat.Dev,
		deviceIdentityRotation,
	) ^ stat.Ino
	i.visible.Store(
		internal,
		number,
	)
}

func (i *inodeIdentities) translate(number *uint64) {
	if visible, ok := i.visible.Load(*number); ok {
		if value, ok := visible.(uint64); ok {
			*number = value
		}
	}
}

type identifiedFS struct {
	fuse.RawFileSystem
	identities *inodeIdentities
	directIO   bool
}

func (fs *identifiedFS) Lookup(
	cancel <-chan struct{},
	header *fuse.InHeader,
	name string,
	out *fuse.EntryOut,
) fuse.Status {
	status := fs.RawFileSystem.Lookup(
		cancel,
		header,
		name,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) GetAttr(
	cancel <-chan struct{},
	input *fuse.GetAttrIn,
	out *fuse.AttrOut,
) fuse.Status {
	status := fs.RawFileSystem.GetAttr(
		cancel,
		input,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) SetAttr(
	cancel <-chan struct{},
	input *fuse.SetAttrIn,
	out *fuse.AttrOut,
) fuse.Status {
	status := fs.RawFileSystem.SetAttr(
		cancel,
		input,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) Statx(
	cancel <-chan struct{},
	input *fuse.StatxIn,
	out *fuse.StatxOut,
) fuse.Status {
	status := fs.RawFileSystem.Statx(
		cancel,
		input,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) Mknod(
	cancel <-chan struct{},
	input *fuse.MknodIn,
	name string,
	out *fuse.EntryOut,
) fuse.Status {
	status := fs.RawFileSystem.Mknod(
		cancel,
		input,
		name,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) Mkdir(
	cancel <-chan struct{},
	input *fuse.MkdirIn,
	name string,
	out *fuse.EntryOut,
) fuse.Status {
	status := fs.RawFileSystem.Mkdir(
		cancel,
		input,
		name,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) Link(
	cancel <-chan struct{},
	input *fuse.LinkIn,
	name string,
	out *fuse.EntryOut,
) fuse.Status {
	status := fs.RawFileSystem.Link(
		cancel,
		input,
		name,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) Symlink(
	cancel <-chan struct{},
	header *fuse.InHeader,
	target,
	name string,
	out *fuse.EntryOut,
) fuse.Status {
	status := fs.RawFileSystem.Symlink(
		cancel,
		header,
		target,
		name,
		out,
	)
	fs.identities.translate(&out.Ino)
	return status
}

func (fs *identifiedFS) Create(
	cancel <-chan struct{},
	input *fuse.CreateIn,
	name string,
	out *fuse.CreateOut,
) fuse.Status {
	status := fs.RawFileSystem.Create(
		cancel,
		input,
		name,
		out,
	)
	fs.identities.translate(&out.Ino)
	fs.coherentOpen(
		status,
		&out.OpenOut,
	)
	return status
}

func (fs *identifiedFS) Tmpfile(
	cancel <-chan struct{},
	input *fuse.CreateIn,
	out *fuse.CreateOut,
) fuse.Status {
	status := fs.RawFileSystem.Tmpfile(
		cancel,
		input,
		out,
	)
	fs.identities.translate(&out.Ino)
	fs.coherentOpen(
		status,
		&out.OpenOut,
	)
	return status
}

type identifiedLoopback struct {
	*fs.LoopbackNode
	identities *inodeIdentities
}

func (n *identifiedLoopback) WrapChild(
	_ context.Context,
	child fs.InodeEmbedder,
) fs.InodeEmbedder {
	if loopback, ok := child.(*fs.LoopbackNode); ok {
		return &identifiedLoopback{LoopbackNode: loopback, identities: n.identities}
	}

	return child
}

func (n *identifiedLoopback) OnAdd(context.Context) {
	if n.RootData.RootNode == n {
		// The synthetic parent registers the alias root using its backing stat.
		return
	}

	internal := n.StableAttr().Ino
	// Go-FUSE XORs the rotated root device into each loopback identity.
	// Remove that alias-specific mask to recover the public inode number.
	visible := internal ^ bits.RotateLeft64(
		n.RootData.Dev,
		deviceIdentityRotation,
	)
	n.identities.visible.Store(
		internal,
		visible,
	)
}

func (fs *identifiedFS) Open(
	cancel <-chan struct{},
	input *fuse.OpenIn,
	out *fuse.OpenOut,
) fuse.Status {
	status := fs.RawFileSystem.Open(
		cancel,
		input,
		out,
	)
	fs.coherentOpen(
		status,
		out,
	)
	return status
}

func (fs *identifiedFS) coherentOpen(
	status fuse.Status,
	out *fuse.OpenOut,
) {
	// Independent kernel page caches for the aliases can otherwise show stale
	// data while a file remains open through both projections.
	if fs.directIO && status == fuse.OK && out.OpenFlags&fuse.FOPEN_PASSTHROUGH == 0 {
		out.OpenFlags |= fuse.FOPEN_DIRECT_IO
	}
}
