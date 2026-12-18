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

package config

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

const (
	profileDirectoryMode = 0o700
	maxProfileBytes      = 64 * 1024
)

type Profiles struct{}

func profileDirectory() (string, error) {
	dirs, err := Resolve()

	if err != nil {
		return "", err
	}

	return filepath.Join(
		dirs.Config,
		"profiles",
	), nil
}

func lockProfiles(ctx context.Context) (func() error, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	dir, err := profileDirectory()

	if err != nil {
		return nil, err
	}

	if err := os.MkdirAll(
		dir,
		profileDirectoryMode,
	); err != nil {
		return nil, err
	}

	root, err := os.OpenRoot(dir)

	if err != nil {
		return nil, err
	}

	file, err := root.OpenFile(
		".lock",
		os.O_CREATE|os.O_RDWR,
		profileFileMode,
	)

	if err != nil {
		return nil, errors.Join(
			err,
			root.Close(),
		)
	}

	if err := root.Close(); err != nil {
		return nil, errors.Join(
			err,
			file.Close(),
		)
	}

	if err := lockProfileFile(file); err != nil {
		return nil, errors.Join(
			err,
			file.Close(),
		)
	}

	return file.Close, nil
}

func profilePath(name string) (string, error) {
	if err := mount.ValidateProfileName(name); err != nil {
		return "", err
	}

	dir, err := profileDirectory()

	if err != nil {
		return "", err
	}

	return filepath.Join(
		dir,
		name+".json",
	), nil
}

func (Profiles) Save(
	ctx context.Context,
	profile mount.Profile,
) error {
	return Profiles{}.save(
		ctx,
		profile,
		false,
	)
}

func (Profiles) Create(
	ctx context.Context,
	profile mount.Profile,
) error {
	return Profiles{}.save(
		ctx,
		profile,
		true,
	)
}

func (p Profiles) save(
	ctx context.Context,
	profile mount.Profile,
	exclusive bool,
) (result error) {
	unlock, err := lockProfiles(ctx)

	if err != nil {
		return err
	}

	defer func() {
		result = errors.Join(
			result,
			unlock(),
		)
	}()
	return p.write(
		ctx,
		profile,
		exclusive,
	)
}

func (p Profiles) Rename(
	ctx context.Context,
	from,
	to string,
) (result error) {
	oldPath, err := profilePath(from)

	if err != nil {
		return err
	}

	newPath, err := profilePath(to)

	if err != nil {
		return err
	}

	unlock, err := lockProfiles(ctx)

	if err != nil {
		return err
	}

	defer func() {
		result = errors.Join(
			result,
			unlock(),
		)
	}()

	profile, err := p.Get(
		ctx,
		from,
	)

	if err != nil {
		return err
	}

	profile.Name = to

	if err := p.write(
		ctx,
		profile,
		true,
	); err != nil {
		return err
	}

	if err := os.Remove(oldPath); err != nil {
		return errors.Join(
			err,
			os.Remove(newPath),
		)
	}

	return nil
}

func (Profiles) write(
	ctx context.Context,
	profile mount.Profile,
	exclusive bool,
) (result error) {
	if err := ctx.Err(); err != nil {
		return err
	}

	path, err := profilePath(profile.Name)

	if err != nil {
		return err
	}

	dir := filepath.Dir(path)

	if err := os.MkdirAll(
		dir,
		profileDirectoryMode,
	); err != nil {
		return err
	}

	file, err := os.CreateTemp(
		dir,
		".profile-*",
	)

	if err != nil {
		return err
	}

	defer func() {
		if err := os.Remove(file.Name()); err != nil && !errors.Is(
			err,
			os.ErrNotExist,
		) {
			result = errors.Join(
				result,
				err,
			)
		}
	}()
	fileOpen := true
	defer func() {
		if fileOpen {
			result = errors.Join(
				result,
				file.Close(),
			)
		}
	}()

	if err := json.NewEncoder(file).Encode(profile); err != nil {
		return err
	}

	if err := file.Sync(); err != nil {
		return err
	}

	fileOpen = false

	if err := file.Close(); err != nil {
		return err
	}

	if exclusive {
		return os.Link(
			file.Name(),
			path,
		)
	}

	return os.Rename(
		file.Name(),
		path,
	)
}

func (Profiles) Get(
	ctx context.Context,
	name string,
) (_ mount.Profile, result error) {
	if err := ctx.Err(); err != nil {
		return mount.Profile{}, err
	}

	path, err := profilePath(name)

	if err != nil {
		return mount.Profile{}, err
	}

	directory, err := os.OpenRoot(filepath.Dir(path))

	if err != nil {
		return mount.Profile{}, err
	}

	defer func() {
		result = errors.Join(
			result,
			directory.Close(),
		)
	}()
	file, err := directory.Open(filepath.Base(path))

	if err != nil {
		return mount.Profile{}, err
	}

	defer func() {
		result = errors.Join(
			result,
			file.Close(),
		)
	}()
	var profile mount.Profile

	if err := json.NewDecoder(
		io.LimitReader(
			file,
			maxProfileBytes,
		),
	).Decode(&profile); err != nil {
		return mount.Profile{}, err
	}

	if profile.Name != name {
		return mount.Profile{}, errors.New("profile name does not match its file")
	}

	return profile, nil
}

func (Profiles) Delete(
	ctx context.Context,
	name string,
) (result error) {
	if err := ctx.Err(); err != nil {
		return err
	}

	path, err := profilePath(name)

	if err != nil {
		return err
	}

	unlock, err := lockProfiles(ctx)

	if err != nil {
		return err
	}

	defer func() {
		result = errors.Join(
			result,
			unlock(),
		)
	}()
	return os.Remove(path)
}

func (Profiles) List(ctx context.Context) ([]string, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	dir, err := profileDirectory()

	if err != nil {
		return nil, err
	}

	entries, err := os.ReadDir(dir)

	if err != nil && !errors.Is(
		err,
		os.ErrNotExist,
	) {
		return nil, err
	}

	names := make(
		[]string,
		0,
		len(entries),
	)

	for _, entry := range entries {
		name, ok := strings.CutSuffix(
			entry.Name(),
			".json",
		)

		if ok && entry.Type().IsRegular() && mount.ValidateProfileName(name) == nil {
			names = append(
				names,
				name,
			)
		}
	}

	return names, nil
}

const profileFileMode = 0o600
