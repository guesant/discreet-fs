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

check_failure() (
  local project=$1 test_directory=$2 provision_status=0

  mkdir -p "${test_directory}/bin" "${test_directory}/tmp"

  export TMPDIR="${test_directory}/tmp"

  export TAR_LOG="${test_directory}/tar.log"

  printf '#!/bin/sh\nexit 0\n' >"${test_directory}/bin/curl"

  printf '#!/bin/sh\nexit 42\n' >"${test_directory}/bin/sha256sum"

  cat >"${test_directory}/bin/tar" <<'STUB'
#!/bin/sh
: >"${TAR_LOG}"
STUB

  chmod +x -- "${test_directory}/bin/"*

  PATH="${test_directory}/bin:${PATH}" \
    sh "${project}/.config/lima/provision/toolchain.sh" \
    "${project}/.config/lima/toolchain.env" || provision_status=$?

  [[ ${provision_status} == 42 ]]

  [[ ! -e ${TAR_LOG} ]]

  local remaining_files

  remaining_files=$(find \
    "${TMPDIR}" \
    -mindepth \
    1 \
    -print \
    -quit)

  [[ -z ${remaining_files} ]]
)

check_success() (
  local project=$1 test_directory=$2

  local install_directory="${test_directory}/installed"

  mkdir -p "${test_directory}/bin" "${test_directory}/tmp"

  export TMPDIR="${test_directory}/tmp"

  cat >"${test_directory}/bin/curl" <<'STUB'
#!/bin/sh
set -eu
output=
while [ "$#" -gt 0 ]; do
  if [ "$1" = --output ]; then
    shift
    output=$1
  fi
  shift
done
: >"${output}"
STUB

  printf '#!/bin/sh\nexit 0\n' >"${test_directory}/bin/sha256sum"

  cat >"${test_directory}/bin/tar" <<'STUB'
#!/bin/sh
set -eu
directory=
while [ "$#" -gt 0 ]; do
  if [ "$1" = --directory ]; then
    shift
    directory=$1
  fi
  shift
done
tool=${directory##*/}
mkdir -p "${directory}"
printf '#!/bin/sh\nexit 0\n' >"${directory}/${tool}"
chmod +x "${directory}/${tool}"
STUB

  chmod +x -- "${test_directory}/bin/"*

  PATH="${test_directory}/bin:${PATH}" \
    DISCREETFS_INSTALL_DIRECTORY="${install_directory}" \
    sh "${project}/.config/lima/provision/toolchain.sh" \
    "${project}/.config/lima/toolchain.env"

  [[ -x ${install_directory}/mise ]]

  [[ -x ${install_directory}/moon ]]

  local remaining_files

  remaining_files=$(find \
    "${TMPDIR}" \
    -mindepth \
    1 \
    -print \
    -quit)

  [[ -z ${remaining_files} ]]
)

main() (
  local project=$1 test_directory=$2

  mkdir -p -- "${test_directory}"

  check_failure "${project}" "${test_directory}/failure"

  check_success "${project}" "${test_directory}/success"
)

main "$@"
