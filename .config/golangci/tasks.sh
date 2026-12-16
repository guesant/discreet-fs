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

. .config/golangci/format-tasks.sh

lint_check() {
  local spacing_status=0 lint_status=0

  # Both formatter invocations explicitly propagate failures.
  # shellcheck disable=SC2310
  style spacing check || spacing_status=${LINT_FINDINGS}

  "${GO_LINTER[@]}" ./... ./.tools/gostyle ./.tools/shellstyle || lint_status=$?

  if ((lint_status != 0)); then
    return "${lint_status}"
  fi

  return "${spacing_status}"
}

lint_fix() {
  local lint_status=0

  style spacing fix

  "${GO_LINTER[@]}" \
    --fix \
    ./... \
    ./.tools/gostyle \
    ./.tools/shellstyle || lint_status=$?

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

dispatch_format_task() {
  case ${1} in
    format-check)
      format_check
      ;;
    format-fix)
      format_fix
      ;;
    *)
      exit 2
      ;;
  esac
}

dispatch_lint_task() {
  case ${1} in
    lint-check)
      lint_check
      ;;
    lint-fix)
      lint_fix
      ;;
    *)
      exit 2
      ;;
  esac
}

dispatch_full_task() {
  case ${1} in
    check)
      check
      ;;
    fix)
      fix
      ;;
    *)
      exit 2
      ;;
  esac
}

main() {
  case "${1:-}" in
    format-check | format-fix)
      dispatch_format_task "$1"
      ;;
    lint-check | lint-fix)
      dispatch_lint_task "$1"
      ;;
    check | fix)
      dispatch_full_task "$1"
      ;;
    security-check)
      govulncheck ./...
      ;;
    *)
      printf 'Unknown Go quality task: %s\n' "${1:-}" >&2

      exit 2
      ;;
  esac
}

main "$@"
