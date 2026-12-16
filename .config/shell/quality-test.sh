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

check_formatter_dispatch() (
  local project=$1 test_directory=$2
  cd -- "${test_directory}"
  git init -q
  mkdir -p 'nested scripts'
  printf '#!/bin/bash\nif true;then echo ok;fi\n' >'nested scripts/example.sh'
  cp 'nested scripts/example.sh' original

  local format_status=0
  bash "${project}/.config/shell/quality.sh" format-check >format.diff || format_status=$?
  [[ ${format_status} == 1 ]]
  cmp original 'nested scripts/example.sh'

  bash "${project}/.config/shell/quality.sh" format-fix
  cp 'nested scripts/example.sh' formatted
  bash "${project}/.config/shell/quality.sh" format-fix
  cmp formatted 'nested scripts/example.sh'
  bash "${project}/.config/shell/quality.sh" format-check
)

check_provision_failure() (
  local project=$1 test_directory=$2
  mkdir -p "${test_directory}/bin" "${test_directory}/tmp"
  export TMPDIR="${test_directory}/tmp"
  export TAR_LOG="${test_directory}/tar.log"
  printf '#!/bin/sh\nexit 0\n' >"${test_directory}/bin/curl"
  printf '#!/bin/sh\nexit 42\n' >"${test_directory}/bin/sha256sum"
  cat >"${test_directory}/bin/tar" <<'STUB'
#!/bin/sh
: >"${TAR_LOG}"
STUB
  chmod +x -- "${test_directory}"/bin/*

  local provision_status=0
  PATH="${test_directory}/bin:${PATH}" sh "${project}/.config/lima/provision/toolchain.sh" || provision_status=$?
  [[ ${provision_status} == 42 ]]
  [[ ! -e ${TAR_LOG} ]]

  local remaining_files
  remaining_files=$(find "${TMPDIR}" -mindepth 1 -print -quit)
  [[ -z ${remaining_files} ]]
)

check_guest_command_forwarding() (
  local project=$1 test_directory=$2
  export RUNNER_TEMP="${test_directory}/runner temp"
  export GITHUB_WORKSPACE="${test_directory}/workspace with spaces"
  local fake_lima="${RUNNER_TEMP}/lima/bin"
  mkdir -p "${fake_lima}" "${GITHUB_WORKSPACE}/.config/lima"
  cp -- "${project}/.config/lima/guest-env.sh" "${GITHUB_WORKSPACE}/.config/lima/"
  printf '[env]\nLIMA_TEST_VALUE = "guest environment"\n' >"${GITHUB_WORKSPACE}/mise.toml"

  cat >"${fake_lima}/limactl" <<'STUB'
#!/bin/sh
set -eu
test "$1" = shell
test "$2" = "--workdir=${GITHUB_WORKSPACE}"
test "$3" = discreetfs-ci
test "$4" = --
shift 4
cd -- "${GITHUB_WORKSPACE}"
exec "$@"
STUB
  chmod +x -- "${fake_lima}/limactl"

  local guest_status=0
  printf '%s\n' 'stdin with spaces' |
    bash "${project}/.config/lima/ci.sh" exec -- sh -c '
      IFS= read -r input
      test "${input}" = "stdin with spaces" &&
        test "$1" = "argument with spaces" &&
        test -z "$2" &&
        test "${LIMA_TEST_VALUE}" = "guest environment" || exit 1
      exit 37
    ' sh 'argument with spaces' '' || guest_status=$?
  [[ ${guest_status} == 37 ]]
)

check_guest_quality_task() (
  local project=$1 test_directory=$2
  mkdir -p "${test_directory}"
  cat >"${test_directory}/moon" <<'STUB'
#!/bin/sh
set -eu
test "$1" = run
test "$2" = discreetfs:check
test "${ZIZMOR_GITHUB_TOKEN}" = 'test token'
STUB
  chmod +x -- "${test_directory}/moon"
  printf '%s\n' 'test token' | PATH="${test_directory}:${PATH}" bash "${project}/.config/lima/guest-check.sh" check
)

check_ci_gate() (
  local project=$1 summary_file=$2 failed_status=0

  CI_EVENT=push DEPENDENCY_REVIEW_RESULT=skipped \
    REQUIRED_RESULT=success ADVISORY_RESULT=failure GITHUB_STEP_SUMMARY="${summary_file}" \
    bash "${project}/.config/github/ci-report.sh" >"${summary_file}.log"
  grep -Fq -- 'Required checks: **success**' "${summary_file}"
  grep -Fq -- '::warning::' "${summary_file}.log"

  CI_EVENT=pull_request DEPENDENCY_REVIEW_RESULT=success \
    REQUIRED_RESULT=failure ADVISORY_RESULT=success GITHUB_STEP_SUMMARY="${summary_file}" \
    bash "${project}/.config/github/ci-report.sh" >"${summary_file}.log" || failed_status=$?
  [[ ${failed_status} == 1 ]]
  grep -Fq -- 'All required checks must succeed' "${summary_file}.log"

  failed_status=0
  CI_EVENT=pull_request DEPENDENCY_REVIEW_RESULT=failure \
    REQUIRED_RESULT=success ADVISORY_RESULT=success GITHUB_STEP_SUMMARY="${summary_file}" \
    bash "${project}/.config/github/ci-report.sh" >"${summary_file}.log" || failed_status=$?
  [[ ${failed_status} == 1 ]]
  grep -Fq -- 'Unexpected Dependency Review result' "${summary_file}.log"
)

main() (
  local project
  project=$(git rev-parse --show-toplevel)
  test_directory=$(mktemp -d)
  trap 'rm -rf -- "${test_directory}"' EXIT

  check_formatter_dispatch "${project}" "${test_directory}"
  check_provision_failure "${project}" "${test_directory}/provision"
  check_guest_command_forwarding "${project}" "${test_directory}/forwarding"
  check_guest_quality_task "${project}" "${test_directory}/guest-bin"
  check_ci_gate "${project}" "${test_directory}/summary"
)

main "$@"
