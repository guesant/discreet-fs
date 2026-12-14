#!/bin/sh
set -eu
export DEBIAN_FRONTEND=noninteractive
apt-get update
apt-get install -y ca-certificates curl git build-essential pkg-config \
  fuse3 dbus libgl1-mesa-dev xorg-dev libwayland-dev libxkbcommon-dev wayland-protocols
