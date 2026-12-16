# Release supply chain

DiscreetFS publishes one global inventory for six targets. Linux packages
include DEB, RPM, TAR.GZ, and ZIP. Windows preview releases contain the NSIS
installer, a portable executable, and ZIP. macOS preview releases contain an
APP in ZIP and a DMG. GitHub's automatically generated source archives are
outside the asset inventory.

```mermaid
flowchart TD
    Tag[Protected version tag] --> Gate[Validate tag, main ancestry and CI]
    Gate --> Package[Build and test packages on six native runners]
    Gate --> Rebuild[Compare two independent Go builds]
    Package --> Inventory[Generate package-specific SPDX]
    Inventory --> Provenance[Attest packages and SPDX files in the build workflow]
    Provenance --> SBOM[Attest each package's SPDX predicate]
    SBOM --> Collect[Collect exact inventory and scan with Trivy]
    Rebuild --> Collect
    Collect --> Sign[Sign both checksum manifests with Cosign]
    Sign --> Verify[Verify manifests, identities, provenance and SPDX]
    Verify --> Draft[Upload to draft and compare remote asset digests]
    Draft --> Release[Publish and verify GitHub release immutability]
```

## Security controls

The release workflow accepts canonical `vMAJOR.MINOR.PATCH` tags. The tag
determines the embedded version. The runner compares the event commit,
checked-out commit, and peeled tag, and requires ancestry on `main`. It
queries the most recent completed push CI run for the exact commit on
`main` and requires success. That run covers build, lint, tests, verification,
and source security checks. Go module tidiness remains advisory. Pull request
dependency review protects changes before merge. Scorecard evaluates
repository practices separately.

Package and SBOM attestations are created inside the same release run.
The native packaging workflow attests its own outputs with
[GitHub Artifact Attestations](https://docs.github.com/en/actions/concepts/security/artifact-attestations)
and exports the original Sigstore JSON bundle for each target. Each bundle
contains SLSA v1 provenance with multiple subjects, including packages and
their SPDX documents. Workflow identity and source metadata are issued by
GitHub Actions. Individual SPDX attestations assert the composition of the
corresponding package. Their signed predicates are compared against the
published SPDX documents. The build produces provenance before the
independent release scan. The existence of an attestation therefore says
nothing about whether the final approval gate passed.

The implementation generates SLSA v1 build provenance. A SLSA Build level
has not been independently assessed or demonstrated. The builder's identity
and subject digests establish how GitHub identifies the run and its outputs.
Source review, branch governance, and the security of the build inputs
remain part of the trust model.

Syft inventories the portable executable directly and examines the contents
extracted from each archive, DEB, RPM, and DMG, or installed by NSIS.
The scan includes both Go programs in the macOS APP. SPDX output is
checked for required document fields and a nonempty package inventory.
Syft can identify embedded Go modules, package metadata, and recognizable
native components. Detection depends on available metadata and cataloger
support. System libraries loaded at runtime, some bundled components,
installer behavior, and license obligations may require independent review.
The NSIS inventory covers installed payload, including the generated
uninstaller, and does not enumerate the NSIS installer engine itself.

The CI source gate uses govulncheck for Go reachability, OSV for lockfile
findings, Trivy for filesystem findings, Gitleaks for credentials, Semgrep
for static analysis, and Zizmor for workflow configuration. The release
gate passes the actual package-specific SPDX documents to Trivy and rejects
HIGH or CRITICAL findings under the existing Trivy policy. Detection depends
on cataloger coverage, identifiers, and the current advisory database.
Scan failures stop publication, including failures to obtain the database.

Cosign generates an ephemeral key in the signer job. GitHub provides an OIDC
identity, Fulcio issues a short-lived certificate, and Sigstore records
transparency and signing-time evidence. The public trust material is
distributed using Sigstore TUF. Checksums establish integrity against a
known manifest. The signature establishes which workflow authenticated that
manifest. Platform signing and notarization have separate trust policies.
See [release verification](release-verification.md) for the exact identity
requirements and offline verification materials.

## Repository setup and first release

Install the project workflow changes on `main` through the normal review
process. A repository administrator must configure these controls once:

1. Require pull requests, CODEOWNERS review, and the `ci-gate` status on
   `main`. Restrict direct pushes and bypass rights.
2. Protect `v*` tags with repository rulesets. Restrict creation to
   authorized maintainers and prevent tag updates and deletes.
3. Enable **Immutable releases** under repository settings. Create the
   `release` environment, restrict deployments to the protected `v*`
   tags, and leave required reviewers disabled for unattended publication.
   Set the environment variable `IMMUTABLE_RELEASES_CONFIGURED` to `true`
   after enabling immutability. The workflow token lacks the Administration
   permission that the immutable-releases settings API requires. The
   variable records the administrator's setup, and the workflow checks
   GitHub's immutability evidence after publication.
4. Keep permissions for the default Actions token read-only. Allow the
   pinned actions and the explicit job-level permissions declared in the
   workflows.

See the official GitHub docs for [immutable releases](https://docs.github.com/en/repositories/releasing-projects-on-github/managing-releases-in-a-repository),
[repository settings API permissions](https://docs.github.com/en/rest/repos/repos#check-if-immutable-releases-are-enabled-for-a-repository),
and [rulesets](https://docs.github.com/en/repositories/configuring-branches-and-merges-in-your-repository/managing-rulesets/about-rulesets).

Wait for CI on the selected `main` commit. From a clean checkout of that
commit, create and push the tag:

```bash
git tag -a v1.0.0 -m "Release v1.0.0"
git push origin refs/tags/v1.0.0
```

Follow the Release workflow. For an existing protected release tag whose
commit contains this workflow, a manual dispatch on that tag runs through
verification and skips publication. A single run owns its draft, and GitHub's
per-tag concurrency group serializes workflow publication. Draft assets
are uploaded without replacement. The workflow compares the GitHub REST
API's SHA-256 digests and asset inventory before publishing. A published
release is only checked during a rerun.

If publication fails after an upload, rerun the failed publish job so it
uses the existing verified Actions artifacts. Matching assets are reused.
An unrelated draft, an uploaded asset with a different digest, or an asset
left in a failed upload state requires maintainer review. Keep the release
in draft and remove the rejected asset or draft after diagnosing the
failure. If the release is public and GitHub reports it is mutable, correct
repository settings before any future release and investigate the public
release. Restrict external writers during publication to avoid races
between the asset check and GitHub's publish operation.

Renovate updates pinned actions and the Syft version and checksum-manifest
digest together. Each native Syft download is checked against that pinned
manifest. Release scanning uses the Linux Trivy archive already pinned in
the mise lockfile.
