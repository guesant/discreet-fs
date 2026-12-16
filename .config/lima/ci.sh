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

readonly LIMA_REPOSITORY=lima-vm/lima
readonly LIMA_VERSION=v2.3.1
readonly LIMA_SHA256=7689effbf7725295236084c620d8f6c53e3a5a8d262f14c92fd2e19459e51f13
readonly LIMA_URL="https://github.com/${LIMA_REPOSITORY}/releases/download/${LIMA_VERSION}/lima-${LIMA_VERSION#v}-Linux-x86_64.tar.gz"
readonly INSTANCE_NAME=discreetfs-ci
readonly GUEST_ENV_SCRIPT=.config/lima/guest-env.sh
readonly GUEST_CHECK_SCRIPT=.config/lima/guest-check.sh
readonly LIMA_TEMPLATE=.config/lima/debian.yaml
readonly LIMA_INSTALL_SUBDIRECTORY=lima
readonly LIMA_ARCHIVE_NAME=lima.tar.gz

install_lima() {
  local install_directory=$1 archive=$2

  curl \
    --fail --silent --show-error --location --retry 3 \
    --output "${archive}" "${LIMA_URL}"
  printf '%s  %s\n' "${LIMA_SHA256}" "${archive}" | sha256sum --check
  mkdir -p -- "${install_directory}"
  tar --extract --gzip --file "${archive}" --directory "${install_directory}"
}

prepare_guest() {
  local limactl=$1 workspace=$2 lima_directory=$3 archive=$4

  sudo apt-get update
  sudo apt-get install -y --no-install-recommends acl qemu-system-x86 qemu-utils ovmf
  # Lima selects KVM when the device exists, even if the runner cannot open it.
  if [[ -c /dev/kvm && (! -r /dev/kvm || ! -w /dev/kvm) ]]; then
    sudo setfacl -m "u:${EUID}:rw" /dev/kvm
  fi
  install_lima "${lima_directory}" "${archive}"

  local start_status log
  "${limactl}" start \
    --tty=false \
    --name="${INSTANCE_NAME}" \
    --mount-only="${workspace}:w" \
    "${LIMA_TEMPLATE}" || {
      start_status=$?
      for log in "${LIMA_HOME:-${HOME}/.lima}/${INSTANCE_NAME}"/ha.stderr.log \
        "${LIMA_HOME:-${HOME}/.lima}/${INSTANCE_NAME}"/serial*.log; do
        if [[ -f ${log} ]]; then
          printf '\n%s\n' "${log}" >&2
          tail -n 80 -- "${log}" >&2
        fi
      done
      return "${start_status}"
    }

  "${limactl}" shell --workdir="${workspace}" "${INSTANCE_NAME}" -- \
    bash "${GUEST_ENV_SCRIPT}" prepare </dev/null
}

exec_guest() {
  exec "${limactl}" shell --workdir="${workspace}" "${INSTANCE_NAME}" -- \
    bash "${GUEST_ENV_SCRIPT}" exec "$@"
}

main() {
  local runner_directory=${RUNNER_TEMP:?Expected GitHub Actions runner directory}
  local workspace=${GITHUB_WORKSPACE:?Expected GitHub Actions workspace}
  local lima_directory="${runner_directory}/${LIMA_INSTALL_SUBDIRECTORY}"
  local limactl="${lima_directory}/bin/limactl"

  case ${1:-prepare} in
    prepare)
      prepare_guest "${limactl}" "${workspace}" "${lima_directory}" "${runner_directory}/${LIMA_ARCHIVE_NAME}"
      ;;
    run)
      if (($# != 2)); then
        printf 'Expected run <check>\n' >&2
        return 2
      fi
      if [[ $2 == check ]]; then
        exec_guest bash "${GUEST_CHECK_SCRIPT}" "$2" <<<"${ZIZMOR_GITHUB_TOKEN:-}"
      else
        exec_guest bash "${GUEST_CHECK_SCRIPT}" "$2"
      fi
      ;;
    exec)
      shift
      if [[ ${1:-} != -- ]] || (($# < 2)); then
        printf 'Expected exec -- <command> [args...]\n' >&2
        return 2
      fi
      shift
      exec_guest "$@"
      ;;
    *)
      printf 'Expected prepare, run <check>, or exec -- <command> [args...]\n' >&2
      return 2
      ;;
  esac
}

main "$@"
