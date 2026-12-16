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

validate_mode() {
  local mode=$1

  case ${mode} in
    apply | check) ;;
    *)
      printf 'Unknown license header command: %s\n' "${mode}" >&2

      return 2
      ;;
  esac
}

collect_files() {
  local manifest=$1 path

  git \
    ls-files \
    -z \
    --cached \
    --others \
    --exclude-standard \
    --deduplicate \
    -- \
    '*.go' \
    '*.sh' >"${manifest}"

  while IFS= read \
    -r \
    -d \
    '' \
    path; do
    if [[ -f ${path} && ! -L ${path} ]]; then
      files+=("${path}")
    fi
  done <"${manifest}"
}

check_file_header() {
  local path=$1 comment=$2 lines=$3

  local expected_header actual_header

  expected_header=$(awk \
    -v \
    prefix="${comment}" \
    '{ print prefix (length ? " " $0 : "") }' \
    "${template}")

  actual_header=$(awk \
    -v \
    lines="${lines}" \
    'NR == 1 && /^#!/ { next } { print; if (++count == lines) exit }' \
    "./${path}")

  if [[ ${expected_header} != "${actual_header}" ]]; then
    printf \
      '%s: expected the complete GPL notice at the top of the file\n' \
      "${path}" >&2

    return 1
  fi
}

check_headers() {
  local template=$1 lines path comment status=0

  lines=$(wc -l <"${template}")

  for path in "${files[@]}"; do
    case ${path} in
      *.go)
        comment=//
        ;;
      *.sh)
        comment='#'
        ;;
      *)
        continue
        ;;
    esac

    # shellcheck disable=SC2310
    # Continue checking files to report all missing headers.
    check_file_header "${path}" "${comment}" "${lines}" ||
      status=1
  done

  return "${status}"
}

main() (
  local mode=${1:?Expected apply or check}

  local template=.config/license/gpl-header.txt

  local manifest

  local -a files=()

  validate_mode "${mode}"

  manifest=$(mktemp)

  trap 'rm -f -- "${manifest}"' EXIT

  collect_files "${manifest}"

  if [[ ${mode} == apply && ${#files[@]} -gt 0 ]]; then
    addlicense \
      -f \
      "${template}" \
      -- \
      "${files[@]}"
  fi

  check_headers "${template}"
)

main "$@"
