# Plan 039: Reconcile Specifications, ADRs, Roadmap, and Guides with Actual Codebase Architecture

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- docs/specs/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (Documentation Accuracy & Spec Alignment)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/029-cli-io-error-propagation-and-path-security.md`, `docs/plans/032-persist-hash-seed-and-guard-64kb-offsets.md`, `docs/plans/033-cldr-bytecode-category-encoding-and-vm.md`
- **Category**: docs
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Several specification documents and roadmap items contain stale or contradictory descriptions that mislead contributors and clean-room implementers:

1. **22-Byte vs. 24-Byte Locale Directory Entry (`docs/specs/data_model_and_format.md:89-98`)**: Section 3 lists only 4 fields (`8B + 2B + 4B + 8B = 22 bytes`), omitting the 2-byte alignment padding at offset `14..16` (`<8sHIHQ` = 24 bytes) that every runtime and compiler actually uses.
2. **Stale Go/JS API Names in `docs/specs/core_architecture.md`**: Line 94 uses `verba.WithContext("header")` (the actual exported symbol in `runtime/go` is `verba.Context("header")`), and line 104 uses `class Verba` (the actual exported class in `runtime/js` is `VerbaRuntime` / `Catalog`).
3. **Config Schema Mismatch in `docs/specs/discovery_and_boundaries.md` and `docs/specs/extraction_engine.md`**: Documents only snake_case keys without noting the primary `verba.config.json` camelCase schema used in `getting_started.md`.

## Current state

- `docs/specs/data_model_and_format.md` (lines 89–98):

  ```markdown
  Each locale block contains:

  1. **Locale Identifier (8 bytes)**: Null-padded BCP 47 string (e.g. `en_US\0\0\0`, `fr_FR\0\0\0`).
  2. **Fallback Locale Index (2 bytes)**: Index of parent locale in directory (e.g. `fr_CA` $\rightarrow$ `fr` $\rightarrow$ `0xFFFF` for root).
  3. **Message Count (4 bytes)**: Number of translation entries.
  4. **Index Table Offset (8 bytes, 8-byte aligned)**: Pointer to the hash index table.
  ```

- `docs/specs/core_architecture.md` (lines 84–117): Uses `verba.WithContext("header")` and `class Verba`.

## Commands you will need

| Purpose         | Command             | Expected on success |
| :-------------- | :------------------ | :------------------ |
| Format Markdown | `npm run format:md` | exit 0              |
| Lint Markdown   | `npm run lint:md`   | exit 0, 0 errors    |

## Scope

**In scope** (the only files you should modify):

- `docs/specs/data_model_and_format.md`
- `docs/specs/core_architecture.md`
- `docs/specs/discovery_and_boundaries.md`
- `docs/specs/extraction_engine.md`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- Any source code files outside `docs/`.

## Git workflow

- Branch: `advisor/039-reconcile-specs-and-roadmap`
- Commit message style: conventional commits (`docs(specs): align binary layout, API symbols, and config schema with codebase`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Update `docs/specs/data_model_and_format.md` Section 1.2, 2.1, and 3

In `docs/specs/data_model_and_format.md`:

1. In Section 1.2, document bytes `10..12` as `Hash Seed (uint16, default 0x0000)`.
2. In Section 2.1, document the exact 8-byte bit-packed CLDR instruction layout (`[RuleTypeAndCategoryFlags: 1B] [Operand: 1B] [Modulus: 2B] [RangeMin: 2B] [RangeMax: 2B]`).
3. In Section 3, document the 24-byte Locale Directory Entry layout including field 4: `Padding / Reserved (2 bytes, uint16 = 0x0000)` at bytes `14..16` so `Index Table Offset (8 bytes, uint64)` starts at byte `16` (8-byte aligned).

**Verify**: `npm run lint:md` $\rightarrow$ exits 0.

### Step 2: Update `docs/specs/core_architecture.md`, `discovery_and_boundaries.md`, and `extraction_engine.md`

1. In `docs/specs/core_architecture.md` (lines 84–136): Update Go, JS/TS, and Python snippets to use `verba.LoadFile`, `cat.T(..., verba.Args{...}, verba.Context("header"))`, `VerbaRuntime` / `Catalog`, and `from verba import Catalog`, matching `README.md`.
2. In `docs/specs/discovery_and_boundaries.md` and `docs/specs/extraction_engine.md`: Show the canonical `verba.config.json` schema (`sourceLocale`, `targetLocales`, `localesDir`, `markers`, `include`, `ignore`) and note that snake_case aliases (`source_locale`, etc.) and marker objects are also accepted.

**Verify**: `npm run format:md && npm run lint:md` $\rightarrow$ exits 0.

## Test plan

- `npm run format:md && npm run lint:md`
- `grep -rn "WithContext" docs/specs/` returns 0 matches.

## Done criteria

- [ ] `docs/specs/data_model_and_format.md` documents the 24-byte locale directory entry (`8 + 2 + 4 + 2 + 8`)
- [ ] `grep -rn "WithContext" docs/specs/` returns 0 matches
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `npm run lint:md` reports any markdownlint violations.

## Maintenance notes

- Keep code snippets in `docs/specs/core_architecture.md` synchronized with the verified examples in root `README.md`.
