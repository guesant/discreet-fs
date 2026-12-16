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

collect_scripts() {
  local manifest=$1 file

  git \
    ls-files \
    --cached \
    --others \
    --exclude-standard \
    --deduplicate \
    -z \
    -- \
    '*.sh' \
    '*.command' >"${manifest}"

  while IFS= read \
    -r \
    -d \
    '' \
    file; do
    if [[ -f ${file} && ! -L ${file} ]]; then
      scripts+=("./${file}")
    fi
  done <"${manifest}"
}

dispatch() {
  local mode=$1 project_root=$2 shellstyle_binary=$3

  shift 3

  if ((${#scripts[@]} == 0)); then
    return 0
  fi

  case ${mode} in
    format-check | format-fix | fix)
      format_scripts "${mode}" "${project_root}" "${shellstyle_binary}"
      ;;
    style-check)
      build_shellstyle "${project_root}" "${shellstyle_binary}"

      "${shellstyle_binary}" "${scripts[@]}"
      ;;
    lint-check)
      lint_scripts
      ;;
    *)
      printf 'Unknown Shell quality task: %s\n' "${mode}" >&2

      return 2
      ;;
  esac
}

format_scripts() {
  local mode=$1 project_root=$2 shellstyle_binary=$3

  if [[ ${mode} == format-check ]]; then
    shfmt -d "${scripts[@]}"

    return
  fi

  shfmt -w "${scripts[@]}"

  build_shellstyle "${project_root}" "${shellstyle_binary}"

  "${shellstyle_binary}" --fix "${scripts[@]}"

  if [[ ${mode} == fix ]]; then
    lint_scripts
  fi
}

build_shellstyle() {
  local project_root=$1 shellstyle_binary=$2

  go \
    -C \
    "${project_root}" \
    build \
    -o \
    "${shellstyle_binary}" \
    ./.tools/shellstyle
}

lint_scripts() {
  shellcheck \
    --external-sources \
    --enable=all \
    --severity=style \
    "${scripts[@]}"
}

main() {
  local mode=${1:-} project_root

  local manifest shellstyle_binary

  project_root=$(cd -- "${BASH_SOURCE[0]%/*}/../.." && pwd)

  manifest=$(mktemp)

  shellstyle_binary=$(mktemp)

  scripts=()

  trap 'rm -f -- "${manifest:-}" "${shellstyle_binary:-}"' EXIT

  collect_scripts "${manifest}"

  dispatch "${mode}" "${project_root}" "${shellstyle_binary}"
}

main "$@"
