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

# shellcheck source=.config/lima/toolchain.env
. "${1:-/usr/local/share/discreetfs/toolchain.env}"

readonly MISE_URL="https://github.com/${MISE_REPOSITORY}/releases/download/\
${MISE_VERSION}/mise-${MISE_VERSION}-linux-x64.tar.gz"

readonly MOON_URL="https://github.com/${MOON_REPOSITORY}/releases/download/\
${MOON_VERSION}/moon_cli-x86_64-unknown-linux-gnu.tar.xz"

readonly INSTALL_DIRECTORY="${DISCREETFS_INSTALL_DIRECTORY:-/usr/local/bin}"

install_release() (
  name="$1"

  staging_directory="$2"

  release_directory="${staging_directory}/${name}"

  release_url=

  checksum=

  case ${name} in
    mise)
      release_url=${MISE_URL}

      checksum=${MISE_SHA256}
      ;;
    moon)
      release_url=${MOON_URL}

      checksum=${MOON_SHA256}
      ;;
    *)
      printf 'Unknown tool release: %s\n' "${name}" >&2

      return 2
      ;;
  esac

  fetch_release \
    "${release_directory}" \
    "${release_url}" \
    "${checksum}"

  install_release_binary "${release_directory}" "${name}"
)

fetch_release() (
  release_directory="$1"

  release_url="$2"

  checksum="$3"

  archive="${release_directory}/archive"

  mkdir -- "${release_directory}"

  curl \
    --fail \
    --silent \
    --show-error \
    --location \
    --output \
    "${archive}" \
    "${release_url}"

  printf '%s  %s\n' "${checksum}" "${archive}" | sha256sum --check --status

  tar \
    --extract \
    --file \
    "${archive}" \
    --directory \
    "${release_directory}"
)

install_release_binary() (
  release_directory="$1"

  name="$2"

  binary=

  binary=$(find \
    "${release_directory}" \
    -type \
    f \
    -name \
    "${name}" \
    -print \
    -quit)

  if [ -z "${binary}" ]; then
    printf 'Missing release executable for %s\n' "${name}" >&2

    return 1
  fi

  install \
    -m \
    0755 \
    -- \
    "${binary}" \
    "${INSTALL_DIRECTORY}/${name}"
)

main() {
  staging_directory=$(mktemp -d)

  trap 'rm -rf -- "${staging_directory}"' EXIT

  mkdir -p -- "${INSTALL_DIRECTORY}"

  install_release mise "${staging_directory}"

  install_release moon "${staging_directory}"
}

main "$@"
