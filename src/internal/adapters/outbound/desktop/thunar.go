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

package desktop

import (
	"bytes"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

const (
	thunarID      = "io.github.guesant.discreetfs.mount"
	thunarOverlay = "<!-- Thunar configuration copied by DiscreetFS -->\n"
	thunarEmpty   = "<?xml version=\"1.0\"?>\n<!-- Managed by DiscreetFS " +
		"-->\n<actions></actions>\n"
)

type thunarCustomAction struct {
	XMLName     xml.Name  `xml:"action"`
	ID          string    `xml:"unique-id"`
	Name        string    `xml:"name"`
	Command     string    `xml:"command"`
	Patterns    string    `xml:"patterns"`
	Range       string    `xml:"range"`
	Directories *struct{} `xml:"directories"`
}

func thunarAction(binary string) string {
	action := thunarCustomAction{
		ID:   thunarID,
		Name: mountWithDiscreetfsText,
		Command: shellArg(
			strings.ReplaceAll(
				binary,
				"%",
				"%%",
			),
		) + " desktop folder -- %f",
		Patterns:    "*",
		Range:       "1",
		Directories: &struct{}{},
	}
	// All fields are strings or empty XML elements.
	//nolint:errcheck // Fixed XML fields are supported by encoding/xml.
	data, _ := xml.MarshalIndent(
		action,
		"  ",
		"  ",
	)
	return string(data)
}

type thunarLocation struct {
	start  int
	end    int
	insert int
}

func locateThunar(data []byte) (thunarLocation, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	var location thunarLocation
	depth := 0
	root := false

	for {
		start := int(decoder.InputOffset())
		token, err := decoder.Token()

		if errors.Is(
			err,
			io.EOF,
		) {
			break
		}

		if err != nil {
			return location, err
		}

		switch token := token.(type) {
		case xml.StartElement:
			depth, err = readThunarStart(
				decoder,
				token,
				&location,
				start,
				depth,
				&root,
			)

			if err != nil {
				return location, err
			}
		case xml.EndElement:
			depth--

			if depth == 0 {
				location.insert = start
			}
		}
	}

	return location, validateThunarClosing(
		data,
		location.insert,
	)
}

func editThunar(
	action,
	path,
	body string,
	apply bool,
) (string, error) {
	current, mode, err := readThunar(path)
	missing := errors.Is(
		err,
		os.ErrNotExist,
	)

	if missing {
		current, err = thunarDefaults()
	}

	if err != nil {
		return "", err
	}

	location, err := locateThunar(current)

	if err != nil {
		return "", err
	}

	found := !missing && location.end != 0
	expected := strings.TrimSpace(body)

	if location.end != 0 && string(current[location.start:location.end]) != expected {
		return "", errors.New(
			"review the existing action in Thunar's custom actions editor",
		)
	}

	switch action {
	case statusAction:
		if found {
			return "Installed: " + path, nil
		}

		return noUserActionInstalledText, nil
	case installAction:
		if found {
			return "Installed: " + path, nil
		}

		if location.end != 0 {
			return "", errors.New(
				"a system Thunar action already uses the DiscreetFS identifier",
			)
		}

		if !apply {
			return fmt.Sprintf(
				"Add to %s:\n\n%s",
				path,
				body,
			), nil
		}

		return installThunarAction(
			path,
			body,
			current,
			mode,
			missing,
			location.insert,
		)
	case removeAction:
		if !found {
			return "No user action installed.", nil
		}

		if !apply {
			return fmt.Sprintf(
				"Remove from %s:\n\n%s",
				path,
				expected,
			), nil
		}

		return removeThunarAction(
			path,
			current,
			mode,
			location,
		)
	}

	return "", errors.New("unknown Thunar operation")
}

func unchangedThunarOverlay(data string) bool {
	if !strings.Contains(
		data,
		thunarOverlay,
	) {
		return false
	}

	defaults, err := thunarDefaults()

	if err != nil {
		return false
	}

	if strings.HasPrefix(
		data,
		"<?xml",
	) {
		data = strings.Replace(
			data,
			"\n"+thunarOverlay,
			"",
			1,
		)
	} else {
		data = strings.TrimPrefix(
			data,
			thunarOverlay,
		)
	}

	return data == string(defaults)
}

func readThunar(path string) ([]byte, os.FileMode, error) {
	// #nosec G703 -- The path comes from the local XDG configuration directories.
	info, err := os.Lstat(path)

	if err != nil {
		return nil, desktopEntryMode, err
	}

	if !info.Mode().IsRegular() || info.Size() > 1<<20 {
		return nil, 0, errors.New("expected a regular Thunar configuration file")
	}

	// #nosec G304 G703 -- The local XDG path is checked above.
	data, err := os.ReadFile(path)
	return data, info.Mode().Perm(), err
}

func thunarDefaults() ([]byte, error) {
	dirs := os.Getenv("XDG_CONFIG_DIRS")

	if dirs == "" {
		dirs = "/etc/xdg"
	}

	for _, dir := range filepath.SplitList(dirs) {
		if !filepath.IsAbs(dir) {
			continue
		}

		data, _, err := readThunar(
			filepath.Join(
				dir,
				thunarText,
				ucaXMLText,
			),
		)

		if !errors.Is(
			err,
			os.ErrNotExist,
		) {
			return data, err
		}
	}

	return []byte(thunarEmpty), nil
}

func writeThunar(
	path string,
	previous []byte,
	body string,
	mode os.FileMode,
	missing bool,
) (result error) {
	dir := filepath.Dir(path)

	if err := os.MkdirAll(
		dir,
		privateDirectoryMode,
	); err != nil {
		return err
	}

	file, err := os.CreateTemp(
		dir,
		discreetfsText,
	)

	if err != nil {
		return err
	}

	defer func() {
		if err := os.Remove(file.Name()); !errors.Is(
			err,
			os.ErrNotExist,
		) {
			result = errors.Join(
				result,
				err,
			)
		}
	}()
	_, writeErr := file.WriteString(body)

	if err := errors.Join(
		writeErr,
		file.Chmod(mode),
		file.Close(),
	); err != nil {
		return err
	}

	if missing {
		return os.Link(
			file.Name(),
			path,
		)
	}

	current, _, err := readThunar(path)

	if err != nil {
		return err
	}

	if !bytes.Equal(
		current,
		previous,
	) {
		return errors.New("configuration changed during Thunar editing")
	}

	return os.Rename(
		file.Name(),
		path,
	)
}

const (
	xmlText                                     = "<?xml"
	noUserActionInstalledText                   = "No user action installed."
	thunarConfigurationChangedDuringEditingText = "configuration changed during Thunar editing"
	nText                                       = "\n  "
)

func locateThunarAction(
	decoder *xml.Decoder,
	token xml.StartElement,
	location *thunarLocation,
	start int,
) error {
	var action thunarCustomAction

	if err := decoder.DecodeElement(
		&action,
		&token,
	); err != nil {
		return err
	}

	if action.ID == thunarID {
		if location.end != 0 {
			return errors.New("found duplicate DiscreetFS Thunar actions")
		}

		location.start, location.end = start, int(decoder.InputOffset())
	}

	return nil
}

func removeThunarAction(
	path string,
	current []byte,
	mode os.FileMode,
	location thunarLocation,
) (string, error) {
	start, end := location.start, location.end

	if bytes.HasSuffix(
		current[:start],
		[]byte(nText),
	) && bytes.HasPrefix(
		current[end:],
		[]byte("\n"),
	) {
		start -= len("\n  ")
		end++
	}

	data := string(current[:start]) + string(current[end:])

	if data == thunarEmpty || unchangedThunarOverlay(data) {
		latest, _, err := readThunar(path)

		if err != nil {
			return "", err
		}

		if !bytes.Equal(
			latest,
			current,
		) {
			return "", errors.New(thunarConfigurationChangedDuringEditingText)
		}

		return "Removed: " + path, os.Remove(path)
	}

	return "Removed action from " + path, writeThunar(
		path,
		current,
		data,
		mode,
		false,
	)
}

func validateThunarClosing(
	data []byte,
	insert int,
) error {
	if insert == 0 || !bytes.HasPrefix(
		data[insert:],
		[]byte("</actions"),
	) {
		return errors.New("expected an explicit closing Thunar actions element")
	}

	return nil
}

func installThunarAction(
	path,
	body string,
	current []byte,
	mode os.FileMode,
	missing bool,
	insert int,
) (string, error) {
	data := string(current[:insert]) +
		"\n  " + strings.TrimSpace(body) + "\n" + string(current[insert:])

	if missing && string(current) != thunarEmpty {
		data = thunarOverlay + data

		if strings.HasPrefix(
			data[len(thunarOverlay):],
			xmlText,
		) {
			declaration := strings.Index(
				data,
				"?>",
			) + len("?>")
			data = data[len(thunarOverlay):declaration] +
				"\n" + thunarOverlay + data[declaration:]
		}
	}

	if err := writeThunar(
		path,
		current,
		data,
		mode,
		missing,
	); err != nil {
		return "", err
	}

	return editThunar(
		statusAction,
		path,
		body,
		false,
	)
}

func readThunarStart(
	decoder *xml.Decoder,
	token xml.StartElement,
	location *thunarLocation,
	start,
	depth int,
	root *bool,
) (int, error) {
	switch {
	case depth == 0:
		if *root || token.Name.Local != actionsText {
			return depth, errors.New("expected one Thunar actions root")
		}

		*root = true
	case depth == 1 && token.Name.Local == "action":
		return depth, locateThunarAction(
			decoder,
			token,
			location,
			start,
		)
	}

	return depth + 1, nil
}
