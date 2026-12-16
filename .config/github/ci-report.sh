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

write_summary() {
  local required_result=$1 advisory_result=$2

  printf '## CI results\n\n'

  printf -- '- Required checks: **%s**\n' "${required_result}"

  printf -- '- Go module tidy (advisory): **%s**\n' "${advisory_result}"
}

main() {
  local required_result=${REQUIRED_RESULT:?Missing required checks result}

  local advisory_result=${ADVISORY_RESULT:?Missing module tidy result}

  local summary_file=${GITHUB_STEP_SUMMARY:?Missing GitHub step summary path}

  write_summary "${required_result}" "${advisory_result}" >>"${summary_file}"

  if [[ ${advisory_result} != success ]]; then
    printf \
      '::warning::Go module tidy advisory ended with %s. See its job log.\n' \
      "${advisory_result}"
  fi

  validate_dependency_review "${summary_file}"

  validate_required_result "${required_result}"
}

validate_dependency_review() {
  local summary_file=$1

  local event=${CI_EVENT:?Missing CI event}

  local review_result=${DEPENDENCY_REVIEW_RESULT:?Missing review result}

  local expected_review=skipped

  if [[ ${event} == pull_request ]]; then
    expected_review=success
  fi

  printf \
    -- '- Dependency Review: **%s**\n' \
    "${review_result}" \
    >>"${summary_file}"

  if [[ ${review_result} != "${expected_review}" ]]; then
    printf \
      '::error::Unexpected Dependency Review result: %s.\n' \
      "${review_result}"

    return 1
  fi
}

validate_required_result() {
  local required_result=$1

  if [[ ${required_result} != success ]]; then
    printf \
      '::error::All required checks must succeed. Matrix result: %s.\n' \
      "${required_result}"

    return 1
  fi
}

main "$@"
