# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Define and validate the release asset inventory."""

import argparse
import hashlib
import json
import os
from pathlib import Path
import re
import shutil

FORMATS = {
    "linux": (".deb", ".rpm", ".tar.gz", ".zip"),
    "windows": ("-portable.exe", "-setup.exe", ".zip"),
    "darwin": (".app.zip", ".dmg"),
}
ALGORITHMS = ("sha256", "sha512")
MANIFESTS = {f"{algorithm.upper()}SUMS" for algorithm in ALGORITHMS}
SIGNATURES = {f"{name}.sigstore.json" for name in MANIFESTS}


def targets(tag):
    if not re.fullmatch(r"v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)", tag):
        raise ValueError("Expected a release tag in the form vMAJOR.MINOR.PATCH")
    for system, formats in FORMATS.items():
        edition = "" if system == "linux" else "-preview"
        for arch in ("amd64", "arm64"):
            prefix = f"discreetfs{edition}-{tag[1:]}-{system}-{arch}"
            yield prefix, [prefix + suffix for suffix in formats]


def digest(path, algorithm="sha256"):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, algorithm).hexdigest()


def require_entries(directory, expected):
    if directory.is_symlink() or not directory.is_dir():
        raise ValueError(f"Expected a regular directory: {directory}")
    actual = {path.name for path in directory.iterdir()}
    if actual != expected:
        raise ValueError(f"{directory}: missing {sorted(expected - actual)}, unexpected {sorted(actual - expected)}")


def require_file(path):
    if path.is_symlink() or not path.is_file() or not path.stat().st_size:
        raise ValueError(f"Expected a nonempty regular file: {path}")


def read_sbom(path):
    document = json.loads(path.read_bytes())
    if not (
        isinstance(document, dict)
        and document.get("spdxVersion") == "SPDX-2.3"
        and document.get("dataLicense") == "CC0-1.0"
        and document.get("SPDXID") == "SPDXRef-DOCUMENT"
        and isinstance(document.get("documentNamespace"), str)
        and document["documentNamespace"].startswith(("https://", "http://"))
        and isinstance(document.get("creationInfo", {}).get("creators"), list)
        and document["creationInfo"]["creators"]
        and isinstance(document.get("packages"), list)
        and document["packages"]
        and all(isinstance(package, dict) and package.get("SPDXID") and package.get("name")
                for package in document["packages"])
    ):
        raise ValueError(f"Invalid or empty SPDX 2.3 inventory: {path}")
    return document


def provenance(prefix):
    return f"{prefix}.provenance.sigstore.json"


def sbom(name):
    return f"{name}.spdx.json"


def sbom_bundle(name):
    return f"{name}.sbom.sigstore.json"


def inventory(tag):
    for prefix, packages in targets(tag):
        yield provenance(prefix)
        for package in packages:
            yield from (package, sbom(package), sbom_bundle(package))


def collect(tag, builds, attestations, destination):
    matrix = list(targets(tag))
    require_entries(builds, {prefix for prefix, _ in matrix})
    require_entries(attestations, {f"sbom-{name}" for _, packages in matrix for name in packages})
    inputs = []
    for prefix, packages in matrix:
        directory = builds / prefix
        names = {provenance(prefix), *packages, *(sbom(name) for name in packages)}
        require_entries(directory, names)
        inputs.extend(directory / name for name in names)
        for name in packages:
            require_file(directory / sbom(name))
            read_sbom(directory / sbom(name))
            evidence = attestations / f"sbom-{name}"
            require_entries(evidence, {sbom_bundle(name)})
            inputs.append(evidence / sbom_bundle(name))
    for path in inputs:
        require_file(path)
    if len({path.name for path in inputs}) != len(inputs):
        raise ValueError("Duplicate release asset names")
    destination.mkdir(parents=True)
    for path in inputs:
        with path.open("rb") as source, (destination / path.name).open("xb") as target:
            shutil.copyfileobj(source, target)


def manifests(tag, directory, verify=False):
    names = set(inventory(tag))
    metadata = MANIFESTS | SIGNATURES if verify else set()
    require_entries(directory, names | metadata)
    for name in names | metadata:
        require_file(directory / name)
    for algorithm in ALGORITHMS:
        contents = "".join(
            f"{digest(directory / name, algorithm)}  {name}\n" for name in sorted(names)
        ).encode("ascii")
        path = directory / f"{algorithm.upper()}SUMS"
        if verify:
            if path.read_bytes() != contents:
                raise ValueError(f"Incorrect checksum manifest: {path}")
        else:
            with path.open("xb") as stream:
                stream.write(contents)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("operation", choices=("matrix", "collect", "verify"))
    parser.add_argument("tag")
    parser.add_argument("directory", nargs="?", type=Path, default=Path("release"))
    args = parser.parse_args()
    if args.operation == "matrix":
        matrix = [{"target": prefix, "package": name}
                  for prefix, packages in targets(args.tag) for name in packages]
        with open(os.environ["GITHUB_OUTPUT"], "a", encoding="utf-8") as output:
            print(f"sboms={json.dumps(matrix, separators=(',', ':'))}", file=output)
    elif args.operation == "collect":
        collect(args.tag, Path("builds"), Path("sbom-evidence"), args.directory)
        manifests(args.tag, args.directory)
    else:
        manifests(args.tag, args.directory, verify=True)


if __name__ == "__main__":
    main()
