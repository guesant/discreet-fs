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

prepare_fixture() {
  local test_directory=$1

  mkdir -p -- "${test_directory}"

  cd -- "${test_directory}"

  git init -q

  mkdir -p 'nested scripts'

  printf '#!/bin/bash\nif true;then echo ok;fi\n' >'nested scripts/example.sh'

  printf '#!/bin/bash\ncp a b\ncp c d\n' >'nested scripts/spacing.sh'
}

check_format_fix() (
  local project=$1 format_status=0

  cp 'nested scripts/example.sh' original

  bash \
    "${project}/.config/shell/quality.sh" \
    format-check \
    >format.diff || format_status=$?

  [[ ${format_status} == 1 ]]

  cmp original 'nested scripts/example.sh'

  bash "${project}/.config/shell/quality.sh" format-fix

  printf '#!/bin/bash\ncp a b\n\ncp c d\n' >spacing-expected

  cmp spacing-expected 'nested scripts/spacing.sh'

  cp 'nested scripts/example.sh' formatted

  bash "${project}/.config/shell/quality.sh" format-fix

  cmp formatted 'nested scripts/example.sh'

  bash "${project}/.config/shell/quality.sh" format-check
)

main() (
  local project=$1 test_directory=$2

  prepare_fixture "${test_directory}"

  check_format_fix "${project}"
)

main "$@"
