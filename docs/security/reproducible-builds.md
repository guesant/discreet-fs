# Reproduce Go binaries

The release workflow builds the main Go CLI for Linux, Windows, and
macOS on AMD64 and ARM64. Two GitHub runner jobs independently cross-build
the same targets with fresh Go build and module caches. The comparison job
checks SHA-256 for all six outputs. CI builds the binaries with the exact
Go version in `go.mod` and disables implicit toolchain switching. Build
inputs include `go.mod`, `go.sum`, the committed source, the target OS
and architecture, and Go's default build constraints.

Use two clean checkouts of the same tag, with the pinned Go compiler
provided by the documented [Lima development workflow](../development/README.md).
Run the following inside each guest checkout:

```bash
export GITHUB_REF_TYPE=tag GITHUB_REF_NAME=v1.0.0
bash .tools/release/reproduce.sh .build/binary-hashes.txt
```

Before running, confirm the published commit in both workspaces:

```bash
git rev-parse HEAD
```

Compare the two `.build/binary-hashes.txt` files with:

```bash
diff -u .build/binary-hashes.txt /path/to/other/.build/binary-hashes.txt
```

The build uses `-trimpath`, read-only module
resolution, default target architecture features, explicit `CGO_ENABLED=0`,
and VCS metadata from a clean checkout. The build script sets UTC and the C
locale, controls file permissions, and derives `SOURCE_DATE_EPOCH` from
the commit timestamp. Matching hashes show agreement between those builds.
To compare a distributed Linux or Windows CLI, extract the executable and
compare its SHA-256 to the relevant local binary. The macOS distributor
applies ad hoc code signing after this binary comparison.

The reproducibility check covers the primary Go CLI before packaging and
platform signing. It does not cover the macOS launcher or assert that the
native packaging runners reproduce the cross-built outputs. Linux TAR.GZ
and ZIP normalize file permissions, timestamps, order and archive metadata
where the available tools support it. DEB, RPM, ZIP and NSIS on Windows,
and APP ZIP and DMG on macOS require independent package comparisons
before claiming byte-for-byte reproducibility. Package tools, runner
images, test container images, native libraries and filesystem metadata can
introduce differences. Signed or notarized artifacts may also include
time-dependent cryptographic evidence.

If binary hashes differ, compare Go versions, VCS metadata, working trees,
module checksums, target flags and runner images. Inspect binary build details
with this command:

```bash
go version -m PATH_TO_BINARY
```

Diffoscope can help inspect package differences when available.
Future cgo builds should record and pin the native compiler, SDK and
runtime dependencies before extending the reproducibility gate.
