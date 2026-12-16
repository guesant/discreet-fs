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

# shellcheck source=.config/lima/toolchain.env
. .config/lima/toolchain.env

install_lima() {
  local install_directory=$1 archive=$2

  local lima_url="https://github.com/${LIMA_REPOSITORY}/releases/download/\
${LIMA_VERSION}/lima-${LIMA_VERSION#v}-Linux-x86_64.tar.gz"

  mkdir -p -- "${install_directory}"

  curl \
    --fail \
    --silent \
    --show-error \
    --location \
    --retry \
    3 \
    --output \
    "${archive}" \
    "${lima_url}"

  printf '%s  %s\n' "${LIMA_SHA256}" "${archive}" | sha256sum --check

  tar \
    --extract \
    --gzip \
    --file \
    "${archive}" \
    --directory \
    "${install_directory}"
}

report_start_failure() {
  local start_status=$1 instance=$2 log

  local log_directory="${LIMA_HOME:-${HOME}/.lima}/${instance}"

  for log in "${log_directory}"/ha.stderr.log "${log_directory}"/serial*.log; do
    if [[ -f ${log} ]]; then
      printf '\n%s\n' "${log}" >&2

      tail \
        -n \
        80 \
        -- \
        "${log}" >&2
    fi
  done

  return "${start_status}"
}
