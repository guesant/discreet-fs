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

output=${1:?Expected output manifest path}

mkdir -p .build/tmp

temporary=$(mktemp -d "${PWD}/.build/tmp/reproduce.XXXXXXXX")

export GOENV=off GOFLAGS='' GOTOOLCHAIN=local CGO_ENABLED=0 LC_ALL=C TZ=UTC

export GOCACHE="${temporary}/build-cache" GOMODCACHE="${temporary}/module-cache"

export GITHUB_ENV="${temporary}/env" GITHUB_OUTPUT="${temporary}/output"

trap 'go clean -modcache && rm -rf -- "${temporary}"' EXIT

# A clean workspace is required because Go embeds VCS status.
changes=$(git status --porcelain)

if [[ -n ${changes} ]]; then
  printf 'Build reproducibility requires a clean checkout.\n' >&2

  exit 1
fi

: >"${temporary}/hashes"

build_target() {
  local target_os=$1 target_arch=$2 binary checksum

  export GOOS=${target_os} GOARCH=${target_arch}

  bash tools/package/common/build.sh

  binary=.build/package/bin/discreetfs

  if [[ ${GOOS} == windows ]]; then
    binary+=.exe
  fi

  checksum=$(sha256sum "${binary}")

  checksum=${checksum%% *}

  printf \
    '%s  %s-%s\n' \
    "${checksum}" \
    "${GOOS}" \
    "${GOARCH}" \
    >>"${temporary}/hashes"
}

build_architectures() {
  local target_os=$1 target_arch

  for target_arch in amd64 arm64; do
    build_target "${target_os}" "${target_arch}"
  done
}

for GOOS in linux windows darwin; do
  build_architectures "${GOOS}"
done

cp -- "${temporary}/hashes" "${output}"
