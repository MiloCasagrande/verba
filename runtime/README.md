# Verba Runtimes (`runtime`)

## Overview

The `runtime` directory houses the zero-parser, zero-copy runtime readers across supported host languages. All runtimes share identical binary layout assumptions, evaluate plural rules using the same embedded 8-byte CLDR modulo bytecode, and guarantee bit-for-bit translation isomorphism across server and client environments.

## Subdirectories & Boundaries

- [core](./core/README.md) - Reference zero-copy C99 runtime reader (`libverba`) and native C-FFI foundation.
- [go](./go/README.md) - Zero-allocation Go runtime reader (`0 allocs/op`), streaming xxHash64 table lookups, and HTTP middleware.
- [js](./js/README.md) - Ultra-lightweight (<5KB) zero-parser JavaScript and TypeScript runtime for Browser and Node.js with React and Web Components bindings.
- [python](./python/README.md) - Python 3 runtime reader using `memoryview` and `struct` for zero-copy binary catalog evaluation.
- [rust](./rust/README.md) - Standalone zero-allocation Rust runtime reader for borrowed binary byte slices (`&[u8]`).
