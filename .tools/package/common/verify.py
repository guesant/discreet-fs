# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Smoke-test the staged CLI."""

import os
from pathlib import Path
import subprocess
import sys
import tempfile


def smoke_test(root: Path) -> None:
    windows = sys.platform == "win32"
    preview = sys.platform != "linux"
    binary = root / "bin" / ("discreetfs.exe" if windows else "discreetfs")
    version = subprocess.check_output([binary, "--version"], text=True)
    assert ("(preview)" in version) == preview, version
    if os.environ.get("GITHUB_REF_TYPE") == "tag":
        expected = f'discreetfs version {os.environ["PACKAGE_VERSION"]}'
        if preview:
            expected += " (preview)"
        if version.strip() != expected:
            raise ValueError(f"Expected {expected!r}, received {version.strip()!r}")
    subprocess.run([binary, "--help"], check=True)
    with tempfile.TemporaryDirectory(prefix="discreetfs smoke ") as directory:
        (Path(directory) / "smoke-folder").mkdir()
        tree = subprocess.check_output([binary, "tree", directory], text=True)
        assert "smoke-folder" in tree, tree
    if preview:
        for command in ("validate", "mount", "list", "inspect", "unmount", "reload"):
            result = subprocess.run([binary, command], capture_output=True, text=True)
            assert result.returncode != 0, command
            assert "unavailable in this preview" in result.stderr, result.stderr


if __name__ == "__main__":
    smoke_test(Path(".build/package"))
