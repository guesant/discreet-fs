#!/bin/sh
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

set -eu

staging=$(mktemp -d)
trap 'rm -rf "$staging"' EXIT
install_release() {
  name=$1
  url=$2
  checksum=$3
  mkdir "$staging/$name"
  archive="$staging/$name/archive"
  curl --fail --silent --show-error --location "$url" -o "$archive"
  printf '%s  %s\n' "$checksum" "$archive" | sha256sum --check --status
  tar -xf "$archive" -C "$staging/$name"
  binary=$(find "$staging/$name" -type f -name "$name" -print -quit)
  test -n "$binary"
  install -m 0755 "$binary" "/usr/local/bin/$name"
}

install_release mise \
  https://github.com/jdx/mise/releases/download/v2026.12.7/mise-v2026.12.7-linux-x64.tar.gz \
  a2d323c21b4e5386fe556aef130f2268620ad0a2fc4c7aff664e4275868a749f
install_release moon \
  https://github.com/moonrepo/moon/releases/download/v2.6.9/moon_cli-x86_64-unknown-linux-gnu.tar.xz \
  fbaf9450b5863ef1d2bee01c2a8bd9c462eb9c41beae45ef259048853d50e2af
