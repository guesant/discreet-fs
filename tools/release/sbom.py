# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Inventory each distribution using the contents of that specific package."""

import os
from pathlib import Path
import subprocess

from assets import read_sbom, sbom
from syft import install


def main():
    root = Path(".build/package")
    name = os.environ["PACKAGE_NAME"]
    system = os.environ["GOOS"]
    if system == "linux":
        sources = {
            ".deb": root / "deb-test",
            ".rpm": root / "rpm-test",
            ".tar.gz": root / "tar-test",
            ".zip": root / "zip-test",
        }
    elif system == "windows":
        sources = {
            "-portable.exe": root / "dist" / f"{name}-portable.exe",
            "-setup.exe": root / "setup-test",
            ".zip": root / "extracted",
        }
    else:
        sources = {".app.zip": root / "extracted", ".dmg": root / "dmg-test"}

    command = install(system, os.environ["GOARCH"], Path(os.environ["RUNNER_TEMP"]) / "syft")
    for suffix, source in sources.items():
        if source.is_dir():
            target = f"dir:{source}"
        elif source.is_file():
            target = f"file:{source}"
        else:
            raise ValueError(f"Missing package inventory source: {source}")
        output = root / "dist" / sbom(name + suffix)
        subprocess.run(
            [command, "scan", target, "-o", f"spdx-json={output}"],
            check=True,
        )
        read_sbom(output)


if __name__ == "__main__":
    main()
