# Verify a release

Use a recent Cosign v3 and GitHub CLI that support Sigstore bundles,
`--source-ref`, and `--source-digest`. Set the release tag and full source
commit from a trusted reference. For an annotated tag, Git's
`refs/tags/<tag>^{}` resolves the underlying commit. The worked examples
use `v1.0.0`. Replace the version and filenames for the release you select.

## Integrity and workflow signature

Download the assets from the [GitHub releases page](https://github.com/guesant/discreet-fs/releases)
or run this in an empty directory:

```bash
gh release download v1.0.0 -R guesant/discreet-fs
```

directory. The global manifests cover packages, SPDX documents and GitHub
attestation bundles. Download the entire asset set to run either manifest
check in full. Cosign verifies the manifest itself and the identity that
signed it.

On Linux, run:

```bash
tag=v1.0.0
for manifest in SHA256SUMS SHA512SUMS; do
  cosign verify-blob --bundle "${manifest}.sigstore.json" \
    --certificate-oidc-issuer https://token.actions.githubusercontent.com \
    --certificate-identity "https://github.com/guesant/discreet-fs/.github/workflows/release.yml@refs/tags/${tag}" \
    "${manifest}" || exit 1
done
sha256sum --check SHA256SUMS && sha512sum --check SHA512SUMS
```

On macOS, run the same Cosign loop with these digest commands:

```bash
shasum -a 256 -c SHA256SUMS && shasum -a 512 -c SHA512SUMS
```

On Windows, PowerShell can verify both manifests and a selected asset:

```powershell
$tag = 'v1.0.0'
$file = 'discreetfs-preview-1.0.0-windows-amd64-setup.exe'
foreach ($algorithm in 'SHA256', 'SHA512') {
    $manifest = "${algorithm}SUMS"
    cosign verify-blob --bundle "${manifest}.sigstore.json" `
        --certificate-oidc-issuer 'https://token.actions.githubusercontent.com' `
        --certificate-identity "https://github.com/guesant/discreet-fs/.github/workflows/release.yml@refs/tags/$tag" `
        $manifest
    if ($LASTEXITCODE -ne 0) { throw 'Manifest signature verification failed' }
    $actual = (Get-FileHash -LiteralPath $file -Algorithm $algorithm).Hash.ToLowerInvariant()
    $matches = @(Get-Content -LiteralPath $manifest | Where-Object { $_ -ceq "$actual  $file" })
    if ($matches.Count -ne 1) { throw "Missing or incorrect $algorithm checksum for $file" }
}
```

For one asset, run one of these commands on Linux or macOS:

```bash
sha256sum FILE
shasum -a 256 FILE
```

and compare its digest and exact filename against the verified manifest.
Use one of these commands to make the equivalent SHA-512

```bash
sha512sum FILE
shasum -a 512 FILE
```

comparison. An unauthenticated checksum can be changed alongside the
download.

## Build provenance and composition

The following command is valid in Bash and PowerShell as a single line.
Replace `FILE` with a package or its SPDX filename and `COMMIT` with the
peeled commit ID. This example uses the GitHub service to find the bundle.

```text
gh attestation verify FILE --repo guesant/discreet-fs --signer-workflow guesant/discreet-fs/.github/workflows/package.yml --source-ref refs/tags/v1.0.0 --source-digest COMMIT --deny-self-hosted-runners
```

For local evidence add `--bundle BUNDLE`. Each target has one provenance
bundle, for example:

| Download | Target provenance bundle |
| --- | --- |
| `discreetfs-1.0.0-linux-amd64.deb` | `discreetfs-1.0.0-linux-amd64.provenance.sigstore.json` |
| `discreetfs-preview-1.0.0-windows-amd64-setup.exe` | `discreetfs-preview-1.0.0-windows-amd64.provenance.sigstore.json` |
| `discreetfs-preview-1.0.0-darwin-arm64.dmg` | `discreetfs-preview-1.0.0-darwin-arm64.provenance.sigstore.json` |

Each package also has a `FILE.spdx.json` and a `FILE.sbom.sigstore.json`.
Verify the package's SPDX predicate and inspect the signed inventory:

```text
gh attestation verify FILE --repo guesant/discreet-fs --signer-workflow guesant/discreet-fs/.github/workflows/release.yml --source-ref refs/tags/v1.0.0 --source-digest COMMIT --deny-self-hosted-runners --predicate-type https://spdx.dev/Document/v2.3 --bundle FILE.sbom.sigstore.json --format json --jq '.[0].verificationResult.statement.predicate'
```

Compare the returned predicate with the distributed SPDX document as JSON.
If the objects differ, treat that document as unverified. Inspect the
`packages` array for package names, versions, declared licenses and
external references. Compare the module inventory with
the following command where the Go toolchain is available:

```bash
go version -m PATH_TO_EXTRACTED_BINARY
```

The evidence associates bytes, workflow identity, and reported composition.
Code review and vulnerability analysis answer different questions.

## Verify offline and check immutable release metadata

While online, obtain the assets and bundles, record the tag and commit
through a trusted channel, and obtain current verification roots from
the official [Sigstore configuration](https://docs.sigstore.dev/cosign/system_config/custom_components/)
and [GitHub offline verification instructions](https://docs.github.com/en/actions/how-tos/secure-your-work/use-artifact-attestations/verify-attestations-offline).
Run this command and retain

```bash
gh attestation trusted-root > github-trusted-root.jsonl
```

the result independently of the downloaded assets. Supply
`--custom-trusted-root github-trusted-root.jsonl` with the local bundle
when invoking the GitHub CLI offline:

```bash
gh attestation verify --custom-trusted-root github-trusted-root.jsonl
```

Cosign can verify its
retained bundles with `--trusted-root` and a trusted Sigstore root file.
The root material must cover the certificate, log and signing-time
verification keys applicable at signing time.

GitHub API discovery, downloading trust roots and querying GitHub release
metadata require connectivity. For an immutable release, GitHub CLI also
provides a release-wide verification and an asset comparison:

```bash
gh release verify v1.0.0 --repo guesant/discreet-fs
gh release verify-asset v1.0.0 discreetfs-1.0.0-linux-amd64.deb --repo guesant/discreet-fs
```

See [reproducible builds](reproducible-builds.md) for independent build
comparison.
