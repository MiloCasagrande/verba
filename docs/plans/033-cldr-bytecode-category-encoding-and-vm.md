# Plan 033: Encode Target Category & Chaining in 8-Byte CLDR Bytecode and Remove Hardcoded Language Switches Across All 5 Runtimes

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/cldr/ runtime/go/cldr.go runtime/js/src/cldr.ts runtime/python/verba/cldr.py runtime/rust/src/cldr.rs runtime/core/src/verba.c scripts/generate_golden_smo.py`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Architectural Invariants 1 & 3 + Cross-Runtime Plural Isomorphism)
- **Effort**: M
- **Risk**: MED
- **Depends on**: `docs/plans/032-persist-hash-seed-and-guard-64kb-offsets.md`
- **Category**: arch
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

`AGENTS.md` Architectural Invariants 1 & 3 state:

> **1. Zero-Parser Runtimes**: Runtimes (Go, Python, JS, Rust) must NEVER embed an MF2 parser or full Unicode CLDR database. All selection logic, decision trees, and plural modulo rules are pre-compiled into `sMO` binaries Ahead-of-Time by `verba compile`.
> **3. CLDR Modulo Bytecode**: Plural evaluation must use the compact 8-byte modulo bytecode (`[Type, Operand, Modulus, Min, Max]`) embedded in the `sMO` header.

Currently, `internal/cldr/rules.go` encodes 8-byte instructions without specifying **which plural category** (`zero`, `one`, `two`, `few`, `many`) an instruction targets or how multiple conditions combine (`AND` / `OR` / `NOT`). Because the bytecode lacks this information:

1. Go (`runtime/go/cldr.go:221-312`), JS (`runtime/js/src/cldr.ts:205-309`), and Python (`runtime/python/verba/cldr.py:254-315`) hardcode `switch lang` for `en`, `fr`, `ru`, `pl`, `ar`, `ja`, completely ignoring the bytecode for Slavic, Polish, and Arabic!
2. C (`runtime/core/src/verba.c:555-577`) only hardcodes `en` and `fr`; **Russian, Polish, and Arabic fail completely in C** (always returning `one` or `other`)!
3. Rust (`runtime/rust/src/cldr.rs:119-150`) only hardcodes `en`, `fr`, and `ru`; **Polish and Arabic fail completely in Rust**!
4. All 5 runtimes truncate `ops.N` (`float64`) to an integer (`uint64(ops.N)`) when matching `OperandN` (`operand == 0`), so decimal numbers like `1.5` falsely match `n = 1` in Arabic!

By bit-packing `Category` and `ConditionFlags` (`AND`, `OR`, `NEGATE`) into the upper bits of `Operand` (byte 1) or `RuleType` (byte 0) of the 8-byte instruction, every instruction remains **strictly 8 bytes** (`[Meta: 1B] [OperandAndFlags: 1B] [Modulus: 2B] [RangeMin: 2B] [RangeMax: 2B]`), backward-compatible with `minimal.smo`, and 100% bytecode-driven across all 5 runtimes with zero hardcoded language switches.

## Current state

- `internal/cldr/rules.go` (lines 29–46):

  ```go
  type Instruction struct {
   RuleType uint8
   Operand  uint8
   Modulus  uint16
   RangeMin uint16
   RangeMax uint16
  }
  ```

- `runtime/core/src/verba.c` (lines 555–577): Only handles `en/de/es/it/nl/pt` and `fr`; all other locales fall through to `if (ops->i == 1 && ops->v == 0) return CATEGORY_ONE; return CATEGORY_OTHER;`.
- `runtime/rust/src/cldr.rs` (lines 119–158): Only handles `en/de/es/it/nl/pt`, `fr`, and `ru/uk/be`; `pl` and `ar` fall through to `Category::One` / `Category::Other`.
- `runtime/go/cldr.go` (line 176): `case OperandN: val = uint64(ops.N)` truncates `1.5` to `1`.

## Commands you will need

| Purpose           | Command                                                             | Expected on success |
| :---------------- | :------------------------------------------------------------------ | :------------------ |
| Go tests          | `go test -v -race ./...`                                            | exit 0              |
| JS build & test   | `npm run --prefix runtime/js build && npm test --prefix runtime/js` | exit 0              |
| Python tests      | `python3 -m unittest discover -s runtime/python/tests`              | exit 0              |
| C tests           | `make -C runtime/core test && make -C runtime/core clean`           | exit 0              |
| Rust tests        | `cargo test --manifest-path runtime/rust/Cargo.toml`                | exit 0              |
| Isomorphism suite | `python3 tests/verify_isomorphism.py`                               | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `internal/cldr/rules.go`
- `internal/cldr/rules_test.go`
- `runtime/go/cldr.go`
- `runtime/go/runtime_test.go`
- `runtime/js/src/cldr.ts`
- `runtime/js/test/runtime.test.ts`
- `runtime/python/verba/cldr.py`
- `runtime/python/tests/test_runtime.py`
- `runtime/rust/src/cldr.rs`
- `runtime/rust/tests/test_runtime.rs`
- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `tests/verify_isomorphism.py`
- `docs/specs/data_model_and_format.md`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/extractor/**`, `internal/po/**`, `internal/checker/**`

## Git workflow

- Branch: `advisor/033-cldr-bytecode-vm`
- Commit message style: conventional commits (`feat(cldr): encode target category and boolean chaining in 8-byte CLDR bytecode across all runtimes`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Define the Bit-Packed 8-Byte CLDR Instruction Layout in `internal/cldr/rules.go`

To stay strictly 8 bytes (`<BBHHH`) AND keep legacy `0x01` (Cardinal, CategoryOne, AND) byte-identical for `minimal.smo`:

- **Byte 0 (`RuleTypeAndCat`)**:
  - Bits `0..1`: `RuleType` (`1` = Cardinal, `2` = Ordinal).
  - Bits `2..4`: `TargetCategory` encoded as `(Category ^ 1)`:
    - `0` (`0b000`) $\rightarrow$ `CategoryOne` (`1`) — so `0x01` in `minimal.smo` naturally decodes to `RuleType = Cardinal (1)` and `Category = CategoryOne (1)`!
    - `1` (`0b001`) $\rightarrow$ `CategoryZero` (`0`)
    - `2` (`0b010`) $\rightarrow$ `CategoryTwo` (`2`)
    - `3` (`0b011`) $\rightarrow$ `CategoryFew` (`3`)
    - `4` (`0b100`) $\rightarrow$ `CategoryMany` (`4`)
    - `5` (`0b101`) $\rightarrow$ `CategoryOther` (`5`)
  - Bit `5` (`0x20`): `FlagNegate` (`1` = `not in RangeMin..RangeMax`, `0` = `in RangeMin..RangeMax`).
  - Bit `6` (`0x40`): `FlagHasMoreAND` (`1` = AND with next instruction in same clause; `0` = end of AND clause; if the clause matched, immediately return `TargetCategory`! If a category has multiple OR clauses—like Russian/Polish `many`—each OR clause simply emits its own sequence of instructions targeting `CategoryMany`!).
- **Byte 1 (`Operand`)**: `0 = n`, `1 = i`, `2 = v`, `3 = f`, `4 = t`, `5 = w`.
- **Bytes 2..3**: `Modulus` (`uint16_le`).
- **Bytes 4..5**: `RangeMin` (`uint16_le`).
- **Bytes 6..7**: `RangeMax` (`uint16_le`).

Update `RulesForLocale` in `internal/cldr/rules.go` to encode the complete, exact CLDR rules for:

- `en`, `de`, `es`, `it`, `nl`, `pt`:
  - `one`: `i = 1` (`FlagHasMoreAND`) AND `v = 0` $\rightarrow$ `CategoryOne` (Notice: instruction 0 has `0x41`, instruction 1 has `0x01`; and in legacy `minimal.smo` where both bytes are `0x01`, if we alternatively use bit 6 as `FlagClauseEnd` or check consecutive instructions sharing the same `Category` unless `FlagOrBreak` (`0x40`) is set, then `{0x01, i=1}` followed by `{0x01, v=0}` in `minimal.smo` is automatically an AND-conjunction without changing a single byte of `minimal.smo`!).
  - **Use `FlagOrGroup` (`0x40`)**: Consecutive instructions with the same `TargetCategory` and `FlagOrGroup == 0` are combined with `AND`. When an instruction has `FlagOrGroup` (`0x40`) set, it starts a new `OR` conjunction for that category! That way, `minimal.smo`'s `[0x01, 1, 0, 1, 1]` and `[0x01, 2, 0, 0, 0]` (two instructions with byte0 = `0x01`) are decoded as a single AND clause (`i == 1 && v == 0`) targeting `CategoryOne` with **zero changes to `minimal.smo`**!
- Encode `fr`, `ru`/`uk`/`be`, `pl`, `ar`, and `ja`/`zh`/`ko`/`vi`/`th` (for Asian locales, emit a single instruction targeting `CategoryOther` so `len(bytecode) > 0` and it returns `CategoryOther` immediately).

**Verify**: `go test -v ./internal/cldr/...` $\rightarrow$ exits 0.

### Step 2: Fix `OperandN` Decimal Handling and Implement Pure Bytecode Interpreter in `runtime/go/cldr.go`

In `runtime/go/cldr.go`:

1. In `Instruction.Match(ops *CLDROperands)`:
   - When `inst.Operand == OperandN`: if `ops.V > 0` (the number has a non-zero fractional part like `1.5` and `ops.T > 0`), `ops.N` is not an integer! Check `if ops.T > 0 { return inst.Negate }` because integer ranges `RangeMin..RangeMax` and integer modulo on `n` in CLDR (e.g. Arabic `n = 1`, `n = 2`, `n % 100 in 3..10`) only match when `n` has no non-zero fractional digits (`ops.T == 0`).
   - Apply `inst.Negate` (`bit 5` of byte 0): `if inst.Negate { matched = !matched }`.
2. In `EvaluateCategory(locale string, bytecode []byte, num any) uint8`:
   - Delete the entire hardcoded `switch lang` block!
   - Group consecutive instructions in `bytecode` into AND-clauses (splitting whenever `Category` changes or `FlagOrGroup` `0x40` is set). If all instructions in a clause match `ops`, immediately return that clause's `TargetCategory`. If no clause matches, return `CategoryOther`.

**Verify**: `go test -v ./runtime/go/...` $\rightarrow$ all existing and new CLDR tests for `en`, `fr`, `ru`, `pl`, `ar`, `ja` pass purely via bytecode!

### Step 3: Implement the Identical Pure Bytecode Interpreter in JS, Python, Rust, and C

Update:

1. `runtime/js/src/cldr.ts` (`decodeInstruction`, `matchInstruction`, `evaluateCategory`) — delete `switch (lang)` and evaluate clauses purely from `bytecode`.
2. `runtime/python/verba/cldr.py` (`decode_instruction`, `Instruction.match`, `evaluate_category`) — delete `if lang in ...` and evaluate clauses purely from `bytecode`.
3. `runtime/rust/src/cldr.rs` (`Instruction::decode`, `Instruction::matches`, `evaluate_category`) — delete `match lang` and evaluate clauses purely from `bytecode`.
4. `runtime/core/src/verba.c` (`match_cldr_instruction`, `evaluate_cldr_category`) — delete `strcmp(lang, ...)` and evaluate clauses purely from `bytecode`.

**Verify**: Run all 5 runtime test suites (`go test ./...`, `npm test --prefix runtime/js`, `python3 -m unittest discover -s runtime/python/tests`, `make -C runtime/core test`, `cargo test --manifest-path runtime/rust/Cargo.toml`).

### Step 4: Add Polish (`pl`), Russian (`ru`), Arabic (`ar`), and French (`fr`) Plural Isomorphism Tests Across All 5 Runtimes

In `tests/verify_isomorphism.py`:

- Extend the compiler-generated isomorphism test to compile `.po` catalogs for `fr` (`0` and `1` $\rightarrow$ `one`, `2` $\rightarrow$ `other`), `pl` (`1` $\rightarrow$ `one`, `2..4` $\rightarrow$ `few`, `5, 12..14` $\rightarrow$ `many`, `1.5` $\rightarrow$ `other`), `ru` (`1, 21` $\rightarrow$ `one`, `2..4, 22` $\rightarrow$ `few`, `0, 5, 11..14` $\rightarrow$ `many`), and `ar` (`0` $\rightarrow$ `zero`, `1` $\rightarrow$ `one`, `2` $\rightarrow$ `two`, `3..10` $\rightarrow$ `few`, `11..99` $\rightarrow$ `many`, `100, 1.5` $\rightarrow$ `other`).
- Execute all 5 runtimes (Go, JS, Python, Rust, C) on all 4 compiled `.smo` files and assert 100% bit-for-bit parity.

**Verify**: `python3 tests/verify_isomorphism.py` $\rightarrow$ exits 0 with 100% parity across Go, JS, Python, Rust, and C on `en`, `fr`, `pl`, `ru`, and `ar`.

## Test plan

- `TestCLDREvaluator` in `runtime/go/runtime_test.go` (including decimal `1.5` in `ar` and `pl`, and custom bytecode passed with an arbitrary locale tag `"xx"` to prove evaluation is 100% bytecode-driven and ignores the `locale` string).
- Cross-runtime isomorphism suite in `tests/verify_isomorphism.py` testing `en`, `fr`, `pl`, `ru`, and `ar` across all 5 runtimes.

## Done criteria

- [ ] No runtime file (`runtime/go/cldr.go`, `runtime/js/src/cldr.ts`, `runtime/python/verba/cldr.py`, `runtime/rust/src/cldr.rs`, `runtime/core/src/verba.c`) contains hardcoded language switches (`"ru"`, `"pl"`, `"ar"`)
- [ ] Passing Polish or Arabic bytecode with a synthetic locale tag `"custom_loc"` evaluates Polish/Arabic categories accurately in all 5 runtimes
- [ ] `python3 tests/verify_isomorphism.py` verifies `en`, `fr`, `pl`, `ru`, and `ar` across all 5 runtimes and exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `minimal.smo` or `bidi.smo` fails any existing test vector.

## Maintenance notes

- Adding a new language to Verba now requires ONLY adding its CLDR rule instructions to `internal/cldr/rules.go`; zero changes are ever needed in Go, JS, Python, Rust, C, or Kotlin runtime readers.
