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

set -euo pipefail

: \
  "${GITHUB_REF:?}" \
  "${GITHUB_REF_NAME:?}" \
  "${GITHUB_SHA:?}" \
  "${GITHUB_REPOSITORY:?}" \
  "${GITHUB_OUTPUT:?}"

if [[ ${GITHUB_REF_PROTECTED:-} != true ]]; then
  printf 'The release tag must be protected by a repository ruleset.\n' >&2

  exit 1
fi

[[ ${GITHUB_REF} == "refs/tags/${GITHUB_REF_NAME}" ]]

[[ ${GITHUB_REF_NAME} =~ ^v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)$ ]]

commit=$(git rev-parse HEAD)

event_commit=$(git rev-parse "${GITHUB_SHA}^{commit}")

tag_commit=$(git rev-parse "${GITHUB_REF}^{commit}")

[[ ${event_commit} == "${commit}" && ${tag_commit} == "${commit}" ]]

git \
  merge-base \
  --is-ancestor \
  "${commit}" \
  refs/remotes/origin/main

# A successful main push of the same commit includes the mandatory CI gate.
# Other events and CI runs for different commits cannot satisfy this query.
result=$(gh \
  api \
  --method \
  GET \
  "repos/${GITHUB_REPOSITORY}/actions/workflows/ci.yaml/runs" \
  -f \
  branch=main \
  -f \
  event=push \
  -f \
  head_sha="${commit}" \
  -f \
  status=completed \
  --jq \
  '.workflow_runs[0].conclusion')

if [[ ${result} != success ]]; then
  printf \
    'Wait for CI on main to succeed for %s, then rerun this release.\n' \
    "${commit}" >&2

  exit 1
fi

printf 'commit=%s\n' "${commit}" >>"${GITHUB_OUTPUT}"
