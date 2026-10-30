# Plan 014: Native C Core Reader (`libverba` & C-FFI)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the high-performance native C core reader package (`runtime/core`) providing a zero-copy reference implementation, C header (`include/verba.h`), and dynamic/static library (`libverba`).

**Architecture:** Operates directly on mapped binary memory (`const uint8_t*`) with zero heap allocations during static string resolution. Emits standard C99 ABI symbols (`verba_load`, `verba_resolve`, `verba_free`), implements embedded 8-byte CLDR modulo bytecode evaluation, and provides native C-FFI bindings for C, C++, and compiled language integrations.

**Tech Stack:** C99 / Apple Clang (`clang`), `Makefile`, standard C library (`stdint.h`, `stdlib.h`, `string.h`).

**Spec:** [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

## Global Constraints

- Primary header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
- Standard Little-Endian byte order.
- All pointer offsets must verify 8-byte alignment (`offset % 8 == 0`) before pointer dereferencing.
- Zero memory leaks (clean ASan / leak-free execution).
- Standard C99 compatibility without third-party dependencies.

---

## Status

- **Priority**: P1 (Roadmap Task 2.5)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/011-go-runtime-zero-alloc.md
- **Category**: core-architecture
- **Planned at**: commit `0551721`, 2026-10-30

## Commands you will need

| Purpose       | Command                     | Expected on success    |
| :------------ | :-------------------------- | :--------------------- |
| Build library | `make -C runtime/core`      | builds `libverba.a`    |
| Run C tests   | `make -C runtime/core test` | all tests pass, exit 0 |
| Lint markdown | `npm run lint:md`           | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/core/Makefile`: Build harness compiling static and dynamic `libverba`.
- `runtime/core/include/verba.h`: Public C API header.
- `runtime/core/src/verba.c`: Core zero-copy reader, xxHash64, and CLDR modulo evaluator.
- `runtime/core/tests/test_runtime.c`: Unit and integration test suite matching `testdata/fixtures/minimal.json` and `testdata/fixtures/minimal.smo`.

**Out of scope**:

- Framework plugins (Phase 3).

## Git workflow

- Branch: `advisor/014-c-core-reader`
- Commit message: `feat(runtime/core): implement native C zero-copy core reader and C-FFI`

## Implementation Steps

### Step 1: RED — Write Integration Test

Create `runtime/core/tests/test_runtime.c` reading `testdata/fixtures/minimal.smo` and validating all test cases from `testdata/fixtures/minimal.json`:

- `verba_resolve(cat, "hello_world", NULL, NULL)` $\rightarrow$ `"Hello, World!"`
- `verba_resolve(cat, "welcome_user", NULL, "name=Alice")` $\rightarrow$ `"Welcome back, Alice!"`
- `verba_resolve(cat, "items_count", "cart", "count=1")` $\rightarrow$ `"You have 1 item in your cart."`
- `verba_resolve(cat, "items_count", "cart", "count=5")` $\rightarrow$ `"You have 5 items in your cart."`

Run test:

```bash
make -C runtime/core test
```

**Verify**: Fails because library and test do not exist yet.

### Step 2: GREEN — Implement Public Header `include/verba.h`

Create `runtime/core/include/verba.h` defining:

- `verba_catalog_t* verba_load_file(const char* filepath)`
- `verba_catalog_t* verba_load_bytes(const uint8_t* data, size_t len)`
- `const char* verba_resolve(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args)`
- `void verba_free(verba_catalog_t* cat)`

### Step 3: GREEN — Implement Zero-Copy Core `src/verba.c`

Create `runtime/core/src/verba.c`:

- Header parsing: 32 bytes, `VERB` magic check, 8-byte alignment asserts.
- `xxhash64`: Fast streaming xxHash matching Go, JS, and Python bit-for-bit.
- CLDR bytecode interpreter: 8-byte instructions for cardinal/ordinal categories.
- Binary search over 16-byte index table.
- Template slice assembly with BiDi parameter isolation.

Run tests:

```bash
make -C runtime/core test
```

**Verify**: All tests PASS with exit code 0.

### Step 4: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [x] `runtime/core` builds cleanly with `make`.
- [x] Resolves all cases in `minimal.json` against `minimal.smo`.
- [x] Exposes clean C-ABI symbols in `include/verba.h`.
- [x] `plans/README.md` status row updated to DONE.
