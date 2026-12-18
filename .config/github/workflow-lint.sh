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

audit_workflows() (
  : "${ZIZMOR_GITHUB_TOKEN:?Set token for the online workflow audit}"

  unset \
    ZIZMOR_OFFLINE \
    ZIZMOR_NO_ONLINE_AUDITS \
    GH_TOKEN \
    GITHUB_TOKEN

  printf 'header = "Authorization: Bearer %s"\n' "${ZIZMOR_GITHUB_TOKEN}" |
    curl \
      --disable \
      --fail \
      --silent \
      --show-error \
      --max-time \
      30 \
      --retry \
      3 \
      --retry-connrefused \
      --retry-all-errors \
      --output \
      /dev/null \
      --config \
      - \
      https://api.github.com/rate_limit

  mkdir -p .build/reports/ci

  zizmor \
    --config \
    .github/zizmor.yml \
    --persona=auditor \
    --strict-collection \
    --no-ignores \
    --min-severity=informational \
    --min-confidence=low \
    --format=sarif \
    . >.build/reports/ci/zizmor.sarif
)

lint_workflows() (
  # actionlint 1.7.12 recognizes the legacy spelling of same-repository calls.
  # Both spellings resolve to the caller commit in these workflows.
  local directory workflow

  mkdir -p .build/tmp || return

  directory=$(mktemp -d .build/tmp/actionlint.XXXXXXXX) || return

  trap 'rm -rf -- "${directory}"' EXIT

  local rewrite='s@^([[:space:]]*uses: )\$/([.]github/workflows/'

  rewrite+='[a-zA-Z0-9_.-]+[.]ya?ml)$@\1./\2@'

  for workflow in .github/workflows/*.y*ml; do
    sed -E "${rewrite}" \
      "${workflow}" >"${directory}/${workflow##*/}" || return
  done

  SHELLCHECK_OPTS="--enable=all --severity=style" actionlint \
    -config-file \
    .github/actionlint.yaml \
    -shellcheck \
    "$1" \
    -pyflakes \
    "$2" \
    "${directory}"/*.y*ml
)

main() {
  local shellcheck_path pyflakes_path lint_status=0

  shellcheck_path=$(command -v shellcheck)

  pyflakes_path=$(command -v pyflakes)

  # Run the online audit even when actionlint reports errors.
  # shellcheck disable=SC2310
  lint_workflows \
    "${shellcheck_path}" \
    "${pyflakes_path}" || lint_status=$?

  audit_workflows

  return "${lint_status}"
}

main "$@"
