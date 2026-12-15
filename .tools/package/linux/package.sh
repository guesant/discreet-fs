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

: "${GOARCH:?}" "${PACKAGE_NAME:?}"

root=.build/package
GOBIN="${PWD}/${root}/tools" go install github.com/goreleaser/nfpm/v2/cmd/nfpm@v2.49.2
nfpm="${root}/tools/nfpm"
for format in deb rpm; do
  "${nfpm}" package --config .tools/package/linux/nfpm.yaml --packager "${format}" \
    --target "${root}/dist/${PACKAGE_NAME}.${format}"
done

portable="${root}/${PACKAGE_NAME}"
mkdir -p "${portable}"
install -m 755 "${root}/bin/discreetfs" "${portable}/discreetfs"
cp LICENSES/GPL-3.0-or-later.txt "${portable}/LICENSE.txt"
cp docs/getting-started/installation.md "${portable}/INSTALL.md"
tar -czf "${root}/dist/${PACKAGE_NAME}.tar.gz" -C "${root}" "${PACKAGE_NAME}"
(cd "${root}" && zip -qr "dist/${PACKAGE_NAME}.zip" "${PACKAGE_NAME}")

mkdir -p "${root}/tar-test" "${root}/zip-test"
tar -xzf "${root}/dist/${PACKAGE_NAME}.tar.gz" -C "${root}/tar-test"
unzip -q "${root}/dist/${PACKAGE_NAME}.zip" -d "${root}/zip-test"
for extracted in tar-test zip-test; do
  "${root}/${extracted}/${PACKAGE_NAME}/discreetfs" --version
done

deb="/workspace/${root}/dist/${PACKAGE_NAME}.deb"
rpm="/workspace/${root}/dist/${PACKAGE_NAME}.rpm"
docker run --rm -v "${PWD}:/workspace:ro" ubuntu:26.04 bash -euc '
  apt-get update -qq
  apt-get install -y "$1"
  discreetfs --version
  apt-get install -y --reinstall "$1"
  apt-get remove -y discreetfs
  hash -r
  if command -v discreetfs; then exit 1; fi
' bash "${deb}"
docker run --rm -v "${PWD}:/workspace:ro" fedora:46 bash -euc '
  dnf install -y "$1"
  discreetfs --version
  rpm -Uvh --replacepkgs "$1"
  dnf remove -y discreetfs
  hash -r
  if command -v discreetfs; then exit 1; fi
' bash "${rpm}"

if [[ -r /dev/fuse && -w /dev/fuse ]] && command -v fusermount3 >/dev/null; then
  dpkg-deb -x "${root}/dist/${PACKAGE_NAME}.deb" "${root}/installed"
  binary="${root}/installed/usr/bin/discreetfs"
  demo=$(mktemp -d)
  mkdir -p "${demo}/Projects/Amber" "${demo}/Projects/Amble" "${demo}/Workspace"
  cp LICENSES/GPL-3.0-or-later.txt "${demo}/Projects/Amber/notes.txt"
  "${binary}" mount "${demo}/Projects" "${demo}/Workspace" --background --read-only
  trap '"${binary}" unmount "${demo}/Workspace"' EXIT
  cmp LICENSES/GPL-3.0-or-later.txt "${demo}/Workspace/A/M/B/E/Amber/notes.txt"
  "${binary}" unmount "${demo}/Workspace"
  trap - EXIT
else
  printf '::notice::FUSE mount smoke test requires /dev/fuse and fusermount3.\n'
fi
