#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
#
# This program is free software: you can redistribute it and/or modify
# it under the terms of the GNU General Public License as published by
# the Free Software Foundation, either version 3 of the License, or
# (at your option) any later version.
#
# This program is distributed in the hope that it will be useful,
# but WITHOUT ANY WARRANTY; without even the implied warranty of
# MERCHANTABILITY or FITNESS FOR A PARTICULAR PURPOSE.  See the
# GNU General Public License for more details.
#
# You should have received a copy of the GNU General Public License
# along with this program.  If not, see <https://www.gnu.org/licenses/>.

set -euo pipefail

: "${PACKAGE_NAME:?}" "${PACKAGE_VERSION:?}"

if [[ ! ${PACKAGE_VERSION} =~ ^[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
  printf 'Expected a numeric MAJOR.MINOR.PATCH package version.\n' >&2

  exit 1
fi

root=.build/package

app="${root}/image/DiscreetFS Preview.app"

bundle="${app}/Contents"

mkdir -p "${bundle}/MacOS" "${bundle}/Resources"

install \
  -m \
  755 \
  "${root}/bin/discreetfs" \
  "${bundle}/MacOS/discreetfs"

cp LICENSES/GPL-3.0-or-later.txt "${bundle}/Resources/LICENSE.txt"

sed \
  "s/@PACKAGE_VERSION@/${PACKAGE_VERSION}/g" \
  .tools/package/macos/Info.plist.in \
  >"${bundle}/Info.plist"

go \
  build \
  -trimpath \
  -ldflags \
  '-s -w' \
  -o \
  "${bundle}/MacOS/launch" \
  .tools/package/macos/launch_darwin.go

install \
  -m \
  755 \
  .tools/package/macos/discreetfs.command \
  "${bundle}/Resources/discreetfs.command"

plutil -lint "${bundle}/Info.plist"

codesign \
  --force \
  --sign \
  - \
  "${bundle}/MacOS/discreetfs"

codesign \
  --force \
  --sign \
  - \
  "${app}"

codesign \
  --verify \
  --deep \
  --strict \
  "${app}"

ditto \
  -c \
  -k \
  --keepParent \
  "${app}" \
  "${root}/dist/${PACKAGE_NAME}.app.zip"

ln -s /Applications "${root}/image/Applications"

hdiutil \
  create \
  -volname \
  "DiscreetFS Preview" \
  -srcfolder \
  "${root}/image" \
  -format \
  UDZO \
  "${root}/dist/${PACKAGE_NAME}.dmg"

ditto \
  -x \
  -k \
  "${root}/dist/${PACKAGE_NAME}.app.zip" \
  "${root}/extracted"

"${root}/extracted/DiscreetFS Preview.app/Contents/MacOS/discreetfs" --version

mountpoint=$(mktemp -d)

hdiutil \
  attach \
  "${root}/dist/${PACKAGE_NAME}.dmg" \
  -readonly \
  -nobrowse \
  -mountpoint \
  "${mountpoint}"

trap 'hdiutil detach "${mountpoint}" && rmdir "${mountpoint}"' EXIT

"${mountpoint}/DiscreetFS Preview.app/Contents/MacOS/discreetfs" --version

if [[ ${GITHUB_REF_TYPE:-} == tag ]]; then
  mkdir -p "${root}/dmg-test"

  ditto \
    "${mountpoint}/DiscreetFS Preview.app" \
    "${root}/dmg-test/DiscreetFS Preview.app"
fi
