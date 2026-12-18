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
	"context"
	"crypto/sha256"
	"encoding/xml"
	"errors"
	"fmt"
	"io"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

const historyPathLine = "%q\n"

const (
	gtkRecent        = "gtk-recent"
	kdeRecent        = "kde-recent"
	autojumpProvider = "autojump"
	autojumpBackup   = "autojump-backup"
	historyLimit     = 16 << 20
)

type historyRecord struct {
	path       string
	start, end int64
}

func historyStore(provider string) (string, error) {
	data, err := xdg(
		privacyDataEnv,
		privacyDataPath,
	)

	if err != nil {
		return "", err
	}

	switch provider {
	case gtkRecent, kdeRecent:
		return filepath.Join(
			data,
			"recently-used.xbel",
		), nil
	case autojumpProvider:
		return autojumpStore(
			data,
			"autojump.txt",
		)
	case autojumpBackup:
		return autojumpStore(
			data,
			"autojump.txt.bak",
		)
	default:
		return "", errors.New("unsupported history provider")
	}
}

func autojumpStore(
	data,
	name string,
) (string, error) {
	upstream := filepath.Join(
		data,
		autojumpProvider,
		name,
	)
	debian := filepath.Join(
		data,
		name,
	)
	var present []string

	for _, path := range []string{upstream, debian} {
		if _, err := os.Lstat(path); err == nil {
			present = append(
				present,
				path,
			)
		} else if !errors.Is(
			err,
			os.ErrNotExist,
		) {
			return "", err
		}
	}

	if len(present) > 1 {
		return "", errors.New(
			"both upstream and distribution Autojump history stores exist; " +
				"review them manually",
		)
	}

	if len(present) == 1 {
		return present[0], nil
	}

	return upstream, nil
}

func privacyScope(path string) (string, error) {
	if runtime.GOOS != linuxPlatform {
		return "", errors.New("privacy providers require Linux")
	}

	if !filepath.IsAbs(path) || !utf8.ValidString(path) || strings.ContainsFunc(
		path,
		unicode.IsControl,
	) {
		return "", errors.New("select an absolute path without control characters")
	}

	path = filepath.Clean(path)

	if path == "/" {
		return "", errors.New("select a path below the filesystem root")
	}

	return path, nil
}

func inPrivacyScope(
	path,
	scope string,
) bool {
	path = filepath.Clean(path)
	return path == scope || strings.HasPrefix(
		path,
		scope+string(filepath.Separator),
	)
}

func xbelPath(href string) string {
	u, err := url.Parse(href)

	if err != nil || u.Scheme != "file" || (u.Host != "" && u.Host != "localhost") ||
		u.User != nil || u.Opaque != "" ||
		u.RawQuery != "" || u.ForceQuery || u.Fragment != "" ||
		!filepath.IsAbs(u.Path) || strings.ContainsRune(
		u.Path,
		0,
	) {
		return ""
	}

	return u.Path
}

func xbelRecords(
	data []byte,
	scope string,
) ([]historyRecord, error) {
	decoder := xml.NewDecoder(bytes.NewReader(data))
	root, err := xbelBoundary(decoder)

	if err != nil || root == nil || root.Name != (xml.Name{Local: "xbel"}) {
		return nil, errors.New("expected one XBEL root")
	}

	var records []historyRecord

	for {
		start := decoder.InputOffset()
		token, err := decoder.Token()

		if err != nil {
			return nil, errors.New("unsupported or malformed XBEL history")
		}

		switch token := token.(type) {
		case xml.StartElement:
			path := bookmarkPath(token)

			if err := decoder.Skip(); err != nil {
				return nil, errors.New("invalid XBEL entry")
			}

			if path != "" && inPrivacyScope(
				path,
				scope,
			) {
				records = append(
					records,
					historyRecord{path, start, decoder.InputOffset()},
				)
			}
		case xml.EndElement:
			extra, err := xbelBoundary(decoder)

			if err != nil || extra != nil {
				return nil, errors.New("unexpected data after the XBEL root")
			}

			return records, nil
		}
	}
}

func xbelBoundary(decoder *xml.Decoder) (*xml.StartElement, error) {
	for {
		token, err := decoder.Token()

		if errors.Is(
			err,
			io.EOF,
		) {
			return nil, nil
		}

		if err != nil {
			return nil, err
		}

		switch token := token.(type) {
		case xml.StartElement:
			return &token, nil
		case xml.CharData:
			if len(bytes.TrimSpace(token)) != 0 {
				return nil, errors.New("unexpected text outside the XBEL root")
			}
		case xml.EndElement:
			return nil, errors.New("unexpected closing element outside the XBEL root")
		}
	}
}

func bookmarkPath(token xml.StartElement) string {
	if token.Name != (xml.Name{Local: "bookmark"}) {
		return ""
	}

	for _, attr := range token.Attr {
		if attr.Name == (xml.Name{Local: "href"}) {
			return xbelPath(attr.Value)
		}
	}

	return ""
}

func autojumpRecords(
	data []byte,
	scope string,
) ([]historyRecord, error) {
	var records []historyRecord
	var start int64

	for line := range strings.SplitSeq(
		string(data),
		"\n",
	) {
		end := start + int64(len(line)) + 1

		if strings.TrimSpace(line) != "" {
			weight, path, ok := strings.Cut(
				strings.TrimSpace(line),
				"\t",
			)
			_, err := strconv.ParseFloat(
				weight,
				64,
			)

			if !ok || err != nil || !filepath.IsAbs(path) || strings.ContainsAny(
				path,
				"\t\x00",
			) {
				return nil, errors.New("unsupported autojump history format")
			}

			if inPrivacyScope(
				path,
				scope,
			) {
				records = append(
					records,
					historyRecord{
						path,
						start,
						min(
							end,
							int64(len(data)),
						),
					},
				)
			}
		}

		start = end
	}

	return records, nil
}

func readHistory(path string) ([]byte, os.FileInfo, error) {
	info, err := os.Lstat(path)

	if err != nil {
		return nil, nil, err
	}

	if !info.Mode().IsRegular() || info.Size() > historyLimit {
		return nil, nil, errors.New("expected a regular history file under 16 MiB")
	}

	// #nosec G304 -- The history file is derived from the user's XDG data directory.
	file, err := os.Open(path)

	if err != nil {
		return nil, nil, err
	}

	//nolint:errcheck // The file is read-only.
	defer func() { _ = file.Close() }()
	opened, err := file.Stat()

	if err != nil || !os.SameFile(
		info,
		opened,
	) {
		return nil, nil, errors.New("history file changed while opening")
	}

	data, err := io.ReadAll(
		io.LimitReader(
			file,
			historyLimit+1,
		),
	)

	if err != nil {
		return nil, nil, err
	}

	if len(data) > historyLimit || !utf8.Valid(data) {
		return nil, nil, errors.New("expected UTF-8 history under 16 MiB")
	}

	return data, info, nil
}

func replacePrivacyFile(
	path string,
	original,
	updated []byte,
	info os.FileInfo,
	mode os.FileMode,
) error {
	temp, err := os.CreateTemp(
		filepath.Dir(path),
		".discreetfs-history-*",
	)

	if err != nil {
		return err
	}

	//nolint:errcheck // The temporary name disappears after a successful rename.
	defer func() { _ = os.Remove(temp.Name()) }()
	//nolint:errcheck // The write path checks Close before replacing the store.
	defer func() { _ = temp.Close() }()

	if err := temp.Chmod(mode); err != nil {
		return err
	}

	if _, err := temp.Write(updated); err != nil {
		return err
	}

	if err := temp.Sync(); err != nil {
		return err
	}

	if err := temp.Close(); err != nil {
		return err
	}

	current, currentInfo, err := readHistory(path)

	if err != nil || !os.SameFile(
		info,
		currentInfo,
	) || !bytes.Equal(
		original,
		current,
	) {
		return errors.New("history changed; run a fresh preview")
	}

	return os.Rename(
		temp.Name(),
		path,
	)
}

// PrivacyHistory previews references or applies a previously reviewed snapshot.
func PrivacyHistory(
	ctx context.Context,
	provider,
	selected,
	confirm string,
) (string, error) {
	scope, err := privacyScope(selected)

	if err != nil {
		return "", err
	}

	if provider == zoxideProvider {
		if confirm != "" {
			return "", errors.New(
				"zoxide history is review-only; use zoxide remove with exact paths",
			)
		}

		return zoxideHistory(
			ctx,
			scope,
		)
	}

	if confirm != "" {
		release, err := lockPrivacy()

		if err != nil {
			return "", err
		}

		defer release()
	}

	return fileHistory(
		provider,
		scope,
		confirm,
	)
}

func fileHistory(
	provider,
	scope,
	confirm string,
) (string, error) {
	path, err := historyStore(provider)

	if err != nil {
		return "", err
	}

	data, info, err := readHistory(path)

	if errors.Is(
		err,
		os.ErrNotExist,
	) && confirm == "" {
		return "History store absent.", nil
	}

	if err != nil {
		return "", err
	}

	parse := xbelRecords

	if provider == autojumpProvider || provider == autojumpBackup {
		parse = autojumpRecords
	}

	records, err := parse(
		data,
		scope,
	)

	if err != nil {
		return "", err
	}

	token := fmt.Sprintf(
		"%x",
		sha256.Sum256(
			fmt.Appendf(
				nil,
				"%q %q %q %s",
				provider,
				path,
				scope,
				data,
			),
		),
	)

	if confirm != "" && confirm != token {
		return "", errors.New("selection or history changed; run a fresh preview")
	}

	if len(records) == 0 {
		return noHistoryMatches, nil
	}

	if confirm == "" {
		var result strings.Builder

		for _, record := range records {
			fmt.Fprintf(
				&result,
				historyPathLine,
				record.path,
			)
		}

		fmt.Fprintf(
			&result,
			"To remove these %d references, rerun with --confirm %s",
			len(records),
			token,
		)
		return result.String(), nil
	}

	var updated bytes.Buffer
	var start int64

	for _, record := range records {
		updated.Write(data[start:record.start])
		start = record.end
	}

	updated.Write(data[start:])

	if err := saveHistory(
		provider,
		path,
		data,
		updated.Bytes(),
		info,
	); err != nil {
		return "", err
	}

	return fmt.Sprintf(
		"Removed %d references from the selected history store.",
		len(records),
	), nil
}

func zoxideHistory(
	ctx context.Context,
	scope string,
) (string, error) {
	ctx, cancel := context.WithTimeout(
		ctx,
		providerTimeout,
	)
	defer cancel()
	cmd := exec.CommandContext(
		ctx,
		zoxideProvider,
		"query",
		"--list",
		"--all",
	)
	// The current shell may exclude paths that are still in the database.
	cmd.Env = append(
		cmd.Environ(),
		"_ZO_EXCLUDE_DIRS=",
	)
	data, err := cmd.Output()

	if err != nil {
		return "", errors.New("zoxide query --list --all is unavailable")
	}

	var result strings.Builder

	for path := range strings.SplitSeq(
		string(data),
		"\n",
	) {
		if filepath.IsAbs(path) && inPrivacyScope(
			path,
			scope,
		) {
			fmt.Fprintf(
				&result,
				historyPathLine,
				path,
			)
		}
	}

	if result.Len() == 0 {
		return noHistoryMatches, nil
	}

	return result.String() + "Use zoxide remove with an exact directory.", nil
}

func saveHistory(
	provider,
	path string,
	data,
	updated []byte,
	info os.FileInfo,
) error {
	if provider == gtkRecent || provider == kdeRecent {
		lock := path + ".lock"
		// #nosec G304 -- The lock is adjacent to the resolved XDG history store.
		file, err := os.OpenFile(
			lock,
			os.O_WRONLY|os.O_CREATE|os.O_EXCL,
			privateFileMode,
		)

		if err != nil {
			return errors.New("could not lock the shared recent document history")
		}

		//nolint:errcheck // The lock is best-effort cleanup.
		defer func() { _ = os.Remove(lock) }()

		if err := file.Close(); err != nil {
			return err
		}
	}

	return replacePrivacyFile(
		path,
		data,
		updated,
		info,
		info.Mode().Perm()&privateFileMode,
	)
}
