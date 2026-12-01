# ADR-007: sMO v2 with 32-Bit Offsets, Named Variables, and Generic Plural Bytecode

## Status

Accepted. Supersedes the binary layout parts of [ADR-002](0002-smo-binary-format-decision-trees.md) and the bytecode encoding in [ADR-004](0004-isomorphic-runtime-canonical-cldr.md).

## Date

2026-12-01

## Context

A review before the first public release found that sMO v1 could not be fixed without changing the format:

1. **16-bit offsets**: string and variant offsets were `uint16`, so any catalog larger than 64 KiB (about 1,000 messages) silently returned wrong or garbage text.
2. **Anonymous variables**: variables were stored as positional indexes without names. Runtimes guessed the mapping from argument names, so `"Hello {name}, you have {count} messages"` rendered as `"Hello 5, you have Alice messages"`, and translations that reorder variables broke.
3. **Per-language plural code**: the 8-byte bytecode had no category field and no way to express "or" or moduli above 65,535. Each runtime hard-coded its own rules instead, and they disagreed: C and Rust picked the wrong Russian and Polish forms.
4. **8-byte locale IDs** truncated tags such as `zh_Hant_TW`.

## Decision

Bump the format to version 2 (see [Data Model and Format](../specs/data_model_and_format.md)):

- All in-file offsets and lengths are `uint32` or wider.
- Variable segments store the variable's name in the string pool; runtimes look arguments up by name.
- Jump matrices store the selector name, 32-bit variant offsets, and exact-match entries for MF2 numeric keys such as `0`.
- Plural rules come from the CLDR plural data embedded in the compiler (`internal/cldr/data/plurals.json`, Unicode License v3) and compile into 16-byte instructions (`CATEGORY`, `OR`, `IN`, `NOT_IN`, `RANGE`) stored per locale. All runtimes share one generic evaluator.
- Locale descriptors are 40 bytes with 16-byte IDs and a pointer to the locale's plural table.
- `msgstr[N]` forms are mapped to categories through the catalog's `Plural-Forms` header.
- Hash collisions and duplicate messages fail compilation instead of changing a seed the runtimes cannot know.

Runtimes reject version 1 files; recompile catalogs with `verba compile`.

## Consequences

- Catalogs can grow to 4 GiB, and translations may reorder variables freely.
- Supporting a new language only needs its CLDR rules in the compiler, not changes to five runtimes.
- Files grow slightly (12-byte segments instead of 5-byte ones), and existing `.smo` files must be recompiled.
- Multi-variable selectors (`.match $count $gender`) remain unsupported and now fail to compile instead of silently picking the default variant.
