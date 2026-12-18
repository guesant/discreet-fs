#!/bin/sh
# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later

script_directory=$(dirname "$0")

binary_path="${script_directory}/../MacOS/discreetfs"

exec "${binary_path}"
