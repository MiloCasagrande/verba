# Plan 015: Cross-Runtime Isomorphism Suite & Empirical Benchmarks

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the automated cross-runtime isomorphism test runner and empirical benchmarking harness comparing Go, JavaScript, Python, and Rust/Wasm runtimes.

**Architecture:** A unified test harness feeds identical catalogs, message keys, and parameter sets into all four runtime engines and asserts that the resulting UTF-8 byte sequences are bit-for-bit identical across all languages. The benchmark harness measures lookup latency, memory consumption, and bundle size to empirically compare native vs. Rust/Wasm implementations.

**Tech Stack:** Go, Node.js, Python, Rust, Bash test runner, JSON reporting.

**Spec:** [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

## Global Constraints

- Bit-for-bit isomorphism: UTF-8 output strings must match 100% across all runtimes for identical inputs.
- No locale fallback drift: Plural modulo rules must produce identical categories regardless of host OS ICU version.
- Automated runner must exit with non-zero status if any runtime produces a byte mismatch.

---

## Status

- **Priority**: P1 (Roadmap Task 2.6 & 2.8)
- **Effort**: L (1 day)
- **Risk**: MEDIUM
- **Depends on**: plans/011-go-runtime-zero-alloc.md, plans/012-typescript-javascript-runtime.md, plans/013-python-runtime-memoryview.md, plans/014-rust-core-and-wasm-reader.md
- **Category**: verification
- **Planned at**: commit `be47953`, 2026-10-29

## Commands you will need

| Purpose         | Command                               | Expected on success                    |
| :-------------- | :------------------------------------ | :------------------------------------- |
| Run isomorphism | `python3 tests/verify_isomorphism.py` | all runtimes match, exit 0             |
| Run benchmarks  | `./scripts/benchmark_runtimes.sh`     | outputs comparative latency/throughput |
| Lint markdown   | `npm run lint:md`                     | exit 0, 0 issues                       |

## Scope

**In scope**:

- `tests/isomorphism/vectors.json`: Comprehensive multi-language test vectors (English, French, Polish, Arabic, Japanese) covering plurals, genders, BiDi isolation, and numbers.
- `tests/verify_isomorphism.py`: Automated orchestration script executing Go, Node.js, Python, and Rust CLI runners against identical vectors and asserting exact byte matches.
- `scripts/benchmark_runtimes.sh`: Comparative benchmarking harness measuring operations/sec and memory allocations.
- Documenting empirical benchmark findings in `docs/specs/runtime_benchmarks.md`.

**Out of scope**:

- Third-party framework plugins (belongs to Phase 3).

## Git workflow

- Branch: `advisor/015-isomorphism-suite`
- Commit message: `test(isomorphism): implement cross-runtime verification suite and empirical benchmarks`

## Implementation Steps

### Step 1: Create Multi-Language Test Vectors

Create `tests/isomorphism/vectors.json` containing:

- 1D Plural rules (Mode A) in English, French, Polish, Arabic.
- Mode B MF2 rules with multiple selectors (`count` and `gender`).
- RTL locales (Arabic) testing BiDi parameter isolation (`\u2068` and `\u2069`).
- Missing keys triggering 3-tier fallback resolution.

### Step 2: Implement CLI Test Runners for Each Runtime

Create lightweight CLI runner scripts that read test vectors, load the compiled `sMO` bundle, and emit JSON output:

- `runtime/go/cmd/testrunner/main.go`
- `runtime/js/test/runner.mjs`
- `runtime/python/tests/runner.py`
- `runtime/core/examples/testrunner.rs`

### Step 3: Implement Automated Isomorphism Verifier

Create `tests/verify_isomorphism.py`:

- Compile test catalogs to `.smo` using `verba compile`.
- Execute each runner with the test vectors.
- Assert that every rendered string matches across all 4 runtimes byte-for-byte.
- Report any discrepancies with character-level diffs.

Run test:

```bash
python3 tests/verify_isomorphism.py
```

**Verify**: Exits with code 0: `[SUCCESS] 100% bit-for-bit isomorphism verified across Go, JS, Python, and Rust.`

### Step 4: Implement Empirical Benchmarks & Documentation

Create `scripts/benchmark_runtimes.sh` to measure:

- Native JS vs Rust-Wasm in Node.js.
- Native Go vs C-FFI.
- Native Python vs C-FFI.
- Document metrics in `docs/specs/runtime_benchmarks.md`.

### Step 5: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [x] `tests/verify_isomorphism.py` confirms bit-for-bit identity across Go, JS, Python, Rust, and C.
- [x] RTL BiDi isolation tested and verified identical in all runtimes.
- [x] Empirical benchmarks documented in `docs/specs/runtime_benchmarks.md`.
- [x] `plans/README.md` status row updated to DONE.
