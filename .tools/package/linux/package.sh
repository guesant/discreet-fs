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

export LC_ALL=C TZ=UTC

umask 022

# shellcheck source=.tools/package/linux/dependencies.env
. .tools/package/linux/dependencies.env

root=.build/package

GOBIN="${PWD}/${root}/tools" \
  go install \
  github.com/goreleaser/nfpm/v2/cmd/nfpm@"${NFPM_VERSION}"

nfpm="${root}/tools/nfpm"

for format in deb rpm; do
  "${nfpm}" \
    package \
    --config \
    .tools/package/linux/nfpm.yaml \
    --packager \
    "${format}" \
    --target \
    "${root}/dist/${PACKAGE_NAME}.${format}"
done

bash .tools/package/linux/portable.sh

bash .tools/package/linux/validate.sh
