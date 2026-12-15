# Projection strategies

DiscreetFS maps the immediate real subdirectories of a source directory into a
prefix tree, also called a trie. Each projected path ends with the original
directory name. Below that terminal directory, the usual hierarchy of files and
subdirectories is available. Loose files and symbolic links at the source root
are omitted. Hidden real directories are included.

Suppose the source contains Amber, Amble, Cedar, Cinder, and Quartz.

| Source directory | Compact path | Expanded path |
| --- | --- | --- |
| Amber | `A/M/B/E/Amber/` | `A/M/B/E/R/Amber/` |
| Amble | `A/M/B/L/Amble/` | `A/M/B/L/E/Amble/` |
| Cedar | `C/E/Cedar/` | `C/E/D/A/R/Cedar/` |
| Cinder | `C/I/Cinder/` | `C/I/N/D/E/R/Cinder/` |
| Quartz | `Q/Quartz/` | `Q/U/A/R/T/Z/Quartz/` |

**Compact** uses the Shortest Unique Prefix (SUP) for each directory name. It
uses the whole normalized name when no unique prefix exists. Adding, removing,
or renaming a neighbor can change a Compact path.

**Expanded** uses every character of the normalized name. An individual path
is independent of its neighbors as long as the complete tree builds without a
collision.

The **combined projection** puts both views under `Compact/` and `Expanded/`
by default. Use custom root names when they help distinguish the two views.
Both reference the same source, so an edit through one view affects the file
visible through the other.

Use [`tree` and `paths`](../reference/cli.md#preview-and-resolve-projections) to
check a source before mounting. The [projection algorithm](../architecture/projection.md)
covers Unicode normalization, collisions, and fallback behavior.
