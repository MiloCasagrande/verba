# Plan 011: Go Zero-Allocation Runtime Reader

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the high-performance, zero-allocation native Go runtime package (`runtime/go`) capable of resolving translations from compiled `sMO` binaries with zero heap allocations on the hot path.

**Architecture:** The runtime uses zero-copy binary slicing (supporting memory-mapped files or byte slices) over the 8-byte aligned `sMO` layout. Hash lookups utilize streaming `xxhash64` without string concatenations, plural rules evaluate via the embedded 8-byte CLDR modulo bytecode, and dynamic parameters are interpolated with BiDi isolation.

**Tech Stack:** Go 1.22+, `github.com/cespare/xxhash/v2`, `golang.org/x/sys` (for optional `mmap`).

**Spec:** [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

## Global Constraints

- Primary header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
- Standard Little-Endian byte order exclusively.
- All sub-tables and index arrays must align to 8-byte boundaries (`offset % 8 === 0`).
- Hash lookups MUST achieve 0 heap allocations (`0 allocs/op`) via streaming hashing.
- No external ICU/CLDR dependencies; evaluation must use embedded CLDR modulo bytecode.

---

## Status

- **Priority**: P1 (Roadmap Task 2.3)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/009-cldr-bytecode-and-smo-compiler.md
- **Category**: core-architecture
- **Planned at**: commit `be47953`, 2026-10-29

## Commands you will need

| Purpose         | Command                                       | Expected on success    |
| :-------------- | :-------------------------------------------- | :--------------------- |
| Run tests (TDD) | `go test -v ./runtime/go/...`                 | all tests pass, exit 0 |
| Run benchmarks  | `go test -bench=. -benchmem ./runtime/go/...` | `0 B/op, 0 allocs/op`  |
| Format Go code  | `gofmt -l runtime/go`                         | empty output           |
| Lint markdown   | `npm run lint:md`                             | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/go/runtime.go`: Core `Runtime` and `Catalog` types with `LoadBytes` and `LoadFile`.
- `runtime/go/cldr.go`: Canonical CLDR modulo bytecode evaluator for cardinal and ordinal numbers.
- `runtime/go/interpolate.go`: Template segment assembler with BiDi parameter isolation.
- `runtime/go/runtime_test.go`: TDD test suite validating exact match against `testdata/fixtures/minimal.json` and `testdata/fixtures/minimal.smo`.
- `runtime/go/bench_test.go`: Benchmark verifying zero allocations during translation lookups.

**Out of scope**:

- JavaScript or Python runtime implementations (handled in Plans 012 and 013).

## Git workflow

- Branch: `advisor/011-go-runtime`
- Commit message: `feat(runtime/go): implement zero-allocation Go runtime and CLDR bytecode evaluator`

## Implementation Steps

### Step 1: RED — Write Unit Tests Against Golden Fixture

Create `runtime/go/runtime_test.go` reading `testdata/fixtures/minimal.smo` and asserting output for all test cases in `testdata/fixtures/minimal.json`:

- `t("hello_world")` $\rightarrow$ `"Hello, World!"`
- `t("welcome_user", Args{"name": "Alice"})` $\rightarrow$ `"Welcome back, Alice!"`
- `t("items_count", Args{"count": 1}, Context("cart"))` $\rightarrow$ `"You have 1 item in your cart."`
- `t("items_count", Args{"count": 5}, Context("cart"))` $\rightarrow$ `"You have 5 items in your cart."`

Run test:

```bash
go test -v ./runtime/go/...
```

**Verify**: Fails to compile because `runtime/go` does not exist yet.

### Step 2: GREEN — Implement CLDR Modulo Bytecode Evaluator

Create `runtime/go/cldr.go`:

- Evaluate operand integer digits `i` and visible fraction count `v`.
- Execute compact 8-byte bytecode instructions `[RuleType, Category, Operand, Modulus, RangeMin, RangeMax]`.
- Return CLDR category: `0: zero`, `1: one`, `2: two`, `3: few`, `4: many`, `5: other`.

### Step 3: GREEN — Implement sMO Binary Reader & Interpolation

Create `runtime/go/runtime.go` and `runtime/go/interpolate.go`:

- Validate 32-byte header, magic bytes `VERB`, version `1`, and 8-byte alignment of sub-tables.
- Binary search sorted index table via 64-bit `xxhash64(msgctxt + "\x00" + msgid)`.
- If dynamic selector, evaluate category and look up variant offset in jump matrix.
- Assemble template segments into destination buffer with parameter interpolation.
- Apply BiDi isolation (`\u2068` and `\u2069`) when locale flag is enabled.

Run tests:

```bash
go test -v ./runtime/go/...
```

**Verify**: All test cases in `minimal.json` PASS with exit code 0.

### Step 4: Zero-Allocation Benchmark

Create `runtime/go/bench_test.go`:

- Benchmark static string lookup and interpolation.
- Confirm `0 B/op` and `0 allocs/op`.

```bash
go test -bench=. -benchmem ./runtime/go/...
```

**Verify**: Reports 0 allocs/op on hash lookup.

### Step 5: REFACTOR & Format

```bash
gofmt -w runtime/go/
npm run prettify:md
npm run lint:md
```

## Done criteria

- [ ] `runtime/go/runtime.go` loads and validates `sMO` binaries without heap reallocations.
- [ ] Resolves all cases in `testdata/fixtures/minimal.json` against `testdata/fixtures/minimal.smo`.
- [ ] CLDR modulo bytecode evaluator handles integer and fractional rules correctly.
- [ ] Benchmarks verify zero allocations on hash lookup hot path.
- [ ] `plans/README.md` status row updated to DONE.
