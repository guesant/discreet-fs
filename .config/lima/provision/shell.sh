#!/bin/sh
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

set -eu

# Preserve the command substitution for Bash to evaluate at startup.
# shellcheck disable=SC2016
activation='eval "$(mise activate bash)"'
# Provisioning and shell startup can run at the same time.
# The locked descriptor is append-only while grep reads a separate descriptor.
# shellcheck disable=SC2094
{
  flock -x 9
  if ! grep -Fxq -- "${activation}" "${HOME}/.bashrc"; then
    printf '\n%s\n' "${activation}" >&9
  fi
} 9>>"${HOME}/.bashrc"
