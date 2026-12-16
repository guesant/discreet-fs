# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Check or normalize the line endings of repository text files."""

import argparse
import os
from pathlib import Path
import subprocess


BINARY_FILES = {Path("docs/assets/branding/discreetfs.png")}


def main() -> int:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("mode", choices=("check", "fix"))
    args = parser.parse_args()

    manifest = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--deduplicate"]
    )
    root = Path.cwd()
    regular_files = 0
    covered_files = 0
    failed = False

    for filename in filter(None, manifest.split(b"\0")):
        path = Path(os.fsdecode(filename))
        if path.is_symlink() or not path.is_file():
            continue

        regular_files += 1
        if path.resolve() != root / path:
            print(f"{path}: refusing to format through a symbolic link")
            failed = True
            continue
        if path in BINARY_FILES:
            continue

        data = path.read_bytes()
        try:
            text = data.decode("utf-8")
        except UnicodeDecodeError:
            print(f"{path}: expected UTF-8 text")
            failed = True
            continue
        if "\0" in text:
            print(f"{path}: unexpected NUL byte in text")
            failed = True
            continue

        covered_files += 1
        text = text.replace("\r\n", "\n")
        if "\r" in text:
            print(f"{path}: unexpected standalone carriage return")
            failed = True
            continue
        if text and not text.endswith("\n"):
            text += "\n"

        formatted = text.encode("utf-8")
        if data != formatted:
            if args.mode == "fix":
                path.write_bytes(formatted)
            else:
                print(f"{path}: run format-fix to normalize line endings")
                failed = True

    print(f"Text formatting coverage: {covered_files}/{regular_files} regular files")
    if covered_files * 100 < regular_files * 99:
        print("Text formatting coverage is below 99%")
        failed = True
    return int(failed)


if __name__ == "__main__":
    raise SystemExit(main())
