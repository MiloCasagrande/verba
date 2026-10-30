# Plan 014b: Rust Zero-Copy Runtime Crate

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the high-performance, zero-copy Rust runtime crate (`runtime/rust`) operating on borrowed byte slices (`&'a [u8]`) with zero heap allocations during static string resolution, embedded CLDR modulo evaluation, and standard xxHash64.

**Architecture:** Operates on borrowed slices (`&'a [u8]`) with zero allocations during static string resolution. Emits standard Rust API with `Cow<'a, str>` resolution, strictly enforces 8-byte sub-table alignment (`offset % 8 == 0`), implements embedded 8-byte CLDR modulo condition bytecode evaluation, and features zero external runtime dependencies.

**Tech Stack:** Rust (stable, 2021 edition), `cargo`.

**Spec:** [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

---

## Architectural Invariants

- Primary header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
- Standard Little-Endian byte order.
- All pointer offsets must verify 8-byte alignment (`offset % 8 == 0`) before dereferencing.
- Zero panics on malformed input (returns `Result<Catalog, VerbaError>`).
- Zero runtime dependencies (`[dependencies]` is empty in `Cargo.toml`).

---

## Status

- **Priority**: P1 (Roadmap Task 2.5)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/011-go-runtime-zero-alloc.md
- **Category**: core-architecture
- **Planned at**: commit `dd881fb`, 2026-10-30

## Commands you will need

| Purpose        | Command                                                               | Expected on success    |
| :------------- | :-------------------------------------------------------------------- | :--------------------- |
| Run Rust tests | `cargo test --manifest-path runtime/rust/Cargo.toml`                  | all tests pass, exit 0 |
| Check clippy   | `cargo clippy --manifest-path runtime/rust/Cargo.toml -- -D warnings` | clean clippy check     |
| Lint markdown  | `npm run lint:md`                                                     | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/rust/Cargo.toml`: Rust crate configuration (`rlib`, `cdylib`).
- `runtime/rust/src/xxhash.rs`: Standard 64-bit xxHash (XXH64) implementation.
- `runtime/rust/src/cldr.rs`: 8-byte CLDR modulo condition decoder and plural evaluator.
- `runtime/rust/src/lib.rs`: Zero-copy catalog parser, lookup, and template interpolation.
- `runtime/rust/tests/test_runtime.rs`: Integration tests matching `testdata/fixtures/minimal.json` and `testdata/fixtures/minimal.smo`.
- `runtime/rust/README.md`: Documentation and code examples.

**Out of scope**:

- WebAssembly package publication (out of scope until npm publishing in Phase 4).

## Git workflow

- Branch: `advisor/014b-rust-runtime`
- Commit message: `feat(runtime/rust): implement zero-copy Rust runtime crate`

## Implementation Steps

### Step 1: RED — Write Integration Test

Create `runtime/rust/tests/test_runtime.rs` reading `testdata/fixtures/minimal.smo` and validating all test cases from `testdata/fixtures/minimal.json`:

- `cat.resolve("hello_world", None, None)` -> `"Hello, World!"`
- `cat.resolve_str("welcome_user", None, Some("name=Alice"))` -> `"Welcome back, Alice!"`
- `cat.resolve_str("items_count", Some("cart"), Some("count=1"))` -> `"You have 1 item in your cart."`
- `cat.resolve_str("items_count", Some("cart"), Some("count=5"))` -> `"You have 5 items in your cart."`

Run test:

```bash
cargo test --manifest-path runtime/rust/Cargo.toml
```

**Verify**: Fails because crate does not exist yet.

### Step 2: GREEN — Implement Zero-Copy Rust Core

Create `runtime/rust/src/xxhash.rs`, `runtime/rust/src/cldr.rs`, and `runtime/rust/src/lib.rs`:

- Header parsing: 32 bytes, `VERB` magic check, 8-byte alignment asserts.
- `xxhash64`: Fast streaming xxHash without allocations.
- CLDR bytecode interpreter: 8-byte instructions for cardinal/ordinal categories.
- Binary search over 16-byte index table.
- Template slice assembly with BiDi parameter isolation.

Run tests:

```bash
cargo test --manifest-path runtime/rust/Cargo.toml
```

**Verify**: All tests PASS with exit code 0.

### Step 3: REFACTOR & Format

```bash
cargo fmt --manifest-path runtime/rust/Cargo.toml
npm run prettify:md
npm run lint:md
```

## Done criteria

- [x] `runtime/rust` builds cleanly with `cargo test`.
- [x] Resolves all cases in `minimal.json` against `minimal.smo`.
- [x] Exposes clean zero-copy Rust API.
- [x] `plans/README.md` status row updated.
