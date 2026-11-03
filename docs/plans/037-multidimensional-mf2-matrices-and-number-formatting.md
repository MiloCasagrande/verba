# Plan 037: Implement Multidimensional MF2 Jump Matrices and Canonical Number Formatting Across Compiler & Runtimes

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/compiler/compiler.go runtime/go/ runtime/js/ runtime/python/ runtime/rust/ runtime/core/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (Spec Completeness — Mode B Multidimensional MF2 & Canonical Number Symbols)
- **Effort**: L
- **Risk**: MED
- **Depends on**: `docs/plans/031-deterministic-named-parameter-resolution.md`, `docs/plans/033-cldr-bytecode-category-encoding-and-vm.md`
- **Category**: arch
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

`docs/specs/core_architecture.md` (Section 1.2 Mode B) and `docs/specs/data_model_and_format.md` (Sections 2.2, 5, and 6) specify two signature capabilities of Verba:

1. **Multidimensional MF2 Selectors (`.match $gender $count`)**: Translators author multidimensional rules like:

   ```po
   #, mf2-format
   msgid "{ $actor } updated { $count } tasks."
   msgstr ""
   ".match $actorGender $count\n"
   "female one {{Elle a mis à jour 1 tâche.}}\n"
   "female * {{Elle a mis à jour {$count} tâches.}}\n"
   "male one {{Il a mis à jour 1 tâche.}}\n"
   "* * {{Mise à jour de {$count} tâches.}}"
   ```

   Currently, `internal/compiler/compiler.go:501-545` treats the `.match` header as a single plural variable and emits only a 1D 6-element plural jump matrix (`categories[0..5]`), so any multidimensional `.match` fails to match its two-key patterns (`"female one"`) and collapses every branch to default!

2. **Canonical Number Formatting (`:number`)**: `data_model_and_format.md` Section 2.2 & 6 specify segment type `0x02` (`{ $count :number }`) formatted using canonical locale decimal and grouping separators (e.g. `,` and `\u202F` for `fr`, `.` and `,` for `en`, `,` and `.` for `de`/`it`/`es`) to prevent Node/Chrome vs. Safari SSR hydration mismatches. Currently, `compiler.go` never emits `segType: 0x02`, and runtimes treat `0x02` identically to `0x01` (`strconv.Itoa` / `.toString()`).

## Current state

- `internal/compiler/compiler.go` (lines 55–60, 301–308, 501–545):
  `dynamicMessagePlan` has only `categories [6]*variantDesc` and writes a fixed 16-byte 1D plural matrix (`6 * uint16 + 4B pad`).
- `runtime/go/runtime.go` (line 397), `runtime/js/src/runtime.ts` (line 472), `runtime/python/verba/runtime.py` (line 439), `runtime/rust/src/lib.rs` (line 282), `runtime/core/src/verba.c` (line 753):
  Only handle `EntryTypeDynamic = 0x02` as a 1D 6-slot plural jump matrix, and treat segment `0x02` identically to `0x01`.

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

- `internal/compiler/compiler.go`
- `internal/compiler/compiler_test.go`
- `runtime/go/runtime.go`
- `runtime/go/interpolate.go`
- `runtime/go/runtime_test.go`
- `runtime/js/src/runtime.ts`
- `runtime/js/test/runtime.test.ts`
- `runtime/python/verba/runtime.py`
- `runtime/python/tests/test_runtime.py`
- `runtime/rust/src/lib.rs`
- `runtime/rust/tests/test_runtime.rs`
- `runtime/core/include/verba.h`
- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `tests/verify_isomorphism.py`
- `docs/specs/data_model_and_format.md`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/extractor/**`, `internal/po/**`, `internal/checker/**`

## Git workflow

- Branch: `advisor/037-multidim-mf2-and-number-formatting`
- Commit message style: conventional commits (`feat(compiler,runtime): implement multidimensional MF2 jump matrices and canonical number formatting`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Compile Multidimensional `.match` (EntryType `0x03`) and `:number` Segments (`segType: 0x02`) in `internal/compiler/compiler.go`

To preserve 100% binary compatibility with existing 1D `EntryTypeDynamic` (`0x02`) entries in `minimal.smo` and `bidi.smo`:

1. Keep 1D plural `.match $count` and Mode A `msgid_plural` as `EntryTypeDynamic = 0x02` (16-byte 6-element jump matrix).
2. Introduce `EntryTypeMultiDynamic = 0x03` (or encode 1D string-enum / 2D plural $\times$ string-enum matrices under `0x03`) when `.match` has either:
   - Multiple selector variables (e.g. `.match $actorGender $count`), OR
   - Non-plural string selector keys (e.g. `female`, `male`, `other`).
     **Binary layout of an `0x03` Multi-Selector Descriptor (8-byte aligned)**:
   - `dimCount` (`uint8`), `pluralDimIndex` (`uint8`, `0xFF` if no plural dimension), `reserved` (`uint16`): 4 bytes.
   - For each dimension `d` (`0 .. dimCount-1`):
     - `varIdx` (`uint16`): canonical variable index in sorted `args`.
     - `keyCount` (`uint16`): `6` for a plural dimension (categories `0..5`), or `K` (`len(enumKeys) + 1`, where `0..K-2` are sorted string literal offsets/lengths in the string pool and `K-1` is the wildcard `*`).
     - For enum dimensions, `K-1` pairs of `(strOffset uint16, strLen uint16)` pointing to the interned key string in the string pool (e.g. `"female"`, `"male"`).
   - Followed by the flattened Cartesian `uint16` variant offset array of length $\prod \text{keyCount}_d$, padded to 8-byte alignment!
3. In `parseSegments` (`internal/compiler/compiler.go:586-607`):
   - When `varExpr` contains `:number` (e.g. `{ $count :number }`), strip `:number`, resolve the variable name in `varMap`, and emit `segType: 0x02` instead of `0x01`.

**Verify**: `go test -v ./internal/compiler/...` $\rightarrow$ exits 0.

### Step 2: Evaluate `EntryTypeMultiDynamic` (`0x03`) and Canonical `:number` (`0x02`) Formatting in Go (`runtime/go`)

1. In `runtime/go/runtime.go`:
   - Add `EntryTypeMultiDynamic uint8 = 0x03` (and allow `0x03` in `LoadBytes` entry type validation).
   - In `resolveEntry`, for `EntryTypeMultiDynamic`, evaluate each dimension `d`:
     - Fetch argument value `val, _ := resolveVariable(varIdx, args)`.
     - If `d == pluralDimIndex`, `coord = int(EvaluateCategory(loc.ID, cldrBytecode, val))`.
     - Else, match `formatArgValue(val)` against the `K-1` interned key strings; if none match, `coord = K - 1` (wildcard `*`).
     - Compute flattened index `flatIdx = flatIdx*keyCount + coord`, read `varOffset` from the matrix, and call `c.interpolateVariant(varOffset, args, isRTL)`.
2. In `runtime/go/interpolate.go`:
   - Add `formatCanonicalNumber(locale string, val any) string` that formats numeric values with canonical CLDR separators per locale language (`en`/`ja`/`zh`: `,` group, `.` decimal; `fr`: `\u202F` group, `,` decimal; `de`/`es`/`it`/`nl`/`pt`: `.` group, `,` decimal; `ar`/`ru`/`pl`: `\u00A0` group, `,` decimal).
   - In `interpolateVariant`, when `segType == 0x02`, format `val` using `formatCanonicalNumber(loc.ID, val)`.

**Verify**: `go test -v ./runtime/go/...` $\rightarrow$ exits 0.

### Step 3: Implement `EntryTypeMultiDynamic` (`0x03`) and Canonical `:number` (`0x02`) Formatting in JS, Python, Rust, and C

Implement the exact same `0x03` multidimensional matrix evaluator and `0x02` canonical number formatter in:

1. `runtime/js/src/runtime.ts`
2. `runtime/python/verba/runtime.py`
3. `runtime/rust/src/lib.rs`
4. `runtime/core/src/verba.c` (and add `#define VERBA_ENTRY_MULTI_DYNAMIC 0x03` in `runtime/core/include/verba.h`)
5. Allow `0x03` in `scripts/verify_smo_alignment.py` line 121 (`if entry_type not in (0x00, 0x01, 0x02, 0x03):`).

**Verify**: Run all 5 runtime test suites and `python3 scripts/verify_smo_alignment.py`.

### Step 4: Add Multidimensional `.match $actorGender $count` and `{ $count :number }` Isomorphism Tests

In `tests/verify_isomorphism.py`:

- Add a Mode B multidimensional entry to the compiler roundtrip test:

  ```po
  #, mf2-format
  msgctxt "task_notification"
  msgid "{ $actor } updated { $count } tasks."
  msgstr ""
  ".match $actorGender $count\n"
  "female one {{{$actor} a mis à jour 1 tâche.}}\n"
  "female * {{{$actor} a mis à jour {$count :number} tâches.}}\n"
  "male one {{{$actor} a mis à jour 1 tâche (m).}}\n"
  "* * {{Mise à jour de {$count :number} tâches par {$actor}.}}"
  ```

- Test all combinations (`actorGender="female", count=1`, `actorGender="female", count=1234`, `actorGender="male", count=1`, `actorGender="other", count=1000000`) across all 5 runtimes (Go, JS, Python, Rust, C) and assert 100% bit-for-bit equality (including narrow NBSP `\u202f` grouping in French for `1234` $\rightarrow$ `"1\u202f234"`).

**Verify**: `python3 tests/verify_isomorphism.py` $\rightarrow$ exits 0 with 100% bit-for-bit isomorphism across all 5 runtimes.

## Test plan

- `TestCompileMultiDimensionalMF2AndNumberFormatting` in `internal/compiler/compiler_test.go`.
- Multidimensional gender $\times$ plural + `:number` formatting test in `tests/verify_isomorphism.py` across Go, JS, Python, Rust, and C.

## Done criteria

- [ ] `.match $actorGender $count` compiles into a flattened jump matrix and resolves accurately across all 5 runtimes
- [ ] `{ $count :number }` formats numbers with canonical locale grouping and decimal separators identically in Go, JS, Python, Rust, and C
- [ ] `python3 tests/verify_isomorphism.py` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if the JS bundle size (`runtime/js/dist/index.min.js` gzipped) exceeds the 5KB budget (`node runtime/js/scripts/check-size.js`).

## Maintenance notes

- Keeping 1D plural matrices as `EntryType 0x02` (16 bytes) avoids any overhead on simple plural entries while `EntryType 0x03` handles arbitrary $N$-dimensional `.match` combinations.
