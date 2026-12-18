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
	"context"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func TestPrivacyCleanupSnapshot(t *testing.T) {
	if runtime.GOOS != "linux" {
		t.Skip("Linux privacy integrations")
	}

	dir := t.TempDir()
	t.Setenv(
		privacyDataEnv,
		dir,
	)
	t.Setenv(
		"XDG_STATE_HOME",
		dir,
	)
	t.Setenv(
		"XDG_RUNTIME_DIR",
		dir,
	)
	history := filepath.Join(
		dir,
		"recently-used.xbel",
	)
	const kept = `<bookmark href="file:///workspaces/alpha-copy/file"/>` +
		`<bookmark href="sftp://remote/workspaces/alpha/file"/>`
	const removed = `<bookmark href="file:///workspaces/alpha/a%20b">` +
		`<info>metadata</info></bookmark>` +
		`<bookmark href="file:///workspaces/alpha/second"/>`
	const prefix = `<?xml version="1.0"?><xbel version="1.0"><!--preserve-->`
	const initial = prefix + removed + kept + "</xbel>"

	if err := os.WriteFile(
		history,
		[]byte(initial),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	ctx := context.Background()
	const confirmMarker = "--confirm "
	const scope = "/workspaces/alpha"
	result, err := PrivacyHistory(
		ctx,
		kdeRecent,
		scope,
		"",
	)

	if err != nil {
		t.Fatal(err)
	}

	if !strings.Contains(
		result,
		scope+"/a b",
	) || strings.Contains(
		result,
		"alpha-copy",
	) {
		t.Fatalf(
			"unexpected preview: %s",
			result,
		)
	}

	_, token, ok := strings.Cut(
		result,
		confirmMarker,
	)

	if !ok {
		t.Fatalf(
			"missing token: %s",
			result,
		)
	}

	if _, err := PrivacyHistory(
		ctx,
		gtkRecent,
		scope,
		token,
	); err == nil {
		t.Fatal("confirmation applied to a different provider")
	}

	if err := os.WriteFile(
		history,
		[]byte(initial+"\n"),
		0o600,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := PrivacyHistory(
		ctx,
		kdeRecent,
		scope,
		token,
	); err == nil {
		t.Fatal("stale confirmation accepted")
	}

	result, err = PrivacyHistory(
		ctx,
		kdeRecent,
		scope,
		"",
	)

	if err != nil {
		t.Fatal(err)
	}

	_, token, _ = strings.Cut(
		result,
		confirmMarker,
	)

	if _, err := PrivacyHistory(
		ctx,
		kdeRecent,
		scope,
		token,
	); err != nil {
		t.Fatal(err)
	}

	data, _, err := readHistory(history)

	if err != nil || string(data) != prefix+kept+"</xbel>\n" {
		t.Fatalf(
			"unexpected history after cleanup: %q (%v)",
			data,
			err,
		)
	}
}

func TestAutojumpRecordSelection(t *testing.T) {
	const data = "10.0\t/private-other\r\n12.5\t/private/a path\r\n2\t/private"
	records, err := autojumpRecords(
		[]byte(data),
		"/private",
	)

	if err != nil || len(records) != 2 {
		t.Fatalf(
			"unexpected records: %+v (%v)",
			records,
			err,
		)
	}

	if data[records[0].start:records[1].end] != "12.5\t/private/a path\r\n2\t/private" {
		t.Fatal("incorrect span")
	}
}

func TestPrunePaths(t *testing.T) {
	got, err := prunePaths(
		"# PRUNEPATHS = \"ignored\"\nPRUNEPATHS = \"/tmp /var/cache\" # ok\n",
	)

	if err != nil || got != "/tmp /var/cache" {
		t.Fatalf(
			"unexpected PRUNEPATHS: %q (%v)",
			got,
			err,
		)
	}

	if _, err := prunePaths("PRUNEPATHS=\"/tmp\"\nPRUNEPATHS=\"/var/cache\""); err == nil {
		t.Fatal("accepted ambiguous configuration")
	}
}

func TestAutojumpStoreDistributionLayout(t *testing.T) {
	const filename = "autojump.txt"
	dir := t.TempDir()
	flat := filepath.Join(
		dir,
		filename,
	)

	if err := os.WriteFile(
		flat,
		nil,
		privateFileMode,
	); err != nil {
		t.Fatal(err)
	}

	path, err := autojumpStore(
		dir,
		filename,
	)

	if err != nil || path != flat {
		t.Fatalf(
			"unexpected Autojump path: %q (%v)",
			path,
			err,
		)
	}
}

func TestFsearchManagedEntryRoundTrip(t *testing.T) {
	path := filepath.Join(
		t.TempDir(),
		"fsearch.conf",
	)
	const initial = "[Database]\nexclude_location_1=/sys\n" +
		"exclude_location_enabled_1=true\n[Other]\nkey=value\n"
	const source = "/work/private area"

	if err := os.WriteFile(
		path,
		[]byte(initial),
		privateFileMode,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := fsearchPrivacy(
		excludeAction,
		source,
		path,
		true,
	); err != nil {
		t.Fatal(err)
	}

	if _, err := fsearchPrivacy(
		restoreAction,
		source,
		path,
		true,
	); err != nil {
		t.Fatal(err)
	}

	data, _, err := readHistory(path)

	if err != nil || string(data) != initial {
		t.Fatalf(
			"unexpected FSearch config after restore: %q (%v)",
			data,
			err,
		)
	}
}
