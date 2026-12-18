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

# shellcheck source=.config/lima/host-functions.sh
. .config/lima/host-functions.sh

if [[ -e /run/lima-boot-done || -S /run/lima-guestagent.sock ]]; then
  printf '%s\n' 'host.sh runs on the host.' \
    'Run development commands directly inside the Lima guest.' >&2

  exit 1
fi

usage() {
  printf \
    '%s\n' \
    'Usage: ./host.sh {start|stop|restart|logs|shell|setup|exec}' \
    'Use logs [--follow] or exec -- COMMAND [ARGS...].'
}

validate_logs_arguments() {
  if [[ $# -gt 1 ]]; then
    return 2
  fi

  if [[ $# -eq 1 && $1 != --follow ]]; then
    return 2
  fi
}

validate_exec_arguments() {
  if [[ $# -lt 2 ]]; then
    return 2
  fi

  if [[ $1 != -- ]]; then
    return 2
  fi
}

validate_command() {
  local command=$1

  shift

  case ${command} in
    start | stop | restart | shell | setup)
      if [[ $# != 0 ]]; then
        return 2
      fi
      ;;
    logs)
      validate_logs_arguments "$@"
      ;;
    exec)
      validate_exec_arguments "$@"
      ;;
    *)
      usage >&2

      return 1
      ;;
  esac
}

initialize_host_context() {
  local directory

  directory=$(dirname -- "${BASH_SOURCE[0]}")

  checkout=$(cd -- "${directory}" && pwd -P)
}

show_help_if_requested() {
  local command=$1

  if [[ ${command} == --help || ${command} == -h ]]; then
    usage

    return 0
  fi

  return 1
}

require_lima() {
  if command -v limactl >/dev/null; then
    return 0
  fi

  printf 'Install Lima and ensure limactl is on PATH.\n' >&2

  return 127
}

start_or_restart() {
  local action=$1 checkout=$2 instance=$3

  if [[ ${action} == start ]]; then
    start_vm "${checkout}" "${instance}"
  else
    limactl restart "${instance}"
  fi

  prepare_guest "${checkout}" "${instance}"
}

dispatch_vm_command() {
  local command=$1

  case ${command} in
    start | restart)
      start_or_restart "${command}" "${checkout}" "${instance}"
      ;;
    stop)
      exec limactl stop "${instance}"
      ;;
    setup)
      prepare_guest "${checkout}" "${instance}"
      ;;
    shell)
      prepare_guest "${checkout}" "${instance}"

      exec_guest \
        "${checkout}" \
        "${instance}" \
        /usr/bin/fish \
        --interactive \
        --init-command \
        'mise activate fish | source'
      ;;
    *)
      return 2
      ;;
  esac
}

dispatch_remote_command() {
  local command=$1

  shift

  case ${command} in
    logs)
      show_logs "${instance}" "$@"
      ;;
    exec)
      shift

      start_vm "${checkout}" "${instance}"

      prepare_guest "${checkout}" "${instance}"

      exec_guest "${checkout}" "${instance}" "$@"
      ;;
    *)
      return 2
      ;;
  esac
}

dispatch_command() {
  local command=$1

  shift

  if [[ ${command} == logs || ${command} == exec ]]; then
    dispatch_remote_command "${command}" "$@"

    return
  fi

  dispatch_vm_command "${command}"
}

main() {
  local command=${1:---help}

  if (($#)); then
    shift
  fi

  # shellcheck disable=SC2310 # Help selection is intentionally a status result.
  if show_help_if_requested "${command}"; then
    return
  fi

  # shellcheck disable=SC2310
  if ! validate_command "${command}" "$@"; then
    return 2
  fi

  # shellcheck disable=SC2310 # Missing Lima is returned to the caller.
  require_lima || return "$?"

  local checkout instance=discreetfs-dev-debian13

  initialize_host_context

  dispatch_command "${command}" "$@"
}

main "$@"
