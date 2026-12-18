# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Install the verified native Syft release without running an installer."""

from pathlib import Path
import re
import shutil
import tarfile
import tempfile
import urllib.request
import zipfile

from assets import digest

SYFT_VERSION = "1.57.2"
SYFT_CHECKSUMS_SHA256 = "73e421a829285be9a2af92d56ff93d8287c34f0515eaac7c2081f06031cab4bd"


def install(system, arch, destination):
    if system not in ("linux", "darwin", "windows") or arch not in ("amd64", "arm64"):
        raise ValueError("Unsupported Syft target")
    platform = f"{system}_{arch}"
    windows = system == "windows"
    extension = "zip" if windows else "tar.gz"
    executable = "syft.exe" if windows else "syft"
    archive = f"syft_{SYFT_VERSION}_{platform}.{extension}"
    url = f"https://github.com/anchore/syft/releases/download/v{SYFT_VERSION}"
    with tempfile.TemporaryDirectory() as temporary:
        directory = Path(temporary)
        manifest = directory / f"syft_{SYFT_VERSION}_checksums.txt"
        with urllib.request.urlopen(f"{url}/{manifest.name}", timeout=90) as response, manifest.open("xb") as output:
            shutil.copyfileobj(response, output)
        if digest(manifest) != SYFT_CHECKSUMS_SHA256:
            raise ValueError("Incorrect digest for the Syft checksum manifest")
        pattern = r"([a-f0-9]{64})  " + re.escape(archive)
        matches = re.findall(f"^{pattern}$", manifest.read_text(encoding="ascii"), flags=re.MULTILINE)
        if len(matches) != 1:
            raise ValueError(f"Expected one checksum for {archive}")
        downloaded = directory / archive
        with urllib.request.urlopen(f"{url}/{archive}", timeout=90) as response, downloaded.open("xb") as output:
            shutil.copyfileobj(response, output)
        if digest(downloaded) != matches[0]:
            raise ValueError(f"Incorrect release digest for {archive}")
        destination.mkdir(parents=True, exist_ok=True)
        binary = destination / executable
        if windows:
            with zipfile.ZipFile(downloaded) as package, package.open(executable) as source, binary.open("xb") as target:
                shutil.copyfileobj(source, target)
        else:
            with tarfile.open(downloaded) as package:
                member = package.getmember(executable)
                if not member.isfile():
                    raise ValueError(f"Missing regular executable in {archive}")
                with package.extractfile(member) as source, binary.open("xb") as target:
                    shutil.copyfileobj(source, target)
            binary.chmod(0o755)
    return binary
