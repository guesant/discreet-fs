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

: "${PACKAGE_NAME:?}"

root=.build/package

portable="${root}/${PACKAGE_NAME}"

mkdir -p "${portable}"

install \
  -m \
  755 \
  "${root}/bin/discreetfs" \
  "${portable}/discreetfs"

cp LICENSES/GPL-3.0-or-later.txt "${portable}/LICENSE.txt"

cp docs/getting-started/installation.md "${portable}/INSTALL.md"

install \
  -m \
  644 \
  src/internal/adapters/inbound/cli/discreetfs.1 \
  "${portable}/discreetfs.1"

chmod 644 "${portable}/LICENSE.txt" "${portable}/INSTALL.md"

find \
  "${portable}" \
  -exec \
  touch \
  -d \
  "@${SOURCE_DATE_EPOCH:?}" \
  {} \
  +

tar \
  --sort=name \
  --mtime="@${SOURCE_DATE_EPOCH}" \
  --owner=0 \
  --group=0 \
  --numeric-owner \
  -cf \
  - \
  -C \
  "${root}" \
  "${PACKAGE_NAME}" | gzip -n >"${root}/dist/${PACKAGE_NAME}.tar.gz"

(
  cd "${root}"

  zip \
    -Xq \
    "dist/${PACKAGE_NAME}.zip" \
    "${PACKAGE_NAME}/" \
    "${PACKAGE_NAME}/INSTALL.md" \
    "${PACKAGE_NAME}/LICENSE.txt" \
    "${PACKAGE_NAME}/discreetfs" \
    "${PACKAGE_NAME}/discreetfs.1"
)

mkdir -p "${root}/tar-test" "${root}/zip-test"

tar \
  -xzf \
  "${root}/dist/${PACKAGE_NAME}.tar.gz" \
  -C \
  "${root}/tar-test"

unzip \
  -q \
  "${root}/dist/${PACKAGE_NAME}.zip" \
  -d \
  "${root}/zip-test"

for extracted in tar-test zip-test; do
  "${root}/${extracted}/${PACKAGE_NAME}/discreetfs" --version
done
