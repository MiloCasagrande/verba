# ADR-005: Multi-Runtime Architecture and Zero-Copy API Boundaries

## Status

Accepted

## Date

2026-10-29

## Context

Phase 1 established the `verba` CLI compiler and golden `sMO` binary vectors. Phase 2 requires implementing zero-parser runtimes across four primary environments:

1. **Go** (Server-side rendering, microservices, zero allocations)
2. **TypeScript / JavaScript** (Browser hydration, Node.js SSR, WebAssembly edge, <5KB footprint)
3. **Python** (Django, FastAPI, data pipelines, zero-copy `memoryview`)
4. **Rust / C** (Native libraries, C-FFI, embedded systems, high-performance WebAssembly module)

Without a unified architectural agreement on directory structure, runtime API surface, and zero-copy memory abstractions, each runtime library risks inventing divergent conventions, violating the 8-byte alignment guarantees, or introducing allocation overheads.

## Decision

We establish the following standards for all Verba runtimes:

### 1. Repository Directory Structure

Runtime packages will live in a top-level `runtime/` directory:

```text
runtime/
├── go/             # Native Go runtime package (github.com/MiloCasagrande/verba/runtime/go)
├── js/             # TypeScript/JavaScript npm package (@verba/runtime)
├── python/         # Typed Python package (verba)
└── core/           # Rust core engine (libverba & Wasm target)
```

### 2. Universal Runtime API Surface

Every runtime must expose an ergonomic, idiomatic interface conforming to the same mental model:

- **Initialization**:
  - `LoadBinary(buffer | path)` $\rightarrow$ parses 32-byte header, verifies `VERB` magic bytes, validates version `1` and 8-byte sub-table alignments.
  - Zero-copy mapping: Go uses `mmap` or slice views, JS uses `ArrayBuffer` views (`BigUint64Array`), Python uses `memoryview`, Rust uses zero-copy reference borrowing.
- **Message Resolution**:
  - `t(id, [args], [options])` $\rightarrow$ returns interpolated string.
  - Arguments: key-value map or positional list for variables.
  - Options: optional `context` string.
- **3-Tier Fallback Chain**:
  1. Target locale (e.g. `fr_CA`)
  2. Parent locale (e.g. `fr` via fallback offset in locale directory)
  3. In-code raw fallback string with standard parameter interpolation

### 3. BiDi Isolation Invariant

For RTL locales (Arabic, Hebrew, Persian, Urdu), runtime string formatters must wrap dynamic parameter substitutions with Unicode First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`) to guarantee zero punctuation flipping and bidirectional text corruption.

### 4. Zero-Parser Evaluation

Runtimes must **never** bundle an ICU parser, MessageFormat 2 grammar, or CLDR database. All evaluations are performed by:

1. Hashing `(msgctxt + "\x00" + msgid)` with 64-bit xxHash.
2. Binary searching the 16-byte index table entries.
3. Evaluating plural selectors via embedded 8-byte CLDR modulo bytecode instructions.
4. Reading pre-sliced string segments directly from the string pool.

## Consequences

### Positive

- Strict cross-runtime parity: every runtime implements the exact same resolution rules.
- Guaranteed zero-parser footprint: client-side JS runtime stays under 5KB minified/gzipped.
- Zero-copy performance on server runtimes (Go, Rust, Python).
- Bit-identical UTF-8 outputs proven by automated cross-language verification.

### Negative / Trade-offs

- Requires maintaining 4 idiomatic language implementations.
- Requires Cgo or Zig compilation for Rust/C-FFI benchmarks.
