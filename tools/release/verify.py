# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Verify the release inventory and all cryptographic evidence."""

import json
import os
from pathlib import Path
import subprocess

from assets import MANIFESTS, manifests, provenance, read_sbom, sbom, sbom_bundle, targets

ISSUER = "https://token.actions.githubusercontent.com"


def verify_attestation(path, bundle, repo, workflow, ref, commit, predicate_type):
    return json.loads(subprocess.check_output([
        "gh", "attestation", "verify", str(path), "--repo", repo,
        "--signer-workflow", f"{repo}/.github/workflows/{workflow}",
        "--source-ref", ref, "--source-digest", commit,
        "--deny-self-hosted-runners", "--bundle", str(bundle),
        "--predicate-type", predicate_type, "--format", "json",
    ]))


def verify(directory, repo, ref, commit):
    tag = ref.removeprefix("refs/tags/")
    manifests(tag, directory, verify=True)
    for manifest in sorted(MANIFESTS):
        subprocess.run([
            "cosign", "verify-blob", "--bundle", str(directory / f"{manifest}.sigstore.json"),
            "--certificate-oidc-issuer", ISSUER,
            "--certificate-identity", f"https://github.com/{repo}/.github/workflows/release.yml@{ref}",
            str(directory / manifest),
        ], check=True)
    for prefix, packages in targets(tag):
        for package in packages:
            for name in (package, sbom(package)):
                verify_attestation(
                    directory / name, directory / provenance(prefix), repo, "package.yml",
                    ref, commit, "https://slsa.dev/provenance/v1",
                )
            results = verify_attestation(
                directory / package, directory / sbom_bundle(package), repo, "release.yml",
                ref, commit, "https://spdx.dev/Document/v2.3",
            )
            published_sbom = read_sbom(directory / sbom(package))
            if not results or any(
                result["verificationResult"]["statement"]["predicate"] != published_sbom
                for result in results
            ):
                raise ValueError(f"The verified SPDX predicate differs from {sbom(package)}")


if __name__ == "__main__":
    verify(Path("release"), os.environ["GITHUB_REPOSITORY"], os.environ["GITHUB_REF"], os.environ["RELEASE_COMMIT"])
