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

# shellcheck disable=SC2154
run_go_formatters() (
  local diagnostics status=0

  diagnostics=$(mktemp)

  trap 'rm -f -- "$diagnostics"' EXIT

  golangci-lint \
    fmt \
    --color \
    never \
    -c \
    "${GO_FORMAT_CONFIG}" \
    "$@" 2>"${diagnostics}" || status=$?

  cat "${diagnostics}" >&2

  if grep \
    -Eq \
    '\((gofumpt|goimports|golines)\) formatting file' \
    "${diagnostics}"; then
    status=1
  fi

  return "${status}"
)

# shellcheck disable=SC2154
style() {
  go run "${GO_STYLE_TOOL}" "$@" || return "$?"

  (cd -- "${GO_STYLE_TOOL}" && go run . "$@")
}

list_go_sources() {
  local workspace=$1

  git \
    ls-files \
    -z \
    --cached \
    --others \
    --exclude-standard \
    --deduplicate \
    -- \
    '*.go' >"${workspace}/paths"
}

copy_go_source() {
  local source_path=$1 workspace=$2

  if [[ -f ${source_path} && ! -L ${source_path} ]]; then
    cp \
      --parents \
      -- \
      "${source_path}" \
      "${workspace}"
  fi
}

prepare_format_workspace() {
  local workspace=$1 source_path

  list_go_sources "${workspace}"

  while IFS= read \
    -r \
    -d \
    '' \
    source_path; do
    copy_go_source "${source_path}" "${workspace}"
  done <"${workspace}/paths"

  cp \
    --parents \
    go.mod \
    go.sum \
    "${GO_FORMAT_CONFIG}" \
    "${workspace}"
}

format_workspace() (
  cd -- "$1" || exit "$?"

  unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE

  git init -q || exit "$?"

  style lists fix

  run_go_formatters . ./.tools/gostyle ./.tools/shellstyle

  style lists fix

  style spacing fix

  style lists check
)

apply_formatted_file() {
  local source_path=$1 workspace=$2 comparison_status=0

  cmp \
    -s \
    -- \
    "${source_path}" \
    "${workspace}/${source_path}" || comparison_status=$?

  if ((comparison_status == 0)); then
    return 0
  fi

  if ((comparison_status != 1)); then
    printf 'Cannot compare %s with its formatted copy\n' "${source_path}" >&2

    return "${comparison_status}"
  fi

  cat -- "${workspace}/${source_path}" >"${source_path}"
}

compare_formatted_file() {
  local source_path=$1 workspace=$2

  diff \
    -u \
    --label \
    "${source_path}" \
    --label \
    "${source_path}" \
    -- \
    "${source_path}" \
    "${workspace}/${source_path}"
}

process_formatted_file() {
  local mode=$1 source_path=$2 workspace=$3

  if [[ ${mode} == fix ]]; then
    apply_formatted_file "${source_path}" "${workspace}"

    return "$?"
  fi

  compare_formatted_file "${source_path}" "${workspace}"
}

report_or_apply_formatting() {
  local mode=$1 workspace=$2 source_path status changed=0

  while IFS= read \
    -r \
    -d \
    '' \
    source_path; do
    [[ -f ${workspace}/${source_path} ]] || continue

    if process_formatted_file "${mode}" "${source_path}" "${workspace}"; then
      continue
    else
      status=$?
    fi

    if ((status == 1)); then
      changed=1

      continue
    fi

    return "${status}"
  done <"${workspace}/paths"

  return "${changed}"
}

format_tree() (
  local mode=$1 workspace

  workspace=$(mktemp -d) || return "$?"

  trap 'rm -rf -- "$workspace"' EXIT

  prepare_format_workspace "${workspace}"

  format_workspace "${workspace}"

  report_or_apply_formatting "${mode}" "${workspace}"
)

format_check() {
  format_tree check
}

format_fix() {
  format_tree fix

  format_check
}
