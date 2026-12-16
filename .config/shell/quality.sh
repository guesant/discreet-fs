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
  local mode=${1:-}
  local file
  local -a scripts=()

  manifest=$(mktemp)
  trap 'rm -f -- "${manifest}"' EXIT
  git ls-files --cached --others --exclude-standard --deduplicate -z -- '*.sh' '*.command' >"${manifest}"

  while IFS= read -r -d '' file; do
    if [[ -f ${file} && ! -L ${file} ]]; then
      scripts+=("./${file}")
    fi
  done <"${manifest}"
  rm -f -- "${manifest}"
  trap - EXIT

  if ((${#scripts[@]} == 0)); then
    return 0
  fi

  case ${mode} in
    format-check) shfmt -d "${scripts[@]}" ;;
    format-fix) shfmt -w "${scripts[@]}" ;;
    lint-check) shellcheck --enable=all --severity=style "${scripts[@]}" ;;
    fix)
      shfmt -w "${scripts[@]}"
      shellcheck --enable=all --severity=style "${scripts[@]}"
      ;;
    *)
      printf 'Unknown Shell quality task: %s\n' "${mode}" >&2
      return 2
      ;;
  esac
)

main "$@"
