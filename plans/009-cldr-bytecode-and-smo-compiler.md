# Plan 009: CLDR Modulo Bytecode & sMO Binary Compiler (`verba compile`)

> **Executor instructions**: Follow this plan step by step using Test-Driven Development (TDD). Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify that Plan 004 and Plan 008 have landed, and run `python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo` to confirm baseline golden fixture passes.

## Status

- **Priority**: P1 (Roadmap Task 1.5)
- **Effort**: L (1 day)
- **Risk**: MEDIUM
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/008-dual-mode-po-envelope-sync.md
- **Category**: core-architecture
- **Planned at**: commit `15af752`, 2026-10-29

## Why this matters

Verba runtimes (Go, JS, Python, Rust) are zero-parser runtimes. They never parse MF2 syntax or query full ICU/CLDR databases at runtime. Instead, the Ahead-of-Time compiler (`verba compile`) translates `.po` files into the compact, 8-byte aligned `sMO` binary format specified in [ADR-002](../docs/decisions/0002-smo-binary-format-decision-trees.md), [ADR-004](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md). This compiler enforces the zero-collision 64-bit hash guarantee, compiles CLDR modulo bytecode, and deduplicates jump matrix variants via string interning.

## Official Sources & Documentation Citations

- **Unicode CLDR Plural Rules**: Modulo arithmetic operands ($n, i, v, f, t, w$) and category definitions (`https://www.unicode.org/reports/tr35/tr35-numbers.html#Plural_Rules_Syntax`).
- **xxHash 64-bit Algorithm**: `github.com/cespare/xxhash/v2` documentation and specification (`https://cyan4973.github.io/xxHash/`).
- **Verba Binary Layout & Alignment Specification**: [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md).
- **ADR-002**: sMO Binary Format & Decision Trees ([`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md)).
- **ADR-004**: Isomorphic Runtime & Canonical CLDR Bytecode ([`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md)).

## Current state

- `testdata/fixtures/minimal.smo` exists as a golden reference vector.
- `scripts/verify_smo_alignment.py` provides independent layout verification.
- `verba compile` in `internal/cli/root.go` is currently a placeholder.

## Commands you will need

| Purpose            | Command                                                | Expected on success                      |
| :----------------- | :----------------------------------------------------- | :--------------------------------------- |
| Run compiler tests | `go test -v ./internal/compiler/...`                   | all tests pass, exit 0                   |
| Verify alignment   | `python3 scripts/verify_smo_alignment.py <output.smo>` | exit 0, all 8-byte checks pass           |
| Benchmark compiler | `go test -bench=. -benchmem ./internal/compiler/...`   | zero unexpected allocations on hot paths |
| Lint markdown      | `npm run lint:md`                                      | exit 0, 0 issues                         |

## Scope

**In scope**:

- `internal/cldr/rules.go`: Embedded CLDR cardinal & ordinal plural rules compiled to 8-byte modulo bytecode (`[RuleType, Category, Operand, Modulus, Min, Max]`).
- `internal/compiler/compiler.go`: Ahead-of-Time compiler translating PO catalogs into Little-Endian `sMO` binaries.
- `internal/compiler/hasher.go`: 64-bit streaming xxHash hashing with collision detection and seed stepping.
- `internal/compiler/compiler_test.go`: TDD unit test asserting that generated `.smo` files pass `scripts/verify_smo_alignment.py` and produce binary output identical to golden vectors.
- Wire `verba compile` in `internal/cli/root.go`.

**Out of scope**:

- Client-side runtime evaluation libraries (belongs to Phase 2).

## Git workflow

- Branch: `advisor/009-smo-compiler`
- Commit message: `feat(compiler): implement Ahead-of-Time sMO binary compiler and CLDR bytecode generator`

## TDD Implementation Steps

### Step 1: RED — Write Tests for Binary Compilation & Alignment

Create `internal/compiler/compiler_test.go`:

```go
package compiler_test

import (
  "os"
  "os/exec"
  "path/filepath"
  "testing"

  "github.com/MiloCasagrande/verba/internal/compiler"
  "github.com/MiloCasagrande/verba/internal/po"
)

func TestCompileMinimalSMO(t *testing.T) {
  tmpDir := t.TempDir()
  outPath := filepath.Join(tmpDir, "output.smo")

  // Sample catalog for en_US
  entries := []po.Entry{
    {
      MsgID:  "hello_world",
      MsgStr: "Hello, World!",
    },
    {
      MsgID:  "welcome_user",
      MsgStr: "Welcome back, {0}!",
    },
    {
      MsgCtxt: "cart",
      MsgID:   "items_count",
      Flags:   []string{"mf2-format"},
      MsgStr:  ".match $count\none {{You have 1 item in your cart.}}\n* {{You have {$count} items in your cart.}}",
    },
  }

  comp := compiler.NewCompiler("en_US")
  if err := comp.CompileEntries(entries, outPath); err != nil {
    t.Fatalf("CompileEntries failed: %v", err)
  }

  // Assert binary passes independent alignment verification script
  cmd := exec.Command("python3", "../../scripts/verify_smo_alignment.py", outPath)
  output, err := cmd.CombinedOutput()
  if err != nil {
    t.Fatalf("verify_smo_alignment failed on compiled binary:\n%s", string(output))
  }
}
```

Run test to confirm RED state:

```bash
go test -v ./internal/compiler/...
```

**Verify**: Fails to compile because `internal/compiler` does not exist yet.

### Step 2: GREEN — Implement CLDR Modulo Bytecode Structs

Create `internal/cldr/rules.go`:

- Encode 8-byte bytecode structure: `[RuleType: 1B, Category: 1B, Operand: 1B, Modulus: 2B, RangeMin: 2B, RangeMax: 2B]`.
- Provide compact lookup tables for major locales (`en`, `fr`, `de`, `es`, `pl`, `ar`, `ru`, `ja`, `zh`).

### Step 3: GREEN — Implement Ahead-of-Time `sMO` Compiler

Create `internal/compiler/compiler.go`:

- Construct 32-byte header with magic `VERB` (`0x56 0x45 0x52 0x42`), version `1`, Little-Endian byte order.
- Ensure all sub-table offsets (CLDR, Locale Directory, Index Table, Variant Descriptors, String Pool) are padded with `0x00` so `offset % 8 == 0`.
- Generate sorted 16-byte index entries (`[uint64 hash, uint32 offset, uint8 type, uint8 reserved, uint16 reserved]`).
- Flatten MF2 selector patterns into Cartesian jump matrices with structural deduplication (identical variant texts reference the same descriptor offset).
- Write binary atomically to disk.

Run tests to confirm GREEN state:

```bash
go test -v ./internal/compiler/...
```

**Verify**: Tests pass and `verify_smo_alignment.py` reports `[SUCCESS] All sMO binary layout and 8-byte alignment invariants verified.`

### Step 4: Wire CLI `verba compile`

In `internal/cli/root.go`, wire `compileCmd` to:

1. Discover project root and config (`verba.config.json`).
2. Read all `.po` files in `localesDir`.
3. Compile each locale into `<localesDir>/<locale>.smo`.
4. Print summary (e.g. `Compiled 3 locales: en_US.smo (288B), it_IT.smo (296B)`).

Run CLI verification:

```bash
go build -o bin/verba ./cmd/verba
./bin/verba compile
```

### Step 5: REFACTOR & Verify Formatting

```bash
gofmt -w internal/cldr/ internal/compiler/ internal/cli/
npm run prettify:md
npm run lint:md
```

## Test plan

- Run `go test -v ./internal/compiler/...`
- Run `python3 scripts/verify_smo_alignment.py` against all generated `.smo` files
- Run `go test -v ./...` to verify full workspace health

## Done criteria

- [ ] `internal/cldr/rules.go` defines compact CLDR modulo bytecode.
- [ ] `internal/compiler/compiler.go` compiles `.po` files into 8-byte aligned `sMO` binaries.
- [ ] Output binaries pass `scripts/verify_smo_alignment.py` with 0 errors.
- [ ] `verba compile` builds valid binaries from project catalogs.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If any table offset is not divisible by 8, stop and adjust padding.
- If hash collision occurs across message keys, step compile seed until 100% collision-free.
