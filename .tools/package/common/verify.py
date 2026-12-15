# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Smoke-test the staged CLI or write checksums for the final packages."""

import hashlib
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


def checksums(root: Path) -> None:
    directory = root / "dist"
    name = os.environ["PACKAGE_NAME"]
    if sys.platform == "linux":
        suffixes = (".deb", ".rpm", ".tar.gz", ".zip")
    elif sys.platform == "darwin":
        suffixes = (".app.zip", ".dmg")
    else:
        suffixes = ("-portable.exe", "-setup.exe", ".zip")
    with (directory / "SHA256SUMS").open("w", encoding="ascii", newline="\n") as output:
        for suffix in sorted(suffixes):
            file = directory / (name + suffix)
            with file.open("rb") as stream:
                digest = hashlib.file_digest(stream, "sha256").hexdigest()
            print(f"{digest}  {file.name}", file=output)


if __name__ == "__main__":
    staging = Path(".build/package")
    {"smoke": smoke_test, "checksums": checksums}[sys.argv[1]](staging)
