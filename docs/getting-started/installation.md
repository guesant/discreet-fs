# Install DiscreetFS

Download the artifact for your OS and architecture from a successful
[Package installers run](https://github.com/guesant/discreet-fs/actions/workflows/package.yml).
Each download contains the packages for one target and a `SHA256SUMS` file.

Packages built from a version tag have a GitHub build provenance attestation.
After extracting the downloaded artifact, verify the package you plan to install
by replacing `PACKAGE` with its filename.

```bash
gh attestation verify ./PACKAGE --repo guesant/discreet-fs
```

## Platform support

| Platform | Builds for x64 and ARM64 | Discovery, projection previews, and profiles | Mounting and mount management |
| --- | --- | --- | --- |
| Linux | DEB, RPM, TAR.GZ, ZIP | Available | Available |
| macOS | APP in ZIP, DMG | Preview | Planned |
| Windows | Setup EXE, portable EXE, ZIP | Preview | Planned |

Before installing, compare the checksum with its entry in `SHA256SUMS`.
Run the executable without arguments in an interactive terminal to open the TUI.

### Linux

Verify the download.

```bash
sha256sum -c SHA256SUMS
```

For the DEB, replace `PACKAGE` with the package's filename stem.

```bash
sudo apt install ./PACKAGE.deb
```

For the RPM on Fedora, replace `PACKAGE` with its filename stem.

```bash
sudo dnf install ./PACKAGE.rpm
```

For a portable install, extract the TAR.GZ or ZIP and run the following from
the extracted directory.

```bash
./discreetfs --help
```

Mounting uses the Linux FUSE adapter. Your user needs access to `/dev/fuse`
and the `fusermount3` helper on PATH. Install the `fuse3` package when using
a portable archive or source build. Containers and restricted environments
may prohibit mounting even when the device exists.

### macOS

Verify the download.

```bash
shasum -a 256 -c SHA256SUMS
```

Extract the APP from its ZIP or open the DMG and drag the app to Applications.
Double-click the app to open the TUI in Terminal. For CLI use, run the following
from inside the bundle.

```bash
Contents/MacOS/discreetfs
```

The app is ad hoc signed without notarization, so Gatekeeper may block it.

### Windows

Replace `FILE` with the downloaded file and compare the result with the entry
in `SHA256SUMS`.

```powershell
Get-FileHash -Algorithm SHA256 FILE
```

Run the portable EXE from PowerShell or run the setup
EXE and open **DiscreetFS Preview** from the Start menu. Setup installs for
the current user and preserves profiles on uninstall. The ARM64 setup EXE
uses Windows x86 emulation to install the native ARM64 program.

## Build from source

Use the Go toolchain declared in [go.mod](https://github.com/guesant/discreet-fs/blob/main/go.mod). From the repository
root, build the executable.

```bash
go build ./src/cmd/discreetfs
```

On Linux and macOS, confirm it starts from the current directory.

```bash
./discreetfs --help
```

On Windows, check the EXE from PowerShell.

```powershell
.\discreetfs.exe --help
```

Builds with cgo enabled may also require a C compiler.

Use the [quick-start tutorial](quick-start.md) to try a projection or the
[development workflow](../development/README.md) to run the project checks.
