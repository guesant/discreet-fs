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

package profile

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"io"
	"os"
	"path/filepath"

	"github.com/guesant/discreet-fs/src/internal/application/ports/inbound"
	"github.com/guesant/discreet-fs/src/internal/domain/mount"
)

type TransferError string

func (err TransferError) Error() string { return string(err) }

const (
	Redacted         = "[redacted]"
	maxTransferBytes = 64 << 10
)

func HideConfig(config mount.Config) mount.Config {
	if config.Source != "" {
		config.Source = Redacted
	}

	config.Target = Redacted

	if len(config.Sources) != 0 {
		sources := make(
			[]mount.Source,
			len(config.Sources),
		)

		for i, source := range config.Sources {
			sources[i] = mount.Source{
				Path:     Redacted,
				Selector: source.Selector,
				Optional: source.Optional,
			}

			if source.Pattern != "" {
				sources[i].Pattern = Redacted
			}

			if len(source.Include) != 0 {
				sources[i].Include = []string{Redacted}
			}

			if len(source.Exclude) != 0 {
				sources[i].Exclude = []string{Redacted}
			}

			if len(source.Aliases) != 0 {
				sources[i].Aliases = map[string]string{Redacted: Redacted}
			}
		}

		config.Sources = sources
	}

	if config.Projection.CompactName != "" {
		config.Projection.CompactName = Redacted
	}

	if config.Projection.ExpandedName != "" {
		config.Projection.ExpandedName = Redacted
	}

	return config
}

type Transfer struct {
	Commands inbound.ProfileCommands
	Queries  inbound.ProfileQueries
}

func (t Transfer) Duplicate(
	ctx context.Context,
	from,
	to string,
) error {
	profile, err := t.Queries.Get(
		ctx,
		from,
	)

	if err != nil {
		return err
	}

	profile.Name = to
	return t.Commands.Create(
		ctx,
		profile,
	)
}

func (t Transfer) Import(
	ctx context.Context,
	input io.Reader,
	name,
	source,
	target string,
) error {
	data, err := io.ReadAll(
		io.LimitReader(
			input,
			maxTransferBytes+1,
		),
	)

	if err != nil || len(data) > maxTransferBytes {
		return TransferError("read one profile JSON file of at most 64 KiB")
	}

	var profile mount.Profile

	if err := json.Unmarshal(
		data,
		&profile,
	); err != nil {
		return TransferError("provide a valid profile JSON object")
	}

	if profile.Name == Redacted || profile.Config.Source == Redacted ||
		profile.Config.Target == Redacted {
		return TransferError("use an export with real paths to import the profile")
	}

	if err := mount.ValidateProfileName(profile.Name); err != nil {
		return err
	}

	if len(profile.Config.Sources) != 0 && source != "" {
		return TransferError("source override requires a single legacy source")
	}

	if (len(profile.Config.Sources) == 0 &&
		source == "" && !filepath.IsAbs(profile.Config.Source)) ||
		(target == "" && !filepath.IsAbs(profile.Config.Target)) {
		return TransferError("provide a profile with absolute source and target paths")
	}

	if name != "" {
		profile.Name = name
	}

	if source != "" {
		profile.Config.Source = source
	}

	if target != "" {
		profile.Config.Target = target
	}

	return t.Commands.Create(
		ctx,
		profile,
	)
}

func (t Transfer) ImportFile(
	ctx context.Context,
	path,
	name,
	source,
	target string,
) (result error) {
	// #nosec G304 -- The user selects the import file.
	file, err := os.Open(path)

	if err != nil {
		return err
	}

	defer func() {
		result = errors.Join(
			result,
			file.Close(),
		)
	}()
	return t.Import(
		ctx,
		file,
		name,
		source,
		target,
	)
}

func (t Transfer) Export(
	ctx context.Context,
	name,
	path string,
	output io.Writer,
	redact bool,
) (result error) {
	profile, err := t.Queries.Get(
		ctx,
		name,
	)

	if err != nil {
		return err
	}

	if redact {
		profile.Name = Redacted
		profile.Config = HideConfig(profile.Config)
	}

	var data bytes.Buffer
	encoder := json.NewEncoder(&data)
	encoder.SetIndent(
		"",
		"  ",
	)

	if err := encoder.Encode(profile); err != nil {
		return err
	}

	if path == "" {
		_, err := data.WriteTo(output)
		return err
	}

	file, err := os.CreateTemp(
		filepath.Dir(path),
		".discreetfs-export-*",
	)

	if err != nil {
		return err
	}

	defer func() {
		result = errors.Join(
			result,
			os.Remove(file.Name()),
		)
	}()
	_, err = data.WriteTo(file)

	if err = errors.Join(
		err,
		file.Close(),
	); err != nil {
		return err
	}

	return os.Link(
		file.Name(),
		path,
	)
}
