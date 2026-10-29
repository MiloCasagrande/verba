# Plan 014: Rust Core Reader (`libverba` & WebAssembly)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the high-performance Rust core reader crate (`runtime/core`) providing a zero-copy reference implementation, C-FFI dynamic library (`libverba`), and WebAssembly bindings.

**Architecture:** Operates on borrowed slices (`&[u8]`) with zero allocations during static string resolution. Emits C-compatible ABI symbols (`extern "C"`) and lightweight WebAssembly functions without pulling in heavy Unicode/ICU dependencies.

**Tech Stack:** Rust (stable), `cargo`, `wasm-bindgen` (or raw Wasm FFI), C-header generation (`cbindgen`).

**Spec:** [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

## Global Constraints

- Primary header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
- Standard Little-Endian byte order.
- All pointer offsets must verify 8-byte alignment before casting.
- Zero panics on malformed input (returns Result/Error).
- Wasm binary size must remain under 30KB uncompressed.

---

## Status

- **Priority**: P1 (Roadmap Task 2.5)
- **Effort**: L (1 day)
- **Risk**: MEDIUM
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/011-go-runtime-zero-alloc.md
- **Category**: core-architecture
- **Planned at**: commit `be47953`, 2026-10-29

## Commands you will need

| Purpose        | Command                                              | Expected on success    |
| :------------- | :--------------------------------------------------- | :--------------------- |
| Run Rust tests | `cargo test --manifest-path runtime/core/Cargo.toml` | all tests pass, exit 0 |
| Check C header | `cbindgen` (or manual header check)                  | clean C header output  |
| Lint markdown  | `npm run lint:md`                                    | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/core/Cargo.toml`: Rust crate configuration (`cdylib`, `rlib`).
- `runtime/core/src/lib.rs`: Core zero-copy reader and CLDR modulo evaluator.
- `runtime/core/src/c_api.rs`: C-ABI exports (`verba_load`, `verba_resolve`, `verba_free`).
- `runtime/core/include/verba.h`: C header definition.
- `runtime/core/tests/integration_test.rs`: Cargo integration test matching `testdata/fixtures/minimal.json`.

**Out of scope**:

- Framework plugins (Phase 3).

## Git workflow

- Branch: `advisor/014-rust-core-wasm`
- Commit message: `feat(runtime/core): implement Rust zero-copy reader, C-FFI, and Wasm target`

## Implementation Steps

### Step 1: RED — Write Integration Test

Create `runtime/core/tests/integration_test.rs` reading `testdata/fixtures/minimal.smo` and validating all test cases from `testdata/fixtures/minimal.json`.

Run tests:

```bash
cargo test --manifest-path runtime/core/Cargo.toml
```

**Verify**: Fails because crate does not exist yet.

### Step 2: GREEN — Implement Rust Zero-Copy Core

Create `runtime/core/src/lib.rs`:

- Header parsing: 32 bytes, `VERB` magic check, 8-byte alignment asserts.
- `xxhash64`: Fast streaming xxHash without allocations.
- CLDR bytecode interpreter: 8-byte instructions for cardinal/ordinal categories.
- Binary search over 16-byte index table.
- Template slice assembly with BiDi parameter isolation.

### Step 3: GREEN — Implement C-FFI & C Header

Create `runtime/core/src/c_api.rs` and `runtime/core/include/verba.h`:

- `verba_catalog_t* verba_load(const uint8_t* data, size_t len)`
- `const char* verba_resolve(const verba_catalog_t* cat, const char* msgid, const char* context, ...)`
- `void verba_free(verba_catalog_t* cat)`

Run tests:

```bash
cargo test --manifest-path runtime/core/Cargo.toml
```

**Verify**: All tests PASS with exit code 0.

### Step 4: REFACTOR & Format

```bash
cargo fmt --manifest-path runtime/core/Cargo.toml
npm run prettify:md
npm run lint:md
```

## Done criteria

- [ ] `runtime/core` builds cleanly with `cargo build`.
- [ ] Resolves all cases in `minimal.json` against `minimal.smo`.
- [ ] Exposes clean C-ABI symbols in `include/verba.h`.
- [ ] `plans/README.md` status row updated to DONE.
