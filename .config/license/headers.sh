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

main() {
  local mode=${1:?Expected apply or check}
  case $mode in
    apply|check) ;;
    *) printf 'Unknown license header command: %s\n' "$mode" >&2; exit 2 ;;
  esac

  local template=.config/license/gpl-header.txt
  local -a files=()
  local path comment lines status git_output git_pid
  exec {git_output}< <(git ls-files -z --cached --others --exclude-standard --deduplicate -- '*.go' '*.sh')
  git_pid=$!
  # Read paths directly from Git so spaces and other special characters are preserved.
  while IFS= read -r -d '' path; do
    if [[ -f $path && ! -L $path ]]; then
      files+=("$path")
    fi
  done <&"$git_output"
  exec {git_output}<&-
  wait "$git_pid"

  if [[ $mode == apply && ${#files[@]} -gt 0 ]]; then
    addlicense -f "$template" -- "${files[@]}"
  fi

  lines=$(wc -l < "$template")
  status=0
  for path in "${files[@]}"; do
    case $path in
      *.go) comment=// ;;
      *.sh) comment='#' ;;
    esac

    if ! cmp -s \
      <(awk -v prefix="$comment" '{ print prefix (length ? " " $0 : "") }' "$template") \
      <(awk -v lines="$lines" 'NR == 1 && /^#!/ { next } { print; if (++count == lines) exit }' "$path"); then
      printf '%s: expected the complete GPL notice at the top of the file\n' "$path" >&2
      status=1
    fi
  done
  exit "$status"
}

main "$@"
