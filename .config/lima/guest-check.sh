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

run_quality_checks() {
  local task=$1

  shift

  IFS= read -r ZIZMOR_GITHUB_TOKEN

  export ZIZMOR_GITHUB_TOKEN

  exec \
    moon \
    run \
    "discreetfs:${task}" \
    "$@"
}

main() {
  case ${1:-} in
    build | verify)
      exec \
        moon \
        run \
        "discreetfs:$1"
      ;;
    check | workflow-lint)
      run_quality_checks "$@"
      ;;
    test)
      PYTHONDONTWRITEBYTECODE=1 python3 \
        -m \
        unittest \
        discover \
        -s \
        .tools/release \
        -p \
        'test_*.py'

      exec \
        go \
        test \
        ./... \
        ./.tools/gostyle \
        ./.tools/shellstyle
      ;;
    security)
      exec moon run discreetfs:security-check
      ;;

    *)
      printf 'Unknown CI check: %s\n' "${1:-}" >&2

      return 2
      ;;
  esac
}

main "$@"
