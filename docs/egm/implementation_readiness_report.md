# Goldfish Implementation Readiness Report (Stage 9)

**Target:** [`docs/plans/020-unified-documentation-website.md`](../plans/020-unified-documentation-website.md#L75-L138) (`Lines 75..138`)

## Reviewer Status

| Reviewer                       | Status    |
| ------------------------------ | --------- |
| `egm-implementation-readiness` | completed |
| `egm-codebase-details`         | completed |
| `egm-style`                    | completed |

## Executive Summary

- **Total Findings:** 7 (3 🔴 Blockers, 3 🟡 Major, 1 🟢 Nit)
- **Readiness Verdict:** **NOT READY** — An autonomous executor subagent with zero prior context will hit immediate blockers on (1) Astro + Starlight route splitting between `/` and `/docs/`, (2) `smoke.test.mjs` symbol verification against `runtime/kotlin` and `examples/` (which do not exist yet in the repository and belong to Plans 021–024), and (3) Svelte 5 component code and CLDR modulo bytecode evaluation in `PluralPlayground.svelte`.

---

## Prioritized Findings (Blockers -> Major -> Nits)

### 1. 🔴 Blocker: Unspecified Astro + Starlight Subpath Route Splitting Mechanics (`/` vs `/docs/`) and Missing `content.config.ts`

- **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
- **Affected Scope:** [`Lines 86-94`](../plans/020-unified-documentation-website.md#L86-L94), [`Lines 116-124`](../plans/020-unified-documentation-website.md#L116-L124)
- **Discrepancy Description**:
  1. Line 90 states: `Register @astrojs/starlight() mounted at /docs/.` However, `@astrojs/starlight` does **not** accept a `mount` or `base` config option inside `starlight({ ... })`. Conversely, setting Astro's top-level `base: '/docs'` in `astro.config.mjs` moves the **entire** Astro app—including `src/pages/index.astro`—under `/docs/`, violating the requirement that `src/pages/index.astro` resolves at `/`.
  2. In Starlight, routes map directly to the directory hierarchy under `src/content/docs/`. Because Step 5 (Lines 118–123) places `index.mdx` at `website/src/content/docs/index.mdx` alongside `getting-started/`, `runtimes/`, etc., Starlight will attempt to render `src/content/docs/index.mdx` at `/` (colliding with `src/pages/index.astro`) and render guides at `/getting-started/*` instead of `/docs/getting-started/*`.
  3. Step 2 also omits the required `website/src/content.config.ts` (defining `docsLoader()` and `docsSchema()` for Astro's Content Layer API) and omits exact `"scripts"` (`dev`, `build`, `preview`) in `website/package.json` (Line 79).
- **Rationale & Recommendation**:
  Provide the exact `website/package.json`, `website/src/content.config.ts`, and `website/astro.config.mjs` code blocks in Steps 1–2, and nest Starlight content under `website/src/content/docs/docs/` (so `src/content/docs/docs/index.mdx` resolves to `/docs/` and `dist/docs/index.html`, while `src/pages/index.astro` cleanly serves `/` and `dist/index.html`):
  - Update Step 5 paths from `website/src/content/docs/...` to `website/src/content/docs/docs/...` (e.g., `website/src/content/docs/docs/index.mdx`, `website/src/content/docs/docs/design.mdx`, `website/src/content/docs/docs/getting-started/...`) **or** configure `slug` transformation in `content.config.ts` to prefix all Starlight entry IDs with `docs/`.
  - Provide the exact `sidebar` configuration in `website/astro.config.mjs` with `/docs/...` slugs or `autogenerate: { directory: 'docs/getting-started' }`.

---

### 2. 🔴 Blocker: `smoke.test.mjs` Lacks Concrete Implementation and Collides with Unbuilt Plans (021–024) in `runtime/` and `examples/`

- **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
- **Affected Scope:** [`Lines 121-129`](../plans/020-unified-documentation-website.md#L121-L129)
- **Discrepancy Description**:
  1. Line 129 instructs the executor to create `website/tests/smoke.test.mjs` that: `Scans markdown code blocks and validates that referenced symbols match exported APIs in runtime/ and examples/.`
  2. Against actual repository state:
     - [`runtime/`](../../runtime/README.md) currently contains only `core`, `go`, `js`, `python`, and `rust`. **`runtime/kotlin` does not exist yet** (it is scheduled in Plan 024, whereas Plan 020 only depends on Plan 018 in [`docs/plans/README.md`](../plans/README.md#L42)).
     - [`examples/`](../../examples/README.md) currently contains **only** `examples/fullstack-ssr`. The standalone and migration examples (`python-fastapi`, `rust-cli`, `js-fastify`, `migration-gtk-c`, `migration-cli`, `android-app`) are created in Plans 021, 022, and 024.
  3. Without the concrete code for `website/tests/smoke.test.mjs`, an executor must guess how to parse multi-language markdown code fences (`go`, `c`, `js`/`ts`, `python`, `rust`, `kotlin`) and will write filesystem checks against `runtime/kotlin` or `examples/migration-*` that immediately fail when Plan 020 is executed in order (after Plan 018).
- **Rationale & Recommendation**:
  Embed the complete, runnable `website/tests/smoke.test.mjs` script in Step 6 using `node:test` and `node:assert/strict` that:
  1. Asserts `website/dist/index.html` and `website/dist/docs/index.html` exist after `npm run build --prefix website`.
  2. Verifies that the core runtime source files exist and export the canonical symbols documented in the guides:
     - Go ([`runtime/go/README.md`](../../runtime/go/README.md)): `LoadFile`, `LoadBytes`, `Catalog`, `Lookup`
     - C ([`runtime/core/include/verba.h`](../../runtime/core/include/verba.h)): `verba_load_file`, `verba_resolve`, `verba_lookup`, `verba_free`
     - JS/TS ([`runtime/js/src/index.ts`](../../runtime/js/src/index.ts)): `VerbaRuntime`, `Catalog`, `evaluateCategory`, `parseOperands`
     - Python ([`runtime/python/verba/__init__.py`](../../runtime/python/verba/__init__.py)): `Catalog`, `VerbaRuntime`, `evaluate_category`
     - Rust ([`runtime/rust/src/lib.rs`](../../runtime/rust/src/lib.rs)): `Catalog`, `from_bytes`, `OwnedCatalog`
     - Kotlin: checks `runtime/kotlin` if present on disk, or validates Kotlin guide snippets against the design contract (`VerbaCatalog`, `Verba.resolve`, `Verba.resolvePlural`) so Plan 020 can pass CI before Plan 024 runs.
  3. Scans all `.mdx` files under `website/src/content/docs/` to ensure code blocks for each runtime reference only valid canonical API symbols.

---

### 3. 🔴 Blocker: Underspecified Svelte 5 Runes, DOM Sync Protocol, and CLDR Modulo Bytecode Logic in Step 3 (`LanguageTabs.svelte` & `PluralPlayground.svelte`)

- **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
- **Affected Scope:** [`Lines 95-105`](../plans/020-unified-documentation-website.md#L95-L105)
- **Discrepancy Description**:
  1. **Missing `LanguageTabs.svelte` contract (Lines 97–100)**: Line 100 says `Dispatches custom events to synchronize snippet code blocks on the page`, but does not specify the Svelte 5 props signature (`$props()`), how language snippets are passed or rendered (e.g., a `snippets: Record<string, { label: string; code: string; lang: string }>` prop vs slots), or the custom window event name (`verba:lang-change`) so multiple `LanguageTabs` instances on the same page stay synchronized via `window.addEventListener`.
  2. **Underspecified `PluralPlayground.svelte` bytecode & discrepancy with `runtime/js/src/cldr.ts` (Lines 101–104)**:
     - Line 103 states: `Implements the 8-byte CLDR modulo bytecode algorithm ([Type, Operand, Modulus, Min, Max]) in client-side TypeScript.`
     - Line 104 states: `Displays computed category (one, few, many, other) and operand flags (n, i, v, w) in real time.`
     - In [`runtime/js/src/cldr.ts`](../../runtime/js/src/cldr.ts#L1-L39), there are **6** CLDR categories (`zero`, `one`, `two`, `few`, `many`, `other`) and **6** operands (`n`, `i`, `v`, `f`, `t`, `w` — `0: N`, `1: I`, `2: V`, `3: F`, `4: T`, `5: W`). Furthermore, raw 8-byte instruction arrays `[ruleType, operand, modLo, modHi, minLo, minHi, maxLo, maxHi]` do not encode the target category byte unless paired with the locale's rule table or category mapping (see [`runtime/js/src/cldr.ts`](../../runtime/js/src/cldr.ts#L137-L310) vs [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md#L68-L75)).
     - Without providing the complete Svelte 5 component code (including preset 8-byte bytecode rules for showcase locales like `en`, `pl`, `ru`, `ar`, `fr`, `ja` and the exact byte visualization), an executor will have to guess the bytecode arrays and evaluation logic.
- **Rationale & Recommendation**:
  Include the complete Svelte 5 implementation (using `$state`, `$derived`, `$effect`, `$props`) for both `website/src/components/LanguageTabs.svelte` and `website/src/components/PluralPlayground.svelte` directly in Step 3, aligned with [`runtime/js/src/cldr.ts`](../../runtime/js/src/cldr.ts).

---

### 4. 🟡 Major: Invalid GitHub Actions Job-Level Path Filter & Markdown Linter / Prettier Collisions with `website/`

- **Reviewer Lens:** `egm-codebase-details`
- **Affected Scope:** [`Lines 40-41`](../plans/020-unified-documentation-website.md#L40-L41), [`Lines 118-138`](../plans/020-unified-documentation-website.md#L118-L138)
- **Discrepancy Description**:
  1. **Invalid GitHub Actions syntax implied in Line 131**: Line 131 states: `Add docs-build job triggered on pull requests touching website/** or DESIGN.md.` In [`.github/workflows/ci.yml`](../../.github/workflows/ci.yml#L3-L8), `on.push` and `on.pull_request` are workflow-level triggers. GitHub Actions does **not** support `paths:` filters inside a job definition (`jobs.docs-build`). If an executor adds `on:` or `paths:` inside `jobs.docs-build`, GitHub Actions rejects the workflow YAML as invalid.
  2. **Root `npm run lint:md` and `npm run format:md` collision**:
     - Root [`package.json`](../../package.json#L7-L8) runs `markdownlint-cli2 '**/*.md'` and `prettier --write '**/*.md'`.
     - If an executor creates `.md` files (instead of `.mdx`) in `website/src/content/docs/` (Lines 120–123 do not specify `.mdx` extension for `getting-started/`, `runtimes/`, `migrations/`, `specs/`) with Astro YAML frontmatter (`---`), `npm run lint:md` (Line 138) will fail with `MD041/first-line-heading` because [`.markdownlint-cli2.jsonc`](../../.markdownlint-cli2.jsonc#L6-L9) enforces `"MD041": true` and only ignores `node_modules/**`.
     - Similarly, running `npm run format:md` (required by `AGENTS.md` Section 3) without a `.prettierignore` excluding `website/node_modules/**` and `website/dist/**` will cause Prettier to rewrite third-party packages in `website/node_modules/`.
- **Rationale & Recommendation**:
  1. In Step 5 (Lines 120–123), explicitly mandate `.mdx` extensions for all Starlight documentation pages (or add `"website/src/content/docs/**"` and `"website/dist/**"` to `.markdownlint-cli2.jsonc` and `.prettierignore`).
  2. In Step 6 (Lines 130–132), provide the exact YAML block to append to `.github/workflows/ci.yml` (`docs-build` job running on `ubuntu-latest` with `defaults.run.working-directory: website`, `npm ci`, `npm run build`, and `node tests/smoke.test.mjs` without invalid job-level `paths:` keys).

---

### 5. 🟡 Major: Incomplete CSS Theme Selectors (`tokens.css` & `starlight.css`) and Missing SVG Markup (`logo.svg` & `favicon.svg`)

- **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
- **Affected Scope:** [`Lines 81-84`](../plans/020-unified-documentation-website.md#L81-L84)
- **Discrepancy Description**:
  1. **SVG Assets (Line 81)**: [`DESIGN.md`](../../DESIGN.md#L31-L58) provides exact SVG XML only for `logo-mark.svg` (64x64). It describes `logo.svg` (horizontal wordmark with "verba" and "_Words, everywhere_") and `favicon.svg` (`@media (prefers-color-scheme: dark)`) only in prose.
  2. **Starlight Dark/Light Theme Polarity (Lines 83–84)**: Starlight uses `:root` for **dark** mode by default and `:root[data-theme='light']` for **light** mode. [`DESIGN.md` Section 6](../../DESIGN.md#L133-L146) shows a single `:root` block with `--sl-color-accent-low: var(--indigo-2)` and `--sl-color-accent-high: var(--indigo-11)`. Unless `tokens.css` defines semantic tokens for both `:root, :root[data-theme='light']` and `:root[data-theme='dark']` (plus `@media (prefers-color-scheme: dark)` fallback for `/` landing page), dark mode and light mode will clash between `/` and `/docs/`.
- **Rationale & Recommendation**:
  Provide the exact file contents for `website/src/assets/logo.svg`, `website/src/assets/logo-mark.svg`, `website/src/assets/favicon.svg`, `website/src/styles/open-props.css`, `website/src/styles/tokens.css` (including `--code-bg`, `--font-sans`, `--font-mono`, and both `[data-theme='light']` / `[data-theme='dark']` selectors), and `website/src/styles/starlight.css` in Step 1.

---

### 6. 🟡 Major: Missing Exact Filenames for Step 5 Guides and Missing Benchmark Source Reference in Step 4

- **Reviewer Lens:** `egm-implementation-readiness`, `egm-codebase-details`
- **Affected Scope:** [`Lines 114-124`](../plans/020-unified-documentation-website.md#L114-L124)
- **Discrepancy Description**:
  1. Line 114 specifies: `Micro-benchmark performance showcase comparing sMO lookups against traditional gettext and JSON i18n runtimes`, but does not link [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md#L11-L18) where the empirical benchmarks are defined (Go `10.89 ns/op`, C `11.69 ns/op`, Rust `16.48 ns/op`, JS/TS `660.85 ns/op` & `4,115 bytes` gzipped, Python `2,078 ns/op`).
  2. Lines 120–123 list four subdirectories (`getting-started/`, `runtimes/`, `migrations/`, `specs/`) without specifying the exact target `.mdx` filenames, leaving sidebar link resolution in `astro.config.mjs` ambiguous.
- **Rationale & Recommendation**:
  - In Line 114, explicitly cite [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md) and list the exact metrics to display.
  - In Step 5 (Lines 120–123), enumerate the exact `.mdx` file paths (e.g., `getting-started/installation.mdx`, `getting-started/cli-workflow.mdx`, `runtimes/go.mdx`, `runtimes/c.mdx`, `runtimes/js.mdx`, `runtimes/python.mdx`, `runtimes/rust.mdx`, `runtimes/kotlin.mdx`, `migrations/gnu-gettext.mdx`, `specs/smo-format.mdx`, `specs/cldr-bytecode.mdx`).

---

### 7. 🟢 Nit: Missing `## Done criteria` Section and `npm run format:md` Gate

- **Reviewer Lens:** `egm-style`
- **Affected Scope:** [`Lines 134-139`](../plans/020-unified-documentation-website.md#L134-L139)
- **Discrepancy Description**:
  - Step 7 (Lines 134–138) omits `npm run format:md` (required by `AGENTS.md` Section 3 before `npm run lint:md`), and the plan omits the standard `## Done criteria` section (including updating the Plan 020 status row in `docs/plans/README.md` to `DONE`) present in other repository plans such as [`018-integration-samples-and-guides.md`](../plans/018-integration-samples-and-guides.md#L119-L125).
- **Rationale & Recommendation**:
  Add `- [ ] Run npm run format:md` to Step 7 and append a `## Done criteria` checklist at the end of the file.
