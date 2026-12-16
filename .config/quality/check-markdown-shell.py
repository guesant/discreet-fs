#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Reject shell commands formatted as inline code in Markdown files."""

import re
import subprocess
import sys
from pathlib import Path


COMMAND = re.compile(
    r"^(?:\./|sudo\s|git\s+(?:status|diff|log|show|add|commit|fetch|push|rev-parse|ls-files)\b|"
    r"(?:go\s|npm\s|gh\s|bash\s|sh\s|shellcheck\s|markdownlint-cli2\s|sha(?:256|512)sum\s|shasum\s|"
    r"diff\s|tar\s|systemctl\s|fusermount3\s|mount\s|umount\s|mkdir\s|cp\s|mv\s|rm\s|cat\s|curl\s|wget\s|"
    r"printf\s|echo\s|export\s|cd\s|env\s|grep\s|find\s|sed\s|awk\s|chmod\s|chown\s|make\s|docker\s|python3\s|"
    r"gh attestation verify\b))"
)


def main() -> int:
    paths = subprocess.check_output(
        ["git", "ls-files", "-z", "--cached", "--others", "--exclude-standard", "--", "*.md"]
    ).split(b"\0")
    failures = 0
    for raw_path in filter(None, paths):
        path = Path(raw_path.decode())
        if not path.is_file():
            continue
        fenced = False
        for number, line in enumerate(path.read_text(encoding="utf-8").splitlines(), 1):
            stripped = line.lstrip()
            if stripped.startswith(("```", "~~~")):
                fenced = not fenced
                continue
            if fenced:
                continue
            for span in re.findall(r"(?<!`)`([^`\n]+)`(?!`)", line):
                candidate = span.strip()
                if COMMAND.match(candidate):
                    print(f"{path}:{number}: shell command must use a fenced bash block: `{span}`")
                    failures += 1
    return int(failures != 0)


if __name__ == "__main__":
    sys.exit(main())
