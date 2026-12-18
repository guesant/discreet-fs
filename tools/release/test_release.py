# SPDX-FileCopyrightText: 2026 Gabriel R. Antunes
# SPDX-License-Identifier: GPL-3.0-or-later
"""Offline tests for release inputs and publication state transitions."""

import json
from pathlib import Path
import subprocess
import tempfile
import unittest
from unittest.mock import patch

import assets
import publish
import verify

TAG = "v1.2.3"
SPDX = {
    "spdxVersion": "SPDX-2.3",
    "dataLicense": "CC0-1.0",
    "SPDXID": "SPDXRef-DOCUMENT",
    "documentNamespace": "https://example.org/spdx/test",
    "creationInfo": {"creators": ["Tool: test"]},
    "packages": [{"name": "example", "SPDXID": "SPDXRef-Package"}],
}


class AssetsTest(unittest.TestCase):
    def setUp(self):
        temporary = tempfile.TemporaryDirectory()
        self.addCleanup(temporary.cleanup)
        self.root = Path(temporary.name)
        self.builds = self.root / "builds"
        self.evidence = self.root / "evidence"
        self.output = self.root / "release"
        self.prefix, names = next(assets.targets(TAG))
        self.name = names[0]
        for prefix, packages in assets.targets(TAG):
            job = self.builds / prefix
            job.mkdir(parents=True)
            (job / assets.provenance(prefix)).write_text("provenance")
            for name in packages:
                (job / name).write_text("artifact")
                (job / assets.sbom(name)).write_text(json.dumps(SPDX))
                bundle = self.evidence / f"sbom-{name}" / assets.sbom_bundle(name)
                bundle.parent.mkdir(parents=True)
                bundle.write_text("sbom attestation")

    def collect(self):
        assets.collect(TAG, self.builds, self.evidence, self.output)

    def complete(self):
        self.collect()
        assets.manifests(TAG, self.output)
        for name in assets.SIGNATURES:
            (self.output / name).write_text("signature")

    def test_checksum_manifests(self):
        self.complete()
        assets.manifests(TAG, self.output, verify=True)
        for algorithm in assets.ALGORITHMS:
            manifest = self.output / f"{algorithm.upper()}SUMS"
            self.assertEqual(
                sorted(assets.inventory(TAG)),
                [line.split("  ")[1] for line in manifest.read_text().splitlines()],
            )

    def test_tampered_artifact(self):
        self.complete()
        (self.output / self.name).write_text("modified")
        with self.assertRaisesRegex(ValueError, "Incorrect checksum"):
            assets.manifests(TAG, self.output, verify=True)

    def test_duplicate_checksum(self):
        self.complete()
        path = self.output / "SHA512SUMS"
        path.write_bytes(path.read_bytes() * 2)
        with self.assertRaisesRegex(ValueError, "Incorrect checksum"):
            assets.manifests(TAG, self.output, verify=True)

    def test_missing_provenance(self):
        (self.builds / self.prefix / assets.provenance(self.prefix)).unlink()
        with self.assertRaisesRegex(ValueError, "missing"):
            self.collect()

    def test_partial_matrix(self):
        (self.builds / self.prefix).rename(self.root / "incomplete")
        with self.assertRaisesRegex(ValueError, "missing"):
            self.collect()

    def test_duplicate_package_across_jobs(self):
        other = next(prefix for prefix, _ in assets.targets(TAG) if prefix != self.prefix)
        (self.builds / other / self.name).write_text("duplicate")
        with self.assertRaisesRegex(ValueError, "unexpected"):
            self.collect()

    def test_malformed_asset_name(self):
        (self.builds / self.prefix / "package#label").write_text("unexpected")
        with self.assertRaisesRegex(ValueError, "unexpected"):
            self.collect()

    def test_symlink_cannot_escape_inventory(self):
        path = self.builds / self.prefix / assets.sbom(self.name)
        outside = self.root / "outside.json"
        path.rename(outside)
        path.symlink_to(outside)
        with self.assertRaisesRegex(ValueError, "regular file"):
            self.collect()

    def test_invalid_sbom(self):
        (self.builds / self.prefix / assets.sbom(self.name)).write_text("{}")
        with self.assertRaisesRegex(ValueError, "Invalid or empty SPDX"):
            self.collect()

    def test_malformed_tags(self):
        for tag in ("v01.2.3", "../../v1.2.3", "v1.2.3\n", "v1.2.3-rc1", "v1.2"):
            with self.subTest(tag=tag), self.assertRaisesRegex(ValueError, "Expected a release tag"):
                list(assets.targets(tag))

    def test_failed_signature_stops_verification(self):
        self.complete()
        with patch.object(verify.subprocess, "run", side_effect=subprocess.CalledProcessError(1, "cosign")) as run:
            with self.assertRaises(subprocess.CalledProcessError):
                verify.verify(self.output, "owner/repo", f"refs/tags/{TAG}", "commit")
        self.assertIn(
            f"https://github.com/owner/repo/.github/workflows/release.yml@refs/tags/{TAG}",
            run.call_args.args[0],
        )

    def test_sbom_predicate_must_match(self):
        self.complete()
        response = [{"verificationResult": {"statement": {"predicate": {}}}}]
        with patch.object(verify.subprocess, "run"), patch.object(verify, "verify_attestation", return_value=response):
            with self.assertRaisesRegex(ValueError, "predicate differs"):
                verify.verify(self.output, "owner/repo", f"refs/tags/{TAG}", "commit")

    def test_provenance_rejection_stops_verification(self):
        self.complete()
        with patch.object(verify.subprocess, "run"), patch.object(
            verify.subprocess, "check_output", side_effect=subprocess.CalledProcessError(1, "gh")
        ) as gh:
            with self.assertRaises(subprocess.CalledProcessError):
                verify.verify(self.output, "owner/repo", f"refs/tags/{TAG}", "other-commit")
        command = gh.call_args.args[0]
        for flag, value in (("--source-digest", "other-commit"), ("--source-ref", f"refs/tags/{TAG}"),
                            ("--signer-workflow", "owner/repo/.github/workflows/package.yml")):
            self.assertEqual(command[command.index(flag) + 1], value)


class PublicationTest(unittest.TestCase):
    def test_retargeted_tag(self):
        ref = f"refs/tags/{TAG}"
        with patch.object(publish.subprocess, "check_output", return_value=f"tag\t{ref}\nother\t{ref}^{{}}\n"):
            with self.assertRaisesRegex(ValueError, "no longer resolves"):
                publish.require_tag("https://example.org/repo.git", ref, "commit")

    def test_digest_mismatch(self):
        with patch.object(publish, "pages", return_value=[{"name": "a", "state": "uploaded", "digest": "bad"}]):
            with self.assertRaisesRegex(ValueError, "mismatched"):
                publish.uploaded_assets("owner/repo", 1, {"a": "correct"})

    def test_mutable_public_release_fails(self):
        with self.assertRaisesRegex(ValueError, "public but mutable"):
            publish.verify_published("owner/repo", TAG, {"draft": False, "immutable": False})

    def test_immutable_release_verification(self):
        with patch.object(publish, "gh") as gh:
            publish.verify_published("owner/repo", TAG, {"draft": False, "immutable": True})
        gh.assert_called_once_with("release", "verify", TAG, "--repo", "owner/repo")

    def test_upload_failure_leaves_draft(self):
        marker = "<!-- discreetfs-release run=42 commit=commit -->"
        draft = {"draft": True, "body": marker, "id": 1}
        with patch.object(publish, "manifests"), patch.object(publish, "digest", return_value="file"), patch.object(
            publish, "require_tag"
        ), patch.object(publish, "release_for_tag", return_value=draft), patch.object(
            publish, "uploaded_assets", return_value={}
        ), patch.object(publish, "gh", side_effect=subprocess.CalledProcessError(1, "gh")) as gh:
            with self.assertRaises(subprocess.CalledProcessError):
                publish.publish(Path("release"), "owner/repo", TAG, "commit", "42")
        self.assertEqual(gh.call_args.args[:2], ("release", "upload"))
        self.assertEqual(gh.call_count, 1)

    def test_retry_checks_published_release_without_uploading(self):
        published = {"draft": False, "immutable": True, "body": "<!-- discreetfs-release run=42 commit=commit -->"}
        with patch.object(publish, "manifests"), patch.object(publish, "digest", return_value="file"), patch.object(
            publish, "require_tag"
        ), patch.object(publish, "release_for_tag", return_value=published), patch.object(publish, "gh") as gh:
            publish.publish(Path("release"), "owner/repo", TAG, "commit", "42")
            with self.assertRaisesRegex(ValueError, "different run"):
                publish.publish(Path("release"), "owner/repo", TAG, "commit", "43")
        gh.assert_called_once_with("release", "verify", TAG, "--repo", "owner/repo")


if __name__ == "__main__":
    unittest.main()
