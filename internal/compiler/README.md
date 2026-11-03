# Binary sMO Compiler (`internal/compiler`)

## Overview

`internal/compiler` implements the Ahead-of-Time (AoT) binary packaging pipeline that compiles `.po` translation catalogs into high-performance `sMO` (Semantic MO) binaries. It pre-computes decision trees, embeds CLDR modulo bytecode, and arranges data with strict 8-byte alignment for zero-parser, zero-copy runtime reading.

## Interface

- `type Compiler struct`: Coordinates catalog planning, string pooling, variant indexing, and binary serialization.
- `func NewCompiler(locale string) *Compiler`: Instantiates compiler configured with locale-specific CLDR rules.
- `func (c *Compiler) CompileFile(poPath, outPath string) error`: Compiles a `.po` file into an `sMO` binary file.
- `func (c *Compiler) CompileCatalog(cat *po.Catalog, outPath string) error`: Serializes an in-memory `po.Catalog` to disk.
- `func (c *Compiler) CompileEntries(entries []po.Entry, outputPath string) error`: Serializes a slice of `po.Entry` records.
- `type Hasher struct`: xxHash64 streaming hasher for string keys.
- `func NewHasher(seed uint64) *Hasher`: Creates a hasher initialized with a given 64-bit seed.
- `func FindCollisionFreeSeed(entries []po.Entry) (*Hasher, error)`: Identifies a collision-free xxHash64 seed for the catalog.

## Invariants

- Primary header is strictly 32 bytes with magic signature `VERB` (`0x56 0x45 0x52 0x42`).
- All multi-byte integers (`uint16`, `uint32`, `uint64`) use Standard Little-Endian byte order.
- All sub-tables, hash indices, and 64-bit values align to 8-byte boundaries (`offset % 8 == 0`).
- Hash table lookups use collision-free xxHash64 composite hashes (`msgctxt + "\0" + msgid`).
- Pre-compiles all selection rules and variants into fixed offsets; runtimes never perform runtime parsing.

## Side Effects

- Writes compiled binary files (`.smo`) to target filesystem locations.

## Verification

- Run: `go test -v ./internal/compiler/...`
- Run: `go test -bench=. -benchmem ./internal/compiler/...`
