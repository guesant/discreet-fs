#!/bin/bash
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

main() (
  local project

  project=$(git rev-parse --show-toplevel)

  local test_directory

  test_directory=$(mktemp -d)

  trap 'rm -rf -- "${test_directory}"' EXIT

  bash \
    "${project}/.config/shell/quality-test-format.sh" \
    "${project}" \
    "${test_directory}/format"

  bash \
    "${project}/.config/shell/quality-test-provision.sh" \
    "${project}" \
    "${test_directory}/provision"

  bash \
    "${project}/.config/shell/quality-test-integration.sh" \
    "${project}" \
    "${test_directory}/integration"
)

main "$@"
