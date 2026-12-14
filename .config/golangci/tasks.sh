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

format() {
  local diagnostics status=0
  diagnostics=$(mktemp)
  golangci-lint fmt --color never -c .config/golangci/format.yml "$@" 2>"$diagnostics" || status=$?
  cat "$diagnostics" >&2
  if grep -Eq '\((gofumpt|goimports|golines)\) formatting file' "$diagnostics"; then
    status=1
  fi
  rm -f "$diagnostics"
  return "$status"
}

lint() {
  golangci-lint run -c .config/golangci/lint.yml "$@" ./...
}

format_check() {
  printf '%s\n' 'Formatters: gofumpt, goimports, golines'
  format --diff .
}

format_fix() {
  format . && format_check
}

lint_fix() {
  local status=0
  lint --fix || status=$?
  if (( status != 0 && status != 10 )); then
    return "$status"
  fi
  lint
}

check() {
  local format_status=0 lint_status=0
  format_check || format_status=$?
  lint || lint_status=$?
  if (( lint_status != 0 )); then
    return "$lint_status"
  fi
  return "$format_status"
}

fix() {
  local status=0
  format_fix || return "$?"
  lint_fix || status=$?
  if (( status != 0 && status != 10 )); then
    return "$status"
  fi
  format_fix || return "$?"
  check
}

case "${1:-}" in
  format-check) format_check ;;
  format-fix) format_fix ;;
  lint-check) lint ;;
  lint-fix) lint_fix ;;
  check) check ;;
  fix) fix ;;
  security-check) govulncheck ./... ;;
  *) printf 'Unknown Go quality task: %s\n' "${1:-}" >&2; exit 2 ;;
esac
