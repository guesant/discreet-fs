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

run_scanner() {
  "$@" || status=1
}

collect_source_paths() {
  local path

  git \
    ls-files \
    -z \
    --cached \
    --others \
    --exclude-standard \
    --deduplicate >"${source_directory}/tracked" || return "$?"

  while IFS= read \
    -r \
    -d \
    '' \
    path; do
    if [[ -f ${path} || -L ${path} ]]; then
      printf '%s\0' "${path}"
    fi
  done <"${source_directory}/tracked" >"${source_directory}/paths"
}

create_source_snapshot() {
  # shellcheck disable=SC2310
  collect_source_paths || return "$?"

  tar \
    --null \
    --verbatim-files-from \
    --files-from="${source_directory}/paths" \
    -cf \
    "${source_directory}/source.tar" || return "$?"

  tar \
    -xm \
    -f \
    "${source_directory}/source.tar" \
    -C \
    "${source_directory}"
}

scan_source_secrets() (
  cd -- "${source_directory}" || return "$?"

  # shellcheck disable=SC2310
  gitleaks \
    dir \
    --redact \
    --report-format \
    sarif \
    --report-path \
    "${report_path}" \
    .
)

run_go_vulnerability_checks() {
  run_scanner \
    govulncheck \
    ./... \
    ./.tools/gostyle \
    ./.tools/shellstyle

  run_scanner \
    govulncheck \
    -format=sarif \
    ./... \
    ./.tools/gostyle \
    ./.tools/shellstyle >.build/ci-reports/govulncheck.sarif
}

run_osv_scan() {
  run_scanner \
    osv-scanner \
    scan \
    source \
    --lockfile \
    go.mod \
    --format \
    sarif \
    --output-file \
    .build/ci-reports/osv.sarif
}

run_trivy_vulnerability_scan() {
  run_scanner \
    trivy \
    fs \
    --scanners \
    vuln \
    --severity \
    HIGH,CRITICAL \
    --exit-code \
    1 \
    --skip-dirs \
    .build \
    --skip-dirs \
    .cache \
    --skip-dirs \
    .config/quality/node_modules \
    --format \
    sarif \
    --output \
    .build/ci-reports/trivy.sarif \
    .
}

run_semgrep_scan() {
  run_scanner \
    semgrep \
    scan \
    --metrics \
    off \
    --error \
    --config \
    .config/quality/semgrep.yaml \
    --sarif-output \
    .build/ci-reports/semgrep.sarif \
    src \
    .tools/gostyle \
    .tools/shellstyle
}

run_sbom_scan() {
  run_scanner \
    trivy \
    fs \
    --skip-dirs \
    .build \
    --skip-dirs \
    .cache \
    --skip-dirs \
    .config/quality/node_modules \
    --format \
    cyclonedx \
    --output \
    .build/ci-reports/dependencies.cdx.json \
    .
}

main() {
  local status=0

  mkdir -p .build/ci-reports

  run_go_vulnerability_checks

  source_directory=$(mktemp -d)

  report_path="${PWD}/.build/ci-reports/gitleaks.sarif"

  trap 'rm -rf -- "${source_directory}"' EXIT

  # shellcheck disable=SC2310
  if ! create_source_snapshot; then
    status=1
  elif ! scan_source_secrets; then
    status=1
  fi

  run_osv_scan

  run_trivy_vulnerability_scan

  run_semgrep_scan

  run_sbom_scan

  return "${status}"
}

main "$@"
