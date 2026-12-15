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

usage() {
  cat <<'HELP'
Usage: ./dev-host.sh COMMAND

  start              Start or create the development VM
  stop               Shut down the development VM
  restart            Restart the running development VM
  logs [--follow]    Show host agent and serial logs
  shell              Open an interactive shell in the guest
  exec 'COMMAND'     Run a Bash command in the guest
  cmd:install        Install the pinned development tools (also called setup)
  cmd:TASK           Run a Moon task in the guest
  cmd:mod-tidy       Check whether go.mod and go.sum are tidy
  build              Build DiscreetFS in the guest
  run [ARGS...]      Build and run DiscreetFS in the guest
  test               Run the Go tests in the guest
  --help             Show this help

Examples:
  ./dev-host.sh exec 'echo hello'
  ./dev-host.sh run --help
  ./dev-host.sh cmd:verify
HELP
  printf '\nMoon tasks:\n'
  printf '  %s\n' "${moon_tasks[@]}"
}

readonly -a moon_tasks=(
  build check verify fix format-check format-fix lint-check lint-fix
  shell-format-check shell-format-fix shell-lint shell-fix shell-test
  workflow-lint repository-quality security-check license-check license-apply
)

start_vm() {
  local instances
  instances=$(limactl list --quiet)
  if grep -Fxq -- "${instance}" <<<"${instances}"; then
    limactl start --tty=false "${instance}"
  else
    limactl start --tty=false --name="${instance}" \
      --mount-only="${checkout}:w" "${checkout}/.config/lima/ubuntu.yaml"
  fi
}

show_logs() {
  local directory path
  local -a files=()
  directory=$(limactl list "${instance}" --format '{{.Dir}}')
  for path in "${directory}"/ha.{stdout,stderr}.log "${directory}"/serial*.log; do
    if [[ -f ${path} ]]; then
      files+=("${path}")
    fi
  done
  if ((${#files[@]} == 0)); then
    printf 'No Lima logs found for %s\n' "${instance}" >&2
    return 1
  fi
  exec tail -n 100 "$@" -- "${files[@]}"
}

guest() {
  exec limactl shell --workdir="${checkout}" "${instance}" -- "$@"
}

prepare_guest() {
  limactl shell --workdir="${checkout}" "${instance}" -- /bin/bash -lc \
    'mkdir -p .cache/moon && mise trust && mise install' </dev/null >&2
}

is_moon_task() {
  local task
  for task in "${moon_tasks[@]}"; do
    if [[ $1 == "${task}" ]]; then
      return 0
    fi
  done
  return 1
}

run_audit_task() {
  local token=${ZIZMOR_GITHUB_TOKEN:-}
  if [[ -z ${token} ]] && command -v gh >/dev/null; then
    token=$(gh auth token) || token=
  fi
  if [[ -z ${token} || ${token} == *$'\n'* ]]; then
    printf 'Set ZIZMOR_GITHUB_TOKEN or authenticate with gh auth login.\n' >&2
    return 1
  fi

  printf '%s\n' "${token}" |
    guest /bin/bash -lc 'IFS= read -r ZIZMOR_GITHUB_TOKEN &&
      export ZIZMOR_GITHUB_TOKEN &&
      exec mise exec -- moon run "discreetfs:$1"' bash "$1"
}

main() {
  local command=${1:---help}
  if (($#)); then
    shift
  fi

  case ${command} in
    start | stop | restart | shell | setup | build | test | cmd:install | cmd:mod-tidy | --help | -h) (($# == 0)) || command=invalid ;;
    logs) (($# == 0)) || { (($# == 1)) && [[ $1 == --follow ]]; } || command=invalid ;;
    exec) (($# == 1)) && [[ -n $1 ]] || command=invalid ;;
    run) ;;
    cmd:*)
      # Task membership is a predicate with no fallible operations.
      # shellcheck disable=SC2310
      if (($# != 0)) || ! is_moon_task "${command#cmd:}"; then
        command=invalid
      fi
      ;;
    *) command=invalid ;;
  esac

  case ${command} in
    --help | -h)
      usage
      return
      ;;
    invalid)
      usage >&2
      return 2
      ;;
    *) ;;
  esac

  if ! command -v limactl >/dev/null; then
    printf 'Install Lima and ensure limactl is on PATH.\n' >&2
    return 127
  fi

  local checkout instance=discreetfs-dev-mise
  checkout=$(cd -- "$(dirname -- "${BASH_SOURCE[0]}")" && pwd -P)
  case ${command} in
    start) start_vm ;;
    restart) limactl restart "${instance}" ;;
    stop) exec limactl stop "${instance}" ;;
    logs) show_logs "$@" ;;
    *) ;;
  esac

  prepare_guest

  case ${command} in
    start | restart | setup | cmd:install) ;;
    cmd:check | cmd:workflow-lint) run_audit_task "${command#cmd:}" ;;
    cmd:mod-tidy) guest mise exec -- go mod tidy -diff ;;
    cmd:*) guest mise exec -- moon run "discreetfs:${command#cmd:}" ;;
    shell) guest ;;
    exec) guest /bin/bash -lc "$1" ;;
    build) guest mise exec -- moon run discreetfs:build ;;
    run)
      guest /bin/bash -lc 'mise exec -- moon run discreetfs:build && exec .build/discreetfs "$@"' bash "$@"
      ;;
    test) guest mise exec -- go test ./... ./.tools/gostyle ;;
    *) return 2 ;;
  esac
}

main "$@"
