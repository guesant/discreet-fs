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

: \
  "${GOOS:?}" \
  "${GOARCH:?}" \
  "${GITHUB_ENV:?}" \
  "${GITHUB_OUTPUT:?}"

version=0.0.0

build_version="${version}+$(git rev-parse --short=12 HEAD)"

if [[ ${GITHUB_REF_TYPE:-} == tag ]]; then
  ref_name=${GITHUB_REF_NAME:-}

  version_pattern='^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$'

  if [[ ! ${ref_name} =~ ${version_pattern} ]]; then
    printf \
      'Expected a version tag in the form vMAJOR.MINOR.PATCH\n' \
      >&2

    exit 1
  fi

  version=${ref_name#v}

  build_version=${version}
fi

edition=

extension=

if [[ ${GOOS} != linux ]]; then
  edition=-preview
fi

if [[ ${GOOS} == windows ]]; then
  extension=.exe
fi

name="discreetfs${edition}-${build_version//+/-}-${GOOS}-${GOARCH}"

export LC_ALL=C TZ=UTC

umask 022

mkdir -p .build/package/{bin,dist}

go \
  build \
  -mod=readonly \
  -trimpath \
  -buildvcs=true \
  -ldflags \
  "-s -w -X \
github.com/guesant/discreet-fs/src/internal/bootstrap.Version=\
${build_version}" \
  -o \
  ".build/package/bin/discreetfs${extension}" \
  ./src/cmd/discreetfs

printf \
  'PACKAGE_VERSION=%s\nPACKAGE_NAME=%s\n' \
  "${version}" \
  "${name}" \
  >>"${GITHUB_ENV}"

epoch=$(git \
  show \
  -s \
  --format=%ct \
  HEAD)

printf 'SOURCE_DATE_EPOCH=%s\n' "${epoch}" >>"${GITHUB_ENV}"

printf 'name=%s\n' "${name}" >>"${GITHUB_OUTPUT}"
