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

# shellcheck source=.config/lima/toolchain.env
. .config/lima/toolchain.env

# shellcheck source=.config/lima/ci-functions.sh
. .config/lima/ci-functions.sh

readonly INSTANCE_NAME=discreetfs-ci

readonly GUEST_ENV_SCRIPT=.config/lima/guest-env.sh

readonly GUEST_CHECK_SCRIPT=.config/lima/guest-check.sh

readonly LIMA_TEMPLATE=.config/lima/debian.yaml

readonly LIMA_INSTALL_SUBDIRECTORY=lima

readonly LIMA_ARCHIVE_NAME=lima.tar.gz

prepare_guest() {
  local limactl=$1 workspace=$2 lima_directory=$3

  local archive="${lima_directory}/../${LIMA_ARCHIVE_NAME}"

  sudo apt-get update

  sudo \
    apt-get \
    install \
    -y \
    --no-install-recommends \
    acl \
    qemu-system-x86 \
    qemu-utils \
    ovmf

  # Lima selects KVM when present, even if the runner cannot open it.
  if [[ -c /dev/kvm && (! -r /dev/kvm || ! -w /dev/kvm) ]]; then
    sudo \
      setfacl \
      -m \
      "u:${EUID}:rw" \
      /dev/kvm
  fi

  install_lima "${lima_directory}" "${archive}"

  local start_status log

  "${limactl}" \
    start \
    --tty=false \
    --name="${INSTANCE_NAME}" \
    --mount-only="${workspace}:w" \
    "${LIMA_TEMPLATE}" || report_start_failure "$?" "${INSTANCE_NAME}"

  "${limactl}" \
    shell \
    --workdir="${workspace}" \
    "${INSTANCE_NAME}" \
    -- \
    bash \
    "${GUEST_ENV_SCRIPT}" \
    prepare </dev/null
}

exec_guest() {
  exec \
    "${limactl}" \
    shell \
    --workdir="${workspace}" \
    "${INSTANCE_NAME}" \
    -- \
    bash \
    "${GUEST_ENV_SCRIPT}" \
    exec \
    "$@"
}

run_check() {
  if (($# != 1)); then
    printf 'Expected run <check>\n' >&2

    return 2
  fi

  if [[ $1 == check ]]; then
    exec_guest \
      bash \
      "${GUEST_CHECK_SCRIPT}" \
      "$1" <<<"${ZIZMOR_GITHUB_TOKEN:-}"

    return
  fi

  exec_guest \
    bash \
    "${GUEST_CHECK_SCRIPT}" \
    "$1"
}

run_exec() {
  if [[ ${1:-} != -- || $# -lt 2 ]]; then
    printf 'Expected exec -- <command> [args...]\n' >&2

    return 2
  fi

  shift

  exec_guest "$@"
}

dispatch() {
  local action=$1

  shift

  case ${action} in
    prepare)
      prepare_guest \
        "${limactl}" \
        "${workspace}" \
        "${lima_directory}"
      ;;
    run)
      run_check "$@"
      ;;
    exec)
      run_exec "$@"
      ;;
    *)
      printf \
        'Expected prepare, run <check>, or exec -- <command> [args...]\n' \
        >&2

      return 2
      ;;
  esac
}

main() {
  local runner_directory=${RUNNER_TEMP:?Expected runner directory}

  local workspace=${GITHUB_WORKSPACE:?Expected GitHub Actions workspace}

  local lima_directory="${runner_directory}/${LIMA_INSTALL_SUBDIRECTORY}"

  local limactl="${lima_directory}/bin/limactl"

  dispatch "${1:-prepare}" "${@:2}"
}

main "$@"
