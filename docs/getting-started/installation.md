# Install DiscreetFS on Linux

Build the CLI and terminal interface from a checkout with the Go toolchain
declared in [go.mod](../../go.mod). The repository documents source builds as
its installation path. See the [development workflow](../development/README.md)
for the pinned Mise and Lima environment.

## Requirements

- Linux with FUSE available to your user through `/dev/fuse`. A container or
  restricted environment may prohibit mounting even when the device exists.
- The FUSE 3 helper `fusermount3` on your PATH. On Ubuntu the package is
  `fuse3`, also installed by the [Lima provisioning script](../../.config/lima/provision/dependencies.sh).
- Go and access to the module dependencies for a source build. With cgo
  enabled, Go also needs a C compiler such as GCC. The configured
  development and CI guest is Ubuntu 24.04 on x86-64. Other Linux environments
  depend on compatible Go and FUSE support.

Run these steps from the checkout root.

1. Build the executable.

   ```bash
   mkdir -p .build
   go build -o .build/discreetfs ./src/cmd/discreetfs
   ```

2. Install the executable for your user.

   ```bash
   mkdir -p "$HOME/.local/bin"
   install -m 0755 .build/discreetfs "$HOME/.local/bin/discreetfs"
   ```

3. Add the installation directory to this shell’s PATH and confirm that the CLI opens its help.

   ```bash
   export PATH="$HOME/.local/bin:$PATH"
   discreetfs --help
   ```

Add the PATH entry to your shell configuration if needed for later sessions.
Run the [quick-start tutorial](quick-start.md) in the same environment where
you intend to mount. See the [roadmap](../project/roadmap.md) for distribution
and platform plans.
