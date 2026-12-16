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

check_files() {
  local tool=$1
  shift
  local -a selectors=()
  while [[ $1 != -- ]]; do
    selectors+=("$1")
    shift
  done
  shift
  local path
  local -a files=()
  git ls-files -z --cached --others --exclude-standard --deduplicate -- "${selectors[@]}" >"${tool_directory}/files"
  while IFS= read -r -d '' path; do
    if [[ -f ${path} ]]; then
      files+=("${path}")
    fi
  done <"${tool_directory}/files"
  if ((${#files[@]} == 0)); then
    printf '%s skipped: no applicable files\n' "${tool}"
    return
  fi
  "${tool}" "$@" "${files[@]}"
}

mode=${1:?Expected quality, format-check, format-fix, or security}
case "${mode}" in
  quality | format-check | format-fix)
    format_options=()
    text_mode=check
    if [[ ${mode} == format-fix ]]; then
      format_options=(--write)
      text_mode=fix
    fi
    python3 .config/quality/format-text.py "${text_mode}"

    tool_directory=$(mktemp -d)
    trap 'rm -rf -- "${tool_directory}"' EXIT
    cp .config/quality/package{,-lock}.json "${tool_directory}/"
    npm ci --prefix "${tool_directory}" --ignore-scripts --no-audit --no-fund
    export PATH="${tool_directory}/node_modules/.bin:${PATH}"
    check_files biome '*.json' '*.jsonc' ':!**/package-lock.json' -- \
      format --indent-style=space --indent-width=2 "${format_options[@]}"
    if [[ ${mode} != quality ]]; then
      exit 0
    fi
    check_files yamllint ':(glob)**/*.y*ml' -- -c .config/quality/yamllint.yml
    check_files markdownlint-cli2 '*.md' -- --config .config/quality/markdownlint.yaml
    check_files biome '*.json' '*.jsonc' '*.js' '*.jsx' '*.mjs' '*.cjs' '*.ts' '*.tsx' '*.mts' '*.cts' ':!**/package-lock.json' -- lint
    check_files stylelint '*.css' -- --config .config/quality/stylelint.json
    check_files hadolint ':(glob)**/Dockerfile*' --
    check_files hadolint ':(glob)**/Containerfile*' --
    git ls-files -z --cached --others --exclude-standard --deduplicate -- \
      ':(glob)**/package.json' ':!.config/quality/package.json' >"${tool_directory}/manifests"
    manifest_count=0
    while IFS= read -r -d '' manifest; do
      ((manifest_count += 1))
      (cd -- "$(dirname -- "${manifest}")" && knip)
    done <"${tool_directory}/manifests"
    if ((manifest_count == 0)); then
      printf 'Knip skipped: no tracked application package.json\n'
    fi
    ast-grep scan --rule .config/quality/go-unsafe.yaml src .tools/gostyle
    mkdir -p .build/ci-reports
    jscpd --format go --ignore '**/*_test.go' --baseline .config/quality/jscpd-baseline.json \
      --fail-on-new-clones=0 --reporters console,sarif --output .build/ci-reports src .tools/gostyle
    ;;
  security)
    mkdir -p .build/ci-reports
    status=0
    run() {
      "$@" || status=1
    }
    run govulncheck ./... ./.tools/gostyle
    run govulncheck -format=sarif ./... ./.tools/gostyle >.build/ci-reports/govulncheck.sarif
    source_directory=$(mktemp -d)
    trap 'rm -rf -- "${source_directory}"' EXIT
    report_path="${PWD}/.build/ci-reports/gitleaks.sarif"
    if git ls-files -z --cached --others --exclude-standard --deduplicate |
      while IFS= read -r -d '' path; do
        if [[ -f ${path} || -L ${path} ]]; then
          printf '%s\0' "${path}"
        fi
      done | tar --null --verbatim-files-from --files-from=- -cf - |
      tar -xm -f - -C "${source_directory}"; then
      if ! (cd -- "${source_directory}" &&
        gitleaks dir --redact --report-format sarif --report-path "${report_path}" .); then
        status=1
      fi
    else
      status=1
    fi
    run osv-scanner scan source --lockfile go.mod --format sarif --output-file .build/ci-reports/osv.sarif
    run trivy fs --scanners vuln --severity HIGH,CRITICAL --exit-code 1 --skip-dirs .build --skip-dirs .cache --skip-dirs .config/quality/node_modules --format sarif --output .build/ci-reports/trivy.sarif .
    run semgrep scan --metrics off --error --config .config/quality/semgrep.yaml --sarif-output .build/ci-reports/semgrep.sarif src .tools/gostyle
    run trivy fs --skip-dirs .build --skip-dirs .cache --skip-dirs .config/quality/node_modules --format cyclonedx --output .build/ci-reports/dependencies.cdx.json .
    exit "${status}"
    ;;
  *) exit 2 ;;
esac
