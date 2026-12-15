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
export GOTOOLCHAIN=local GOFLAGS=-mod=readonly
unset GOFUMPT_SPLIT_LONG_LINES

readonly GO_FORMAT_CONFIG=.config/golangci/format.yml
readonly GO_LINT_CONFIG=.config/golangci/lint.yml
readonly GO_STYLE_TOOL=./.tools/gostyle
readonly TASK_SCRIPT=${BASH_SOURCE[0]}
readonly LINT_FINDINGS=10
readonly -a GO_LINTER=(golangci-lint run -c "${GO_LINT_CONFIG}")

run_go_formatters() (
  local diagnostics status=0
  diagnostics=$(mktemp)
  trap 'rm -f -- "$diagnostics"' EXIT
  golangci-lint fmt --color never -c "${GO_FORMAT_CONFIG}" "$@" 2>"${diagnostics}" || status=$?
  cat "${diagnostics}" >&2
  if grep -Eq '\((gofumpt|goimports|golines)\) formatting file' "${diagnostics}"; then
    status=1
  fi
  return "${status}"
)

style() {
  go run "${GO_STYLE_TOOL}" "$@" || return "$?"
  (cd -- "${GO_STYLE_TOOL}" && go run . "$@")
}

prepare_format_workspace() {
  local workspace=$1 source_path
  git ls-files -z --cached --others --exclude-standard --deduplicate -- '*.go' >"${workspace}/paths" || return "$?"

  while IFS= read -r -d '' source_path; do
    if [[ -f ${source_path} && ! -L ${source_path} ]]; then
      cp --parents -- "${source_path}" "${workspace}" || return "$?"
    fi
  done <"${workspace}/paths"

  cp --parents go.mod go.sum "${GO_FORMAT_CONFIG}" "${workspace}"
}

format_workspace() (
  cd -- "$1" || exit "$?"
  unset GIT_DIR GIT_WORK_TREE GIT_INDEX_FILE
  git init -q || exit "$?"

  style lists fix
  run_go_formatters . ./.tools/gostyle
  style lists fix
  style spacing fix
  style lists check
)

report_or_apply_formatting() {
  local mode=$1 workspace=$2 source_path comparison_status
  local changed=0

  while IFS= read -r -d '' source_path; do
    [[ -f ${workspace}/${source_path} ]] || continue

    if [[ ${mode} == fix ]]; then
      cmp -s -- "${source_path}" "${workspace}/${source_path}" && continue
      comparison_status=$?
      if ((comparison_status != 1)); then
        printf 'Cannot compare %s with its formatted copy\n' "${source_path}" >&2
        return "${comparison_status}"
      fi
      cat -- "${workspace}/${source_path}" >"${source_path}" || return "$?"
      continue
    fi

    comparison_status=0
    diff -u --label "${source_path}" --label "${source_path}" \
      -- "${source_path}" "${workspace}/${source_path}" || comparison_status=$?
    case ${comparison_status} in
      0) ;;
      1) changed=1 ;;
      *) return "${comparison_status}" ;;
    esac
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

lint_check() {
  local spacing_status=0 lint_status=0

  # Both formatter invocations explicitly propagate failures.
  # shellcheck disable=SC2310
  style spacing check || spacing_status=${LINT_FINDINGS}
  "${GO_LINTER[@]}" ./... ./.tools/gostyle || lint_status=$?

  if ((lint_status != 0)); then
    return "${lint_status}"
  fi
  return "${spacing_status}"
}

lint_fix() {
  local lint_status=0

  style spacing fix
  "${GO_LINTER[@]}" --fix ./... ./.tools/gostyle || lint_status=$?
  if ((lint_status != 0 && lint_status != LINT_FINDINGS)); then
    return "${lint_status}"
  fi

  style spacing fix
  lint_check
}

check() {
  local format_status=0 lint_status=0

  bash "${TASK_SCRIPT}" format-check || format_status=$?
  bash "${TASK_SCRIPT}" lint-check || lint_status=$?

  if ((lint_status != 0)); then
    return "${lint_status}"
  fi
  return "${format_status}"
}

fix() {
  local lint_status=0

  format_fix
  bash "${TASK_SCRIPT}" lint-fix || lint_status=$?
  if ((lint_status != 0 && lint_status != LINT_FINDINGS)); then
    return "${lint_status}"
  fi

  format_fix
  check
}

main() {
  case "${1:-}" in
    format-check) format_check ;;
    format-fix) format_fix ;;
    lint-check) lint_check ;;
    lint-fix) lint_fix ;;
    check) check ;;
    fix) fix ;;
    security-check) govulncheck ./... ;;
    *)
      printf 'Unknown Go quality task: %s\n' "${1:-}" >&2
      exit 2
      ;;
  esac
}

main "$@"
