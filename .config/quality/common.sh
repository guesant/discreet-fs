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

collect_tool_files() {
  local manifest=$1

  shift

  git \
    ls-files \
    -z \
    --cached \
    --others \
    --exclude-standard \
    --deduplicate \
    -- \
    "$@" >"${manifest}"
}

run_tool_on_files() {
  local tool=$1 manifest=$2 path

  shift 2

  local -a files=()

  while IFS= read \
    -r \
    -d \
    '' \
    path; do
    if [[ -f ${path} ]]; then
      files+=("${path}")
    fi
  done <"${manifest}"

  if ((${#files[@]} == 0)); then
    printf '%s skipped: no applicable files\n' "${tool}"

    return
  fi

  "${tool}" "$@" "${files[@]}"
}

check_files() (
  local tool=$1

  local manifest_directory

  manifest_directory=$(mktemp -d)

  trap 'rm -rf -- "${manifest_directory}"' EXIT

  shift

  local -a selectors=()

  while [[ $1 != -- ]]; do
    selectors+=("$1")

    shift
  done

  shift

  collect_tool_files "${manifest_directory}/files" "${selectors[@]}"

  run_tool_on_files "${tool}" "${manifest_directory}/files" "$@"
)
