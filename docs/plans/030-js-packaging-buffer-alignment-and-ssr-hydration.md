# Plan 030: Decouple React from `@verba/runtime` Root Entrypoint, Realign Node Buffers, and Fix Full-Stack SSR Browser Hydration

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- runtime/js/ examples/fullstack-ssr/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Client Runtime Correctness & Browser Hydration)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/028-locale-fallback-cycle-guard-and-c-rust-parity.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Four bugs currently affect `@verba/runtime` (`runtime/js`) and `examples/fullstack-ssr`:

1. **Unconditional React Import in Root Entrypoint**: `runtime/js/src/index.ts` re-exports `./react.js`. Because `./react.js` contains `import React from "react"`, importing `@verba/runtime` in any non-React environment (Node.js backend, Vanilla JS, Web Components, Svelte, or native browser ESM) crashes if `react` is not installed or mapped.
2. **Node.js `Buffer` Alignment Crash**: `Catalog.constructor` (`runtime/js/src/runtime.ts:333-344`) constructs `new BigUint64Array(uint8.buffer, uint8.byteOffset + indexTableOffset, ...)`. In Node.js, `fs.readFileSync()` allocates small buffers (<4KB) from a shared `ArrayBuffer` slab at arbitrary `byteOffset`s that are often not multiples of 8, throwing `VerbaError: sub-table offset violates 8-byte alignment: buffer offset ... unaligned` on completely valid `.smo` files.
3. **Missing `VerbaArgs`, `VerbaOptions`, and `new VerbaRuntime(buffer, locale)` Overload**: Root `README.md`, `runtime/js/README.md`, and `examples/fullstack-ssr/static/client.ts` import `type VerbaArgs, type VerbaOptions` and call `new VerbaRuntime(buffer, "it")`, but neither type alias exists in `runtime/js/src/` and `VerbaRuntime.constructor` ignores the second `locale` parameter. Furthermore, `runtime/js/package.json` points CJS types to `./dist/index.d.cts`, which is not generated.
4. **Broken Browser Hydration in `examples/fullstack-ssr`**: `examples/fullstack-ssr/server.go:39,138-143` serves unbundled `runtime/js/dist/index.js` at `/runtime.js`. When opened in a real browser, `/runtime.js` attempts to import `./runtime.js`, `./cldr.js`, `./xxhash.js`, `./react.js`, and `"react"`, which fail with 404s and bare-specifier errors.

## Current state

- `runtime/js/src/index.ts` (lines 27–37):

  ```typescript
  export { VerbaContext, VerbaProvider, useVerba, T } from "./react.js";
  ```

- `runtime/js/src/runtime.ts` (lines 235–246, 333–344, 512–520):

  ```typescript
  const absoluteOffset = uint8.byteOffset + indexTableOffset;
  if (absoluteOffset % 8 !== 0) {
    throw new VerbaError(
      `sub-table offset violates 8-byte alignment: buffer offset ${absoluteOffset} unaligned`,
    );
  }
  ```

  and

  ```typescript
  constructor(catalogOrBuffer?: Catalog | ArrayBuffer | Uint8Array) {
  ```

- `examples/fullstack-ssr/server.go` (lines 37–49):

  ```go
  func findRuntimeJsPath() (string, error) {
   candidates := []string{
    "../../runtime/js/dist/index.js",
    "runtime/js/dist/index.js",
    "../../../runtime/js/dist/index.js",
   }
  ```

## Commands you will need

| Purpose             | Command                                   | Expected on success  |
| :------------------ | :---------------------------------------- | :------------------- |
| Build JS runtime    | `npm run --prefix runtime/js build`       | exit 0, bundle < 5KB |
| Test JS runtime     | `npm test --prefix runtime/js`            | exit 0               |
| Test Go SSR server  | `go test -v ./examples/fullstack-ssr/...` | exit 0               |
| Test SSR E2E parity | `node examples/fullstack-ssr/test.mjs`    | exit 0               |

## Scope

**In scope** (the only files you should modify):

- `runtime/js/src/runtime.ts`
- `runtime/js/src/index.ts`
- `runtime/js/package.json`
- `runtime/js/test/runtime.test.ts`
- `runtime/js/test/react.test.js`
- `examples/fullstack-ssr/server.go`
- `examples/fullstack-ssr/test.mjs`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/**`, `runtime/go/**`, `runtime/python/**`, `runtime/rust/**`, `runtime/core/**`

## Git workflow

- Branch: `advisor/030-js-packaging-and-ssr-hydration`
- Commit message style: conventional commits (`fix(js): decouple react from root index, realign Node buffers, and serve bundled runtime in SSR example`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Add `VerbaArgs`, `VerbaOptions`, `locale` constructor parameter, and automatic `Uint8Array` realignment in `runtime/js/src/runtime.ts`

1. In `runtime/js/src/runtime.ts`:
   - Export type aliases:

     ```typescript
     export type VerbaArgs = Record<string, unknown> | unknown[];
     export type VerbaOptions = ResolveOptions;
     ```

   - In `Catalog.constructor(data: ArrayBuffer | Uint8Array)`:
     If `data instanceof Uint8Array` and `data.byteOffset % 8 !== 0`, copy `data` into a fresh aligned `new Uint8Array(data)` so `uint8.byteOffset` is `0` (8-byte aligned), while preserving zero-copy when `data.byteOffset % 8 === 0` or when `data instanceof ArrayBuffer`.
   - In `VerbaRuntime.constructor(catalogOrBuffer?: Catalog | ArrayBuffer | Uint8Array, locale?: string)`:
     Accept optional `locale?: string` and, if provided, set `this.currentLocale = locale` after loading `catalogOrBuffer`.

**Verify**: `npm run --prefix runtime/js build` $\rightarrow$ exits 0.

### Step 2: Remove `./react.js` from `runtime/js/src/index.ts` and fix `runtime/js/package.json` exports

1. In `runtime/js/src/index.ts`:
   - Export `type { ResolveOptions, LocaleEntry, VerbaArgs, VerbaOptions } from "./runtime.js";`.
   - Remove the `export { VerbaContext, VerbaProvider, useVerba, T } from "./react.js"` block so the root `@verba/runtime` entrypoint has zero dependency on `react`. React bindings remain exported under the subpath `@verba/runtime/react` (`dist/react.js`).
2. In `runtime/js/test/react.test.js`:
   - Import `Catalog, registerVerbaElement, setDefaultCatalog, VerbaTextElement` from `../dist/index.js` and import `VerbaProvider, useVerba, T` from `../dist/react.js`.
3. In `runtime/js/package.json`:
   - Change `"require": { "types": "./dist/index.d.cts", ... }` to `"types": "./dist/index.d.ts"`.

**Verify**: `npm run --prefix runtime/js build && npm test --prefix runtime/js` $\rightarrow$ exits 0, and `grep "react" runtime/js/dist/index.min.js` returns no matches.

### Step 3: Serve bundled `runtime/js/dist/index.min.js` in `examples/fullstack-ssr/server.go` and verify `/runtime.js` in `examples/fullstack-ssr/test.mjs`

1. In `examples/fullstack-ssr/server.go` (`findRuntimeJsPath`, lines 37–49):
   - Point candidates to `runtime/js/dist/index.min.js` instead of `runtime/js/dist/index.js`.
2. In `examples/fullstack-ssr/test.mjs`:
   - Add an HTTP fetch assertion against `${baseUrl}/runtime.js` and `${baseUrl}/static/client.js`, verifying that both return HTTP 200 and that `/runtime.js` contains no relative `./` imports or bare `"react"` imports.
   - Compile `examples/fullstack-ssr/static/client.ts` with `npx --prefix runtime/js tsc --noEmit` (or verify its imports match `dist/index.d.ts`).

**Verify**: `go test -v ./examples/fullstack-ssr/... && node examples/fullstack-ssr/test.mjs` $\rightarrow$ exits 0.

### Step 4: Add unit tests for unaligned `Uint8Array` views and `new VerbaRuntime(buffer, locale)` in `runtime/js/test/runtime.test.ts`

In `runtime/js/test/runtime.test.ts`:

1. Add a test that creates an intentionally unaligned slice (`const padded = new Uint8Array(fileBuf.byteLength + 3); padded.set(fileBuf, 3); const unalignedSlice = padded.subarray(3);`) and passes `unalignedSlice` to `new Catalog(unalignedSlice)` and `new VerbaRuntime(unalignedSlice, "en_US")`, asserting that it loads cleanly and resolves `"hello_world"` to `"Hello, World!"`.

**Verify**: `npm test --prefix runtime/js` $\rightarrow$ exits 0.

## Test plan

- Unaligned `Uint8Array` view (`byteOffset % 8 === 3`) test in `runtime/js/test/runtime.test.ts`.
- `new VerbaRuntime(buffer, "en_US")` two-argument constructor test in `runtime/js/test/runtime.test.ts`.
- `/runtime.js` self-contained bundle check in `examples/fullstack-ssr/test.mjs`.

## Done criteria

- [ ] `npm run --prefix runtime/js build && npm test --prefix runtime/js` exits 0
- [ ] `grep "react" runtime/js/dist/index.min.js` returns 0 matches (exit code 1)
- [ ] `go test -v ./examples/fullstack-ssr/... && node examples/fullstack-ssr/test.mjs` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `runtime/js/scripts/check-size.js` fails the <5KB minified/gzipped budget.

## Maintenance notes

- Framework-specific bindings (`./react`, and future `./svelte` or `./vue`) must always live in dedicated subpath exports and never be re-exported from the root `src/index.ts`.
