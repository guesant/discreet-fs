# Projection algorithm and naming

The [projection domain](https://github.com/guesant/discreet-fs/tree/main/src/internal/domain/projection) builds a
virtual tree from names supplied by directory discovery. The same domain
logic serves CLI and TUI previews and the mounted filesystem.

For each valid source name, normalize to NFC, uppercase using Go's Unicode
mapping, then normalize again to NFC. Insert the normalized name into the
[trie](https://github.com/guesant/discreet-fs/tree/main/src/internal/domain/trie), incrementing a count for each prefix.
Compact walks that trie until it finds a count of one. If it reaches the end
without finding one, it uses the whole normalized name. Expanded starts with
the whole normalized name regardless of counts.

```mermaid
flowchart TD
    Names["Validate and normalize source names"] --> Trie["Count prefixes in the trie"]
    Trie --> Compact["Compact: first count of one, or whole name"]
    Names --> Expanded["Expanded: whole normalized name"]
    Compact --> Insert["Insert one component per rune"]
    Expanded --> Insert
    Insert --> Terminal["Append original terminal name"]
    Terminal --> Check["Reject collisions and overlong virtual paths"]
```

For Amber, AmberLabs, and AmberWorks, the Compact paths are
`A/M/B/E/R/Amber/`, `A/M/B/E/R/L/AmberLabs/`, and
`A/M/B/E/R/W/AmberWorks/`. Amber is itself a shared prefix and takes the
whole-name fallback.

Each normalized rune becomes a component, with a dot encoded as `%2E`.
This is rune decomposition and can split a user-perceived character.
The terminal name is kept exactly as the source reports it. For example,
`Amber` and `amber` share a normalized prefix and can coexist as distinct
terminals in a case-sensitive source. A terminal can still collide with a
synthetic branch. With source names `A` and `AA`, for example, both the
terminal `A` and a synthetic `A` are needed immediately under `A/`.
Construction fails in that case.

Names must be valid UTF-8 virtual path components of at most 255 bytes. The
builder checks virtual path length against a 4096-byte limit, including a
combined projection root when present. Children are ordered by name. Readers
of the live mount keep the last valid snapshot if construction fails during
a refresh. See [FUSE adapter behavior](filesystem.md).
