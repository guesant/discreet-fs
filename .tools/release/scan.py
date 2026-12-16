# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Scan release SPDX documents using the Trivy version pinned by mise."""

from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import tomllib
import urllib.request

from assets import digest


def main():
    with Path(".config/mise/mise.lock").open("rb") as stream:
        tools = tomllib.load(stream)["tools"]
    [trivy] = tools["aqua:aquasecurity/trivy"]
    platform = trivy["platforms.linux-x64"]
    url = platform["url"]
    if not url.startswith("https://github.com/aquasecurity/trivy/releases/download/"):
        raise ValueError("Expected an official Trivy release asset")
    documents = sorted(Path("release").glob("*.spdx.json"))
    if not documents:
        raise ValueError("No release SBOMs to scan")
    with tempfile.TemporaryDirectory() as temporary:
        path = Path(temporary)
        archive = path / "trivy.tar.gz"
        executable = path / "trivy"
        with urllib.request.urlopen(url, timeout=90) as response, archive.open("xb") as output:
            shutil.copyfileobj(response, output)
        if f"sha256:{digest(archive)}" != platform["checksum"]:
            raise ValueError("Trivy archive digest differs from the mise lockfile")
        with tarfile.open(archive) as package:
            member = package.getmember("trivy")
            if not member.isfile():
                raise ValueError("Missing Trivy executable")
            with package.extractfile(member) as source, executable.open("xb") as output:
                shutil.copyfileobj(source, output)
        executable.chmod(0o755)
        for document in documents:
            subprocess.run([
                executable, "sbom", "--scanners", "vuln", "--severity", "HIGH,CRITICAL",
                "--exit-code", "1", document,
            ], check=True)


if __name__ == "__main__":
    main()
