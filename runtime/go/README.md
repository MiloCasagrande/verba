# Verba Go Runtime (`runtime/go`)

## Overview

`runtime/go` is the reference Go runtime reader for compiled Verba `sMO` translation binaries. It provides zero-parser, zero-allocation translation resolution directly from memory-mapped or buffered binary data with full support for plurals, context disambiguation, variable interpolation, and bidirectional text isolation.

## Interface

- `func LoadFile(path string) (*Catalog, error)`: Reads and parses an `sMO` binary file from disk.
- `func LoadBytes(data []byte) (*Catalog, error)`: Parses an `sMO` catalog from an in-memory byte slice.
- `type Catalog struct`: Thread-safe, read-only translation catalog representation.
- `func (c *Catalog) T(id string, options ...any) string`: Resolves a localized string by ID with optional arguments, context, and fallbacks.
- `func (c *Catalog) Lookup(msgctxt, msgid string) (string, bool)`: Performs zero-allocation static message lookup.
- `type Runtime struct`: Multi-catalog runtime manager supporting dynamic locale switching.
- `type Args map[string]any`: Map of interpolation arguments.
- `func Context(ctx string) Option`: Specifies translation context disambiguation.
- `func Fallback(fb string) Option`: Specifies fallback string if ID is missing.
- Subdirectories:
  - [HTTP Middleware & Templates](./middleware/README.md): HTTP request locale negotiation and Go `html/template` integration.

## Invariants

- **Zero-Allocation Hot Path**: Static string lookups achieve strictly 0 heap allocations per operation (`0 allocs/op`) using pooled xxHash64 digests.
- **Strict 8-Byte Alignment**: Validates `VERB` header signature and guarantees `offset % 8 == 0` for all internal sub-tables.
- **Zero Runtime Parser**: Evaluates plural rules using embedded 8-byte CLDR modulo bytecode without runtime ICU or MF2 parsing.
- **BiDi Isolation**: Injects First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`) marks for arguments interpolated into right-to-left locales.
- **Concurrency**: `Catalog` instances are immutable and fully thread-safe for concurrent read access across goroutines.

## Side Effects

- `LoadFile` reads binary data from the filesystem.
- `LoadBytes`, `Lookup`, and `T` have no external side effects and operate purely on buffered memory.

## Verification

- Run: `go test -v ./runtime/go/...`
- Run: `go test -bench=. -benchmem ./runtime/go/...`
