# Plan 012: TypeScript/JavaScript Zero-Parser Runtime (<5KB)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the lightweight (<5KB minified/gzipped), zero-parser TypeScript/JavaScript runtime package (`runtime/js`) for Browser and Node.js environments.

**Architecture:** Operates directly over `ArrayBuffer` and `DataView` without deserialization or AST building. Uses `BigUint64Array` over strictly 8-byte aligned index tables (`offset % 8 === 0`), evaluates CLDR modulo bytecode in JavaScript, applies BiDi isolation for RTL locales, and guarantees zero hydration flicker during SSR.

**Tech Stack:** TypeScript 5+, Node.js 20+, native `TypedArray` APIs, Node test runner / Vitest.

**Spec:** [`docs/specs/data_model_and_format.md`](../docs/specs/data_model_and_format.md), [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0002-smo-binary-format-decision-trees.md`](../docs/decisions/0002-smo-binary-format-decision-trees.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

## Global Constraints

- Primary header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
- Standard Little-Endian byte order (`dataView.getUint32(..., true)`).
- Never construct `BigUint64Array` on unaligned offsets (`offset % 8 === 0` invariant).
- Zero external dependencies; no runtime ICU, Intl.PluralRules reliance for selection, or MF2 parsers.
- Total bundle size must not exceed 5KB minified and gzipped.

---

## Status

- **Priority**: P1 (Roadmap Task 2.2)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/004-smo-golden-binary-fixture.md, plans/011-go-runtime-zero-alloc.md
- **Category**: core-architecture
- **Planned at**: commit `be47953`, 2026-10-29

## Commands you will need

| Purpose       | Command                             | Expected on success    |
| :------------ | :---------------------------------- | :--------------------- |
| Run JS tests  | `npm test --prefix runtime/js`      | all tests pass, exit 0 |
| Check bundle  | `npm run build --prefix runtime/js` | output < 5KB gzipped   |
| Lint markdown | `npm run lint:md`                   | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/js/package.json`: Package manifest for `@verba/runtime`.
- `runtime/js/src/xxhash.ts`: Pure JavaScript 64-bit xxHash implementation matching Go and Python bit-for-bit.
- `runtime/js/src/cldr.ts`: Compact CLDR modulo condition evaluator.
- `runtime/js/src/runtime.ts`: Zero-copy binary reader over `ArrayBuffer` with BiDi isolation.
- `runtime/js/test/runtime.test.ts`: Test suite verifying output against `testdata/fixtures/minimal.json` and `testdata/fixtures/minimal.smo`.

**Out of scope**:

- React or Vue framework wrapper components (belongs to Phase 3).

## Git workflow

- Branch: `advisor/012-js-runtime`
- Commit message: `feat(runtime/js): implement lightweight zero-parser JS/TS runtime`

## Implementation Steps

### Step 1: RED — Write Failing Test Against Golden Fixture

Create `runtime/js/test/runtime.test.ts`:

- Load `testdata/fixtures/minimal.smo` as `ArrayBuffer`.
- Verify instantiation: `const verba = new VerbaRuntime(buffer)`.
- Assert identical strings for all cases in `testdata/fixtures/minimal.json`.

Run tests:

```bash
npm test --prefix runtime/js
```

**Verify**: Test fails because `@verba/runtime` is not implemented yet.

### Step 2: GREEN — Implement xxHash64 & CLDR Modulo Evaluator

Create `runtime/js/src/xxhash.ts` and `runtime/js/src/cldr.ts`:

- Implement standard 64-bit xxHash using BigInt arithmetic.
- Implement modulo condition evaluation: `(value % mod >= min && value % mod <= max)`.

### Step 3: GREEN — Implement `VerbaRuntime` Class

Create `runtime/js/src/runtime.ts`:

- Read 32-byte header, assert magic is `0x42524556` (`VERB`).
- Create `BigUint64Array` over index table at 8-byte aligned offset.
- Binary search hash entries.
- Slices template segments and interpolates parameters.
- Wrap RTL parameters in `\u2068` and `\u2069` if BiDi flag is set.

Run tests:

```bash
npm test --prefix runtime/js
```

**Verify**: All test assertions PASS.

### Step 4: Verify Bundle Size Gate

Build and check minified/gzipped bundle size:

```bash
npm run build --prefix runtime/js
```

**Verify**: Production bundle size is `< 5KB` gzipped.

### Step 5: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [x] `runtime/js/` exists as a self-contained TypeScript package.
- [x] Correctly parses `minimal.smo` and matches all cases in `minimal.json`.
- [x] Never encounters `RangeError` from unaligned `BigUint64Array` construction.
- [x] Bundle size is strictly below 5KB gzipped.
- [x] `plans/README.md` status row updated to DONE.
