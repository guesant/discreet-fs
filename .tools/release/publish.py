# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Publish a verified inventory through an exclusively managed GitHub draft."""

import json
import os
from pathlib import Path
import subprocess

from assets import MANIFESTS, SIGNATURES, digest, inventory, manifests


def gh(*args):
    return subprocess.check_output(["gh", *args], text=True)


def pages(endpoint):
    return [item for page in json.loads(gh("api", "--paginate", "--slurp", endpoint)) for item in page]


def release_for_tag(repo, tag):
    matches = [release for release in pages(f"repos/{repo}/releases?per_page=100") if release["tag_name"] == tag]
    if len(matches) > 1:
        raise ValueError(f"Multiple releases exist for {tag}")
    return matches[0] if matches else None


def require_tag(url, ref, commit):
    remote = subprocess.check_output(["git", "ls-remote", "--exit-code", url, ref, f"{ref}^{{}}"], text=True)
    refs = {name: sha for sha, name in (line.split("\t") for line in remote.splitlines())}
    if refs.get(f"{ref}^{{}}", refs.get(ref)) != commit:
        raise ValueError(f"Remote tag {ref} no longer resolves to {commit}")


def uploaded_assets(repo, release_id, expected):
    actual = {}
    for asset in pages(f"repos/{repo}/releases/{release_id}/assets?per_page=100"):
        name = asset["name"]
        if name in actual or asset["state"] != "uploaded" or asset.get("digest") != expected.get(name):
            raise ValueError(f"Unexpected, incomplete, or mismatched release asset: {name}")
        actual[name] = asset["digest"]
    return actual


def publish(directory, repo, tag, commit, run_id):
    manifests(tag, directory, verify=True)
    names = set(inventory(tag)) | MANIFESTS | SIGNATURES
    expected = {name: f"sha256:{digest(directory / name)}" for name in sorted(names)}
    marker = f"<!-- discreetfs-release run={run_id} commit={commit} -->"
    ref = f"refs/tags/{tag}"
    url = f"https://github.com/{repo}.git"
    require_tag(url, ref, commit)
    release = release_for_tag(repo, tag)
    if release and not release["draft"]:
        if marker not in (release["body"] or ""):
            raise ValueError(f"A different run has already published {tag}")
        verify_published(repo, tag, release)
        return
    if not release:
        gh("release", "create", tag, "--repo", repo, "--draft", "--verify-tag",
           "--title", tag, "--notes", marker, "--generate-notes")
        release = release_for_tag(repo, tag)
    if not release or not release["draft"] or marker not in (release["body"] or ""):
        raise ValueError(f"No draft owned by this workflow run exists for {tag}")
    release_id = release["id"]
    existing = uploaded_assets(repo, release_id, expected)
    for name in sorted(expected.keys() - existing.keys()):
        gh("release", "upload", tag, str(directory / name), "--repo", repo)
    if uploaded_assets(repo, release_id, expected) != expected:
        raise ValueError("GitHub did not receive the complete release inventory")
    require_tag(url, ref, commit)
    published = json.loads(gh("api", "--method", "PATCH", f"repos/{repo}/releases/{release_id}", "-F", "draft=false"))
    verify_published(repo, tag, published)


def verify_published(repo, tag, release):
    if release["draft"]:
        raise ValueError(f"{tag} is still a draft")
    if release["immutable"]:
        gh("release", "verify", tag, "--repo", repo)
    else:
        raise ValueError(f"{tag} is public but mutable. Enable Immutable Releases before publishing another release.")


if __name__ == "__main__":
    publish(
        Path("release"), os.environ["GITHUB_REPOSITORY"], os.environ["GITHUB_REF_NAME"],
        os.environ["RELEASE_COMMIT"], os.environ["GITHUB_RUN_ID"],
    )
