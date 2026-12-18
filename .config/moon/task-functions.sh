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

run_task() {
  if is_inside_lima; then
    exec \
      bash \
      .config/lima/guest-env.sh \
      exec \
      "$@"
  fi

  exec \
    ./host.sh \
    exec \
    -- \
    "$@"
}

is_inside_lima() {
  if [[ -e /run/lima-boot-done ]]; then
    return 0
  fi

  [[ -S /run/lima-guestagent.sock ]]
}

usage() {
  printf \
    '%s\n' \
    'Usage: ./tasks.sh TASK [ARGS...]' \
    'Special commands: clean, test, run [ARGS...], mod-tidy, exec COMMAND.'

  printf '%s\n' 'Task names are resolved by Moon in the discreetfs project.'
}

run_audit_task() {
  local token

  token=$(resolve_audit_token) || return "$?"

  if [[ -z ${token} || ${token} == *$'\n'* ]]; then
    printf 'Set ZIZMOR_GITHUB_TOKEN in the current environment.\n' >&2

    return 1
  fi

  run_task \
    bash \
    .config/lima/guest-check.sh \
    "$@" <<<"${token}"
}

resolve_audit_token() {
  local token=${ZIZMOR_GITHUB_TOKEN:-}

  if [[ -n ${token} ]] || is_inside_lima; then
    printf '%s' "${token}"

    return
  fi

  if ! command -v gh >/dev/null; then
    printf '%s' "${token}"

    return
  fi

  gh auth token
}
