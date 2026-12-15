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

readonly MISE_REPOSITORY=jdx/mise
readonly MISE_VERSION=v2026.12.7
readonly MISE_SHA256=a2d323c21b4e5386fe556aef130f2268620ad0a2fc4c7aff664e4275868a749f
readonly MISE_URL="https://github.com/${MISE_REPOSITORY}/releases/download/${MISE_VERSION}/mise-${MISE_VERSION}-linux-x64.tar.gz"

readonly MOON_REPOSITORY=moonrepo/moon
readonly MOON_VERSION=v2.6.10
readonly MOON_SHA256=30f9d112cb25aff4bcaa0752a6a22a31e2c18995514ee80eeda77a9f5989b864
readonly MOON_URL="https://github.com/${MOON_REPOSITORY}/releases/download/${MOON_VERSION}/moon_cli-x86_64-unknown-linux-gnu.tar.xz"

readonly INSTALL_DIRECTORY=/usr/local/bin

install_release() (
  name=$1
  release_url=$2
  checksum=$3
  release_directory="$4/${name}"
  archive="${release_directory}/archive"

  mkdir -- "${release_directory}"
  curl --fail --silent --show-error --location --output "${archive}" "${release_url}"
  printf '%s  %s\n' "${checksum}" "${archive}" | sha256sum --check --status
  tar --extract --file "${archive}" --directory "${release_directory}"

  binary=$(find "${release_directory}" -type f -name "${name}" -print -quit)
  if [ -z "${binary}" ]; then
    printf 'Missing release executable for %s\n' "${name}" >&2
    return 1
  fi
  install -m 0755 -- "${binary}" "${INSTALL_DIRECTORY}/${name}"
)

main() {
  staging_directory=$(mktemp -d)
  trap 'rm -rf -- "${staging_directory}"' EXIT

  install_release mise "${MISE_URL}" "${MISE_SHA256}" "${staging_directory}"
  install_release moon "${MOON_URL}" "${MOON_SHA256}" "${staging_directory}"
}

main "$@"
