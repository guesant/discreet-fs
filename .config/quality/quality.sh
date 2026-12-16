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

prepare_text_tools() {
  tool_directory=$(mktemp -d)

  trap 'rm -rf -- "${tool_directory}"' EXIT

  cp .config/quality/package{,-lock}.json "${tool_directory}/"

  npm \
    ci \
    --prefix \
    "${tool_directory}" \
    --ignore-scripts \
    --no-audit \
    --no-fund

  export PATH="${tool_directory}/node_modules/.bin:${PATH}"
}

format_json_files() {
  local mode=$1

  local -a format_options=()

  if [[ ${mode} == format-fix ]]; then
    format_options=(--write)
  fi

  check_files \
    biome \
    '*.json' \
    '*.jsonc' \
    ':!**/package-lock.json' \
    -- \
    format \
    --indent-style=space \
    --indent-width=2 \
    "${format_options[@]}"
}

run_markup_checks() {
  python3 .config/quality/check-markdown-shell.py

  check_files \
    yamllint \
    ':(glob)**/*.y*ml' \
    -- \
    -c \
    .config/quality/yamllint.yml

  check_files \
    markdownlint-cli2 \
    '*.md' \
    -- \
    --config \
    .config/quality/markdownlint.yaml
}

run_web_checks() {
  check_files \
    biome \
    '*.json' \
    '*.jsonc' \
    '*.js' \
    '*.jsx' \
    '*.mjs' \
    '*.cjs' \
    '*.ts' \
    '*.tsx' \
    '*.mts' \
    '*.cts' \
    ':!**/package-lock.json' \
    -- \
    lint

  check_files \
    stylelint \
    '*.css' \
    -- \
    --config \
    .config/quality/stylelint.json
}

run_container_checks() {
  check_files hadolint ':(glob)**/Dockerfile*' --

  check_files hadolint ':(glob)**/Containerfile*' --
}

run_knip() {
  local manifest=$1 manifest_directory

  manifest_directory=$(dirname -- "${manifest}")

  (cd -- "${manifest_directory}" && knip)
}

run_package_checks() (
  local manifest manifest_count=0

  local manifest_file

  manifest_file=$(mktemp)

  trap 'rm -f -- "${manifest_file}"' EXIT

  git \
    ls-files \
    -z \
    --cached \
    --others \
    --exclude-standard \
    --deduplicate \
    -- \
    ':(glob)**/package.json' \
    ':!.config/quality/package.json' >"${manifest_file}"

  while IFS= read \
    -r \
    -d \
    '' \
    manifest; do
    ((manifest_count += 1))

    run_knip "${manifest}"
  done <"${manifest_file}"

  if ((manifest_count == 0)); then
    printf 'Knip skipped: no tracked application package.json\n'
  fi
)

run_go_quality_checks() {
  ast-grep \
    scan \
    --rule \
    .config/quality/go-unsafe.yaml \
    src \
    .tools/gostyle \
    .tools/shellstyle

  mkdir -p .build/ci-reports

  jscpd \
    --format \
    go \
    --ignore \
    '**/*_test.go' \
    --baseline \
    .config/quality/jscpd-baseline.json \
    --fail-on-new-clones=0 \
    --reporters \
    console,sarif \
    --output \
    .build/ci-reports \
    src \
    .tools/gostyle \
    .tools/shellstyle
}

main() {
  local mode=${1:?Expected quality, format-check, or format-fix}

  local text_mode=check

  if [[ ${mode} == format-fix ]]; then
    text_mode=fix
  fi

  python3 .config/quality/format-text.py "${text_mode}"

  prepare_text_tools

  format_json_files "${mode}"

  if [[ ${mode} != quality ]]; then
    return 0
  fi

  run_markup_checks

  run_web_checks

  run_container_checks

  run_package_checks

  run_go_quality_checks
}

main "$@"
