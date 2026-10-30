# Plan 013: Python Zero-Parser Runtime (`memoryview`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the typed, zero-parser Python runtime package (`runtime/python`) using `memoryview` binary slicing for zero-copy message resolution.

**Architecture:** Wraps `sMO` binaries via `memoryview` without loading JSON or constructing AST objects. Uses pure Python xxHash64 or native hashing, evaluates embedded CLDR modulo bytecode, and interpolates arguments with BiDi isolation.

**Tech Stack:** Python 3.10+, standard library `struct` and `typing`, `pytest`.

**Spec:** [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

## Global Constraints

- Primary header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
- Standard Little-Endian byte order (`<` in `struct`).
- Zero external pip dependencies for runtime operation (standard library only).
- Never reallocate string buffers during table offset scans.

---

## Status

- **Priority**: P1 (Roadmap Task 2.4)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/011-go-runtime-zero-alloc.md
- **Category**: core-architecture
- **Planned at**: commit `be47953`, 2026-10-29

## Commands you will need

| Purpose          | Command                                     | Expected on success    |
| :--------------- | :------------------------------------------ | :--------------------- |
| Run Python tests | `pytest runtime/python`                     | all tests pass, exit 0 |
| Type check       | `python3 -m mypy runtime/python` (if avail) | no type errors         |
| Lint markdown    | `npm run lint:md`                           | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/python/verba/__init__.py`: Package exports (`Verba`, `Catalog`).
- `runtime/python/verba/cldr.py`: CLDR modulo bytecode condition evaluator.
- `runtime/python/verba/runtime.py`: `memoryview`-based `sMO` reader and interpolator.
- `runtime/python/tests/test_runtime.py`: Pytest suite validating output against `testdata/fixtures/minimal.json` and `testdata/fixtures/minimal.smo`.

**Out of scope**:

- Django/FastAPI framework middleware (belongs to Phase 3).

## Git workflow

- Branch: `advisor/013-python-runtime`
- Commit message: `feat(runtime/python): implement zero-copy memoryview Python runtime`

## Implementation Steps

### Step 1: RED — Write Unit Test Against Golden Vector

Create `runtime/python/tests/test_runtime.py`:

- Load `testdata/fixtures/minimal.smo` as bytes.
- Initialize `verba = Verba(data)`.
- Assert exact match for all test cases in `testdata/fixtures/minimal.json`.

Run tests:

```bash
python3 -m unittest discover runtime/python/tests
```

**Verify**: Fails because `verba` module is not yet implemented.

### Step 2: GREEN — Implement CLDR Bytecode & xxHash

Create `runtime/python/verba/cldr.py`:

- Modulo instruction evaluator operating on integer `i` and visible fraction count `v`.
- xxHash64 implementation (using generator algorithm from `scripts/generate_golden_smo.py`).

### Step 3: GREEN — Implement `Verba` Runtime Class

Create `runtime/python/verba/runtime.py`:

- Parse 32-byte header with `struct.unpack_from('<4sHHHIIQQ', view, 0)`.
- Verify magic `b'VERB'`, version `1`, and 8-byte alignment.
- Binary search sorted 16-byte index entries.
- Slice strings from string pool and interpolate arguments.
- Apply BiDi parameter wrapping when enabled.

Run tests:

```bash
python3 -m unittest discover runtime/python/tests
```

**Verify**: All test cases PASS with exit code 0.

### Step 4: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [x] `runtime/python/verba/` is an installable Python package.
- [x] Matches all expected outputs in `minimal.json` when running against `minimal.smo`.
- [x] Operates with zero third-party dependencies in standard library.
- [x] `plans/README.md` status row updated to DONE.
