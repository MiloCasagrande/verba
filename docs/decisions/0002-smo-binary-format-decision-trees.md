# ADR-002: sMO Binary Format with Pre-compiled Decision Trees

## Status

Accepted

## Date

2026-10-29

## Context

In early specifications, the `sMO` format defined variant entries with a `Predicate Hash (8 bytes)` and stated that the runtime would parse this hash to evaluate dynamic expressions (`count > 1`, `gender == 'f'`).
This was mathematically impossible: a 64-bit cryptographic or non-cryptographic hash is a one-way digest; dynamic runtime context cannot be evaluated against an opaque hash. Furthermore, early header drafts were 18 bytes, violating 8-byte alignment and causing JavaScript `BigUint64Array` constructor crashes (`RangeError`) and CPU alignment penalties on ARM64.

Key requirements:

- The binary format must support true $O(1)$ string lookup by stable message key (composite hash of `msgctxt` and `msgid`).
- Runtime evaluation must be zero-parser and zero-AST (no runtime compiler, no heavy parser dependency on client or server).
- Strict 8-byte alignment across all tables and standard Little-Endian byte order across all platforms.
- Multidimensional variant selection (e.g. matching `$gender` and `$count`) must resolve deterministically, avoiding Cartesian product bloat.
- Memory footprint must be minimal and suitable for direct zero-copy read (e.g., memory-mapping or typed array slicing in Node/Go/Browser).

## Decision

We design the **`sMO` (Semantic MO) format** around **Pre-compiled Jump Matrices, Aligned Tables, and Compile-Time Invariants**:

1. **32-Byte Aligned Header (`VERB` Magic Bytes) & Little-Endian Standard:** All offsets, tables, and 64-bit values strictly align to 8-byte boundaries (`offset % 8 === 0`), and all integers use Little-Endian.
2. **Compile-Time Zero-Collision Invariant:** `verba compile` guarantees that 64-bit composite hashes (`xxhash64(msgctxt + "\x00" + msgid)`) are globally unique across the project, eliminating the need to store or compare full string keys at runtime.
3. **Pre-compiled 1D Jump Matrices:** Multidimensional selectors (`.match $count $gender`) are unrolled into flat 1D jump tables using fixed strides. Identical translation variants share identical byte offsets (structural deduplication/interning), preventing Cartesian matrix bloat.
4. **Template Segments:** The selected string variant is stored as pre-sliced text offsets and argument indices (`[Literal("Hello, "), Var(0), Literal("!")]`), allowing instant parameter assembly without runtime regex parsing.

## Alternatives Considered

### Runtime Predicate Evaluation from Expression Strings / Bytecode

- **Pros:** Maximum flexibility for arbitrary conditional code expressions.
- **Cons:** Requires shipping a custom bytecode interpreter or AST evaluator in Go, Python, and client-side JavaScript; increases bundle size; risks cross-runtime evaluation discrepancies.
- **Rejected:** Defeats the zero-parser, minimal-dependency requirement for the client-side runtime.

### Standard GNU Gettext MO Format

- **Pros:** Mature format supported by existing C libraries.
- **Cons:** Only supports 1D plural arrays indexed by an integer formula; cannot represent multidimensional selectors, gender, or structured MF2 variants.
- **Rejected:** Incapable of expressing modern linguistic features.

### Uncompiled JSON or Protobuf

- **Pros:** Human-readable (JSON) or standard tooling (Protobuf).
- **Cons:** JSON requires full parse at startup and high memory overhead; Protobuf adds runtime dependencies and does not natively model direct $O(1)$ offset lookups without deserialization.
- **Rejected:** `sMO` provides superior density and zero-copy random access.

## Consequences

- The compiler (`verba compile`) bears the complexity of resolving and unrolling MF2 selectors into binary decision tables.
- Runtime libraries across Go, Python, and JavaScript become extremely compact (under 5KB minified/gzipped in JS), requiring zero external parsing dependencies.
- Runtime selection resolves through array indexing and fast enum comparisons.
- The `Predicate Hash` flaw and JavaScript unaligned `RangeError` are completely eliminated.
