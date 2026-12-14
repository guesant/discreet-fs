#!/bin/sh
set -eu

staging=$(mktemp -d)
trap 'rm -rf "$staging"' EXIT
install_release() {
  name=$1
  url=$2
  checksum=$3
  mkdir "$staging/$name"
  archive="$staging/$name/archive"
  curl --fail --silent --show-error --location "$url" -o "$archive"
  printf '%s  %s\n' "$checksum" "$archive" | sha256sum --check --status
  tar -xf "$archive" -C "$staging/$name"
  binary=$(find "$staging/$name" -type f -name "$name" -print -quit)
  test -n "$binary"
  install -m 0755 "$binary" "/usr/local/bin/$name"
}

install_release mise \
  https://github.com/jdx/mise/releases/download/v2026.12.7/mise-v2026.12.7-linux-x64.tar.gz \
  a2d323c21b4e5386fe556aef130f2268620ad0a2fc4c7aff664e4275868a749f
install_release moon \
  https://github.com/moonrepo/moon/releases/download/v2.6.9/moon_cli-x86_64-unknown-linux-gnu.tar.xz \
  fbaf9450b5863ef1d2bee01c2a8bd9c462eb9c41beae45ef259048853d50e2af
