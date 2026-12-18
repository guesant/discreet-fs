#!/usr/bin/env bash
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

# shellcheck source=.config/moon/task-functions.sh
. .config/moon/task-functions.sh

validate_arguments() {
  local command=$1

  shift

  if [[ ${command} == --help ]]; then
    usage

    return 3
  fi

  if [[ ${command} == -h ]]; then
    usage

    return 3
  fi

  if [[ ${command} == -* ]]; then
    return 1
  fi

  validate_builtin_arguments "${command}" "$@"
}

validate_builtin_arguments() {
  local command=$1

  shift

  case ${command} in
    clean | test | mod-tidy)
      (($# == 0))
      ;;
    exec)
      if [[ $# != 1 ]]; then
        return 1
      fi

      [[ -n $1 ]]
      ;;
    *)
      return 0
      ;;
  esac
}

dispatch_special_task() {
  local command=$1

  shift

  case ${command} in
    mod-tidy)
      run_task \
        go \
        mod \
        tidy \
        -diff
      ;;
    exec)
      run_task \
        /bin/bash \
        -c \
        "$1"
      ;;
    run)
      run_task \
        bash \
        .config/lima/guest-run.sh \
        "$@"
      ;;
    test)
      run_task \
        bash \
        .config/lima/guest-check.sh \
        test
      ;;
    *)
      return 2
      ;;
  esac
}

dispatch_task() {
  local command=$1

  shift

  if [[ ${command} == check || ${command} == workflow-lint ]]; then
    run_audit_task "${command}" "$@"

    return
  fi

  if [[ ${command} == clean ]]; then
    run_task \
      bash \
      .config/lima/guest-clean.sh

    return
  fi

  # shellcheck disable=SC2310 # This predicate has no fallible side effects.
  if is_builtin_task "${command}"; then
    dispatch_special_task "${command}" "$@"

    return
  fi

  run_task \
    moon \
    run \
    "${command}" \
    "$@"
}

is_builtin_task() {
  local command=$1

  case ${command} in
    test | run | exec | mod-tidy)
      return 0
      ;;
    *)
      return 1
      ;;
  esac
}

run_task_entry() {
  local command=$1 validation_status=0

  shift

  # shellcheck disable=SC2310
  validate_arguments "${command}" "$@" || validation_status=$?

  if ((validation_status == 3)); then
    return
  fi

  if ((validation_status != 0)); then
    usage >&2

    return 2
  fi

  local directory

  directory=$(dirname -- "${BASH_SOURCE[0]}")

  cd -- "${directory}"

  dispatch_task "${command}" "$@"
}

main() {
  local command=${1:---help}

  if (($#)); then
    shift
  fi

  run_task_entry "${command}" "$@"
}

main "$@"
