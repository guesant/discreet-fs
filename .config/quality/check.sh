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

. .config/quality/common.sh

mode=${1:?Expected quality, format-check, format-fix, or security}

case ${mode} in
  quality | format-check | format-fix)
    exec bash .config/quality/quality.sh "${mode}"
    ;;
  security)
    exec bash .config/quality/security.sh
    ;;
  *)
    exit 2
    ;;
esac
