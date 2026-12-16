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

start_vm() {
  local checkout=$1 instance=$2

  local instances

  instances=$(limactl list --quiet)

  if grep -Fxq -- "${instance}" <<<"${instances}"; then
    limactl start --tty=false "${instance}"

    return
  fi

  limactl \
    start \
    --tty=false \
    --name="${instance}" \
    --mount-only="${checkout}:w" \
    "${checkout}/.config/lima/debian.yaml"
}

collect_log_files() {
  local directory=$1 path

  local -a patterns=()

  patterns+=("${directory}"/ha.{stdout,stderr}.log)

  patterns+=("${directory}"/serial*.log)

  for path in "${patterns[@]}"; do
    if [[ -f ${path} ]]; then
      files+=("${path}")
    fi
  done
}

show_logs() {
  local instance=$1

  shift

  local directory

  local -a files=()

  directory=$(limactl \
    list \
    "${instance}" \
    --format \
    '{{.Dir}}')

  collect_log_files "${directory}"

  if ((${#files[@]} == 0)); then
    printf 'No Lima logs found for %s\n' "${instance}" >&2

    return 1
  fi

  exec \
    tail \
    -n \
    100 \
    "$@" \
    -- \
    "${files[@]}"
}

guest() {
  local checkout=$1 instance=$2

  shift 2

  exec \
    limactl \
    shell \
    --workdir="${checkout}" \
    "${instance}" \
    -- \
    "$@"
}

exec_guest() {
  local checkout=$1 instance=$2

  shift 2

  guest \
    "${checkout}" \
    "${instance}" \
    bash \
    .config/lima/guest-env.sh \
    exec \
    "$@"
}

prepare_guest() {
  local checkout=$1 instance=$2

  limactl \
    shell \
    --workdir="${checkout}" \
    "${instance}" \
    -- \
    bash \
    .config/lima/guest-env.sh \
    prepare </dev/null >&2
}
