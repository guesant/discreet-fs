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

# shellcheck source=tools/package/linux/dependencies.env
. tools/package/linux/dependencies.env

root=.build/package

deb="/workspace/${root}/dist/${PACKAGE_NAME}.deb"

rpm="/workspace/${root}/dist/${PACKAGE_NAME}.rpm"

validate_installers() {
  docker \
    run \
    --rm \
    -v \
    "${PWD}:/workspace:ro" \
    "ubuntu:${ubuntu_version}" \
    bash \
    -euc \
    '
  apt-get update -qq
  apt-get install -y "$1"
  discreetfs --version
  test -f /usr/share/applications/io.github.guesant.discreetfs.desktop
  test -f /usr/share/man/man1/discreetfs.1
  apt-get install -y --reinstall "$1"
  apt-get remove -y discreetfs
  hash -r
  if command -v discreetfs; then exit 1; fi
' \
    bash \
    "${deb}"

  docker \
    run \
    --rm \
    -v \
    "${PWD}:/workspace:ro" \
    "fedora:${fedora_version}" \
    bash \
    -euc \
    '
  dnf install -y "$1"
  discreetfs --version
  test -f /usr/share/applications/io.github.guesant.discreetfs.desktop
  test -f /usr/share/man/man1/discreetfs.1
  dnf reinstall -y "$1"
  dnf remove -y discreetfs
  hash -r
  if command -v discreetfs; then exit 1; fi
' \
    bash \
    "${rpm}"
}

validate_fuse_mount() {
  if [[ -r /dev/fuse && -w /dev/fuse ]] &&
    command -v fusermount3 >/dev/null; then
    dpkg-deb -x "${root}/dist/${PACKAGE_NAME}.deb" "${root}/installed"

    binary="${root}/installed/usr/bin/discreetfs"

    demo=$(mktemp -d)

    mkdir \
      -p \
      "${demo}/Projects/Amber" \
      "${demo}/Projects/Amble" \
      "${demo}/Workspace"

    cp LICENSES/GPL-3.0-or-later.txt "${demo}/Projects/Amber/notes.txt"

    "${binary}" \
      mount \
      "${demo}/Projects" \
      "${demo}/Workspace" \
      --background \
      --read-only

    trap '"${binary}" unmount "${demo}/Workspace"' EXIT

    cmp \
      LICENSES/GPL-3.0-or-later.txt \
      "${demo}/Workspace/A/M/B/E/Amber/notes.txt"

    "${binary}" unmount "${demo}/Workspace"

    trap - EXIT

    return
  fi

  printf \
    '::notice::FUSE mount smoke test requires /dev/fuse and fusermount3.\n'
}

validate_archive_contents() {
  if [[ ${GITHUB_REF_TYPE:-} != tag ]]; then
    return
  fi

  sudo apt-get update -qq

  sudo \
    apt-get \
    install \
    -y \
    --no-install-recommends \
    rpm2cpio \
    cpio

  mkdir -p "${root}/deb-test" "${root}/rpm-test"

  dpkg-deb -x "${root}/dist/${PACKAGE_NAME}.deb" "${root}/deb-test"

  rpm2cpio "${root}/dist/${PACKAGE_NAME}.rpm" |
    (cd "${root}/rpm-test" && cpio \
      --extract \
      --make-directories \
      --quiet \
      --no-absolute-filenames)
}

validate_installers

validate_fuse_mount

validate_archive_contents
