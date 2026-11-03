# Consolidated EGM Review Report — Plan 020: Unified Astro & Svelte Documentation Website (`website/`)

**Target Document**: [`docs/plans/020-unified-documentation-website.md`](../plans/020-unified-documentation-website.md)
**Semantic Split**: `FeatureRange: 1..74` | `DetailedRange: 75..138`
**Stage Reports Synthesized**:

- Stage 5 (Initial Zoom Out): [`docs/egm/zoom_out_report.md`](zoom_out_report.md)
- Stage 6 (Comprehension Test): [`docs/egm/comprehension_report.md`](comprehension_report.md)
- Stage 7 (Critic Review): [`docs/egm/critic_report.md`](critic_report.md)
- Stage 8 (Intermediate Zoom Out): [`docs/egm/intermediate_zoom_out_report.md`](intermediate_zoom_out_report.md)
- Stage 9 (Implementation Readiness Test): [`docs/egm/implementation_readiness_report.md`](implementation_readiness_report.md)

---

## Executive Summary

- **Consolidated Action Items**: 8 (3 🔴 Blockers, 3 🟡 Major, 2 🟢 Nits)
- **Overall Assessment**: Plan 020 provides a clear structural outline, but leaves three execution blockers that would cause an autonomous subagent to fail or guess implementation mechanics:
  1. Placing Starlight documentation root at `website/src/content/docs/index.mdx` collides with `website/src/pages/index.astro` at `/` because `@astrojs/starlight` does not have a plugin-level `base` setting.
  2. `PluralPlayground.svelte` and `LanguageTabs.svelte` lack concrete code and propose re-implementing the 8-byte CLDR modulo bytecode interpreter instead of importing `@verba/runtime` (`runtime/js/src/cldr.ts`) and using Starlight's native `<Tabs syncKey="verba_lang_pref">` in `/docs/`.
  3. `website/tests/smoke.test.mjs` lacks concrete code and attempts to verify symbols against `runtime/kotlin` and `examples/*`, which do not exist until Plans 021–024 are executed.

---

## Consolidated Actionable Tasks (Prioritized)

### 🔴 Blockers

#### B-1. Resolve `/` vs `/docs/` Route Collision via `src/content/docs/docs/` Hierarchy and Include `content.config.ts`

- **Source Findings**: Stage 6 (#1), Stage 7 (#1), Stage 8 (#1), Stage 9 (#1)
- **Affected Scope**: [Lines 7, 50, 58–63, 88–93, 118–123](../plans/020-unified-documentation-website.md#L50-L123)
- **Problem**: `@astrojs/starlight` has no plugin-scoped `mount` or `base` option, and Astro's global `base: '/docs'` would move `src/pages/index.astro` away from `/`. Placing the docs index at `website/src/content/docs/index.mdx` causes Starlight to claim `/`, colliding with `website/src/pages/index.astro`. Additionally, Step 2 omits `website/src/content.config.ts` (required for Astro Content Layer `docsLoader()` / `docsSchema()`).
- **Actionable Fix**:
  1. Nest all Starlight documentation pages under `website/src/content/docs/docs/` (i.e., `website/src/content/docs/docs/index.mdx`, `website/src/content/docs/docs/design.mdx`, `website/src/content/docs/docs/getting-started/`, `website/src/content/docs/docs/runtimes/`, `website/src/content/docs/docs/migrations/`, `website/src/content/docs/docs/specs/`). This routes Starlight cleanly to `/docs/*` (`dist/docs/index.html`) while `src/pages/index.astro` serves `/` (`dist/index.html`).
  2. Provide exact code blocks in Steps 1–2 for `website/package.json` (including `"scripts": { "dev": "astro dev", "build": "astro build", "preview": "astro preview", "test": "node --test tests/smoke.test.mjs" }`), `website/src/content.config.ts`, and `website/astro.config.mjs` (configuring sidebar categories with `autogenerate: { directory: 'docs/...' }`).

#### B-2. Reuse `@verba/runtime` in `PluralPlayground.svelte` and Native Starlight `<Tabs syncKey>` in `/docs/`

- **Source Findings**: Stage 5 (#1, #2), Stage 6 (#2), Stage 7 (#5), Stage 8 (#2, #4), Stage 9 (#3)
- **Affected Scope**: [Lines 11, 49, 54–55, 79, 95–105](../plans/020-unified-documentation-website.md#L49-L105)
- **Problem**:
  1. Step 3 instructs the executor to re-implement the 8-byte CLDR modulo bytecode evaluator from scratch in `PluralPlayground.svelte` and lists mismatched operands (`n, i, v, w` instead of `n, i, v, f` from [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md) and [`runtime/js/src/cldr.ts`](../../runtime/js/src/cldr.ts)).
  2. Step 3 proposes a custom DOM event bus in `LanguageTabs.svelte` to mutate markdown code blocks across `/docs/` pages, duplicating Starlight's built-in `<Tabs syncKey="verba_lang_pref">` component.
- **Actionable Fix**:
  1. Add `"@verba/runtime": "file:../runtime/js"` to `website/package.json` and import `parseOperands`, `decodeInstruction`, and `matchInstruction` (or `evaluateCategory`) directly from `@verba/runtime` in `PluralPlayground.svelte`. Provide the complete Svelte 5 component code in Step 3 with preset 8-byte rule fixtures for showcase locales (`en`, `pl`, `ru`, `ar`).
  2. Scope `LanguageTabs.svelte` to the marketing landing page (`src/pages/index.astro`) reading/writing `localStorage` (`starlight-synced-tabs__verba_lang_pref`), and instruct `/docs/*.mdx` pages to use Starlight's native `<Tabs syncKey="verba_lang_pref">` and `<TabItem>` from `@astrojs/starlight/components`. Provide the complete `LanguageTabs.svelte` code in Step 3.

#### B-3. Provide Concrete `website/tests/smoke.test.mjs` Implementation Indifferent to Unbuilt Plans (021–024)

- **Source Findings**: Stage 5 (#3, #4), Stage 6 (#3), Stage 7 (#2, #6), Stage 8 (#3), Stage 9 (#2)
- **Affected Scope**: [Lines 30, 40, 64, 127–129](../plans/020-unified-documentation-website.md#L30-L129)
- **Problem**: `runtime/kotlin/` and the new `examples/` (`python-fastapi`, `rust-cli`, `js-fastify`, `migration-*`, `android-app`) are created in Plans 021–024 and do not exist when Plan 020 runs. Furthermore, Step 6 does not provide the code for `website/tests/smoke.test.mjs`, leaving the executor to guess how to validate symbols across 6 languages.
- **Actionable Fix**:
  1. Embed the complete, CWD-independent `website/tests/smoke.test.mjs` script (using `import.meta.dirname`, `node:test`, and `node:assert/strict`) in Step 6.
  2. Have `smoke.test.mjs` verify:
     - Built HTML routes exist (`dist/index.html`, `dist/docs/index.html`, and guide subroutes).
     - Existing runtime entry files (`runtime/go`, `runtime/core/include/verba.h`, `runtime/js/src/index.ts`, `runtime/python/verba/__init__.py`, `runtime/rust/src/lib.rs`) contain the canonical exported API names referenced in `/docs/`.
     - Optional directories from Plans 021–024 (`runtime/kotlin`, `examples/python-fastapi`, etc.) are checked only if `fs.existsSync` is true on disk, preventing cross-plan CI deadlocks.

---

### 🟡 Major Findings

#### M-1. Specify Dark/Light Theme Synchronization Contract & Exact SVG/CSS Contents in Step 1

- **Source Findings**: Stage 5 (#6), Stage 7 (#3), Stage 8 (#5), Stage 9 (#5)
- **Affected Scope**: [Lines 19, 52–53, 56, 81–84, 108–110](../plans/020-unified-documentation-website.md#L52-L110)
- **Problem**: [`DESIGN.md`](../../DESIGN.md) provides raw SVG XML only for `logo-mark.svg` (describing `logo.svg` and `favicon.svg` in prose) and shows a single `:root` block for Starlight CSS overrides. Starlight uses `:root` (dark default) and `:root[data-theme='light']` with `localStorage.getItem('starlight-theme')`. Without matching `[data-theme='light']` / `[data-theme='dark']` selectors in `tokens.css` and `starlight-theme` state sync in `LandingLayout.astro`, switching between `/` and `/docs/` will invert or desynchronize themes.
- **Actionable Fix**:
  Provide the exact SVG XML for `logo.svg`, `logo-mark.svg`, and `favicon.svg` and the exact CSS for `open-props.css`, `tokens.css` (defining `:root, :root[data-theme='dark']` and `:root[data-theme='light']`), and `starlight.css` in Step 1, and wire `LandingLayout.astro`'s theme toggle to Starlight's `starlight-theme` `localStorage` key and `document.documentElement.dataset.theme`.

#### M-2. Fix GitHub Actions Workflow Syntax and Prevent Markdown Linter / Prettier Collisions

- **Source Findings**: Stage 7 (#4), Stage 8 (#3), Stage 9 (#4)
- **Affected Scope**: [Lines 65, 118–124, 130–138](../plans/020-unified-documentation-website.md#L65-L138)
- **Problem**:
  1. Line 131 implies adding a job-level path trigger inside `.github/workflows/ci.yml`, which is invalid GitHub Actions syntax (`paths:` is only valid at the top-level `on:` trigger).
  2. Root `npm run lint:md` (`markdownlint-cli2 '**/*.md'`) and `npm run format:md` (`prettier --write '**/*.md'`) will scan `website/node_modules/**` and `website/dist/**` or fail with `MD041/first-line-heading` if `.md` files with YAML frontmatter are added under `website/src/content/docs/`.
- **Actionable Fix**:
  1. Mandate `.mdx` extensions for all Starlight content files in Step 5, and update `.markdownlint-cli2.jsonc` / `.prettierignore` to ignore `website/node_modules/**` and `website/dist/**`.
  2. Provide the exact `docs-build` job YAML for `.github/workflows/ci.yml` in Step 6 without invalid job-level `paths:` filters.

#### M-3. Enumerate Exact `.mdx` Guide Paths, Adapt Existing `docs/` Content, and Cite Benchmark Metrics

- **Source Findings**: Stage 5 (#5), Stage 6 (#4), Stage 8 (#6), Stage 9 (#6)
- **Affected Scope**: [Lines 114, 116–124](../plans/020-unified-documentation-website.md#L114-L124)
- **Problem**:
  1. Step 4 (Line 114) requires a micro-benchmark showcase without citing [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md) (`10.89 ns/op` Go, `11.69 ns/op` C, `16.48 ns/op` Rust, `660.85 ns/op` & `4,115 B` gzipped JS/TS, `2,078 ns/op` Python).
  2. Step 5 lists directory names without exact `.mdx` filenames and does not note that content should be adapted from [`docs/guides/getting_started.md`](../guides/getting_started.md) and [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md).
- **Actionable Fix**:
  Cite [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md) in Step 4 and enumerate the exact `.mdx` file paths in Step 5 (`docs/getting-started/installation.mdx`, `docs/getting-started/quickstart.mdx`, `docs/runtimes/{go,c,js,python,rust,kotlin}.mdx`, `docs/migrations/gnu-gettext.mdx`, `docs/specs/smo-format.mdx`, `docs/specs/cldr-bytecode.mdx`), noting they adapt existing material from `docs/guides/` and `docs/specs/`.

---

### 🟢 Nits

#### N-1. Clarify Direct Reference to Root `DESIGN.md` (No `website/DESIGN.md` Symlink)

- **Source Findings**: Stage 6 (#5), Stage 7 (#7), Stage 8 (#6)
- **Affected Scope**: [Line 59](../plans/020-unified-documentation-website.md#L59)
- **Actionable Fix**: Note in Scope (Line 59) that `website/src/content/docs/docs/design.mdx` adapts root `DESIGN.md` directly without creating a `website/DESIGN.md` symlink.

#### N-2. Include `npm run format:md` Verification Command and `## Done criteria` Checklist

- **Source Findings**: Stage 7 (#6), Stage 9 (#7)
- **Affected Scope**: [Lines 36–42, 134–138](../plans/020-unified-documentation-website.md#L36-L138)
- **Actionable Fix**: Add `npm run format:md` to the Commands table and Step 7, use `node --test website/tests/smoke.test.mjs`, and append a standard `## Done criteria` section at the end of the plan.

---

## Cross-Stage Traceability Matrix

| Consolidated ID | Severity   | Summary                                                                          | Stage 5 (Zoom Out) | Stage 6 (Comprehension) | Stage 7 (Critic) | Stage 8 (Int. Zoom Out) | Stage 9 (Impl. Readiness) |
| :-------------- | :--------- | :------------------------------------------------------------------------------- | :----------------- | :---------------------- | :--------------- | :---------------------- | :------------------------ |
| **B-1**         | 🔴 Blocker | `/` vs `/docs/` route collision (`src/content/docs/docs/`) & `content.config.ts` | —                  | Finding #1              | Finding #1       | Finding #1              | Finding #1                |
| **B-2**         | 🔴 Blocker | Reuse `@verba/runtime` in `PluralPlayground` & Starlight `<Tabs syncKey>`        | Findings #1, #2    | Finding #2              | Finding #5       | Findings #2, #4         | Finding #3                |
| **B-3**         | 🔴 Blocker | Concrete `smoke.test.mjs` code & optional check for unbuilt Plans 021–024        | Findings #3, #4    | Finding #3              | Findings #2, #6  | Finding #3              | Finding #2                |
| **M-1**         | 🟡 Major   | Theme selector contract (`starlight-theme`) & exact SVG/CSS code blocks          | Finding #6         | —                       | Finding #3       | Finding #5              | Finding #5                |
| **M-2**         | 🟡 Major   | Valid GitHub Actions `docs-build` YAML & markdownlint/prettier ignore            | —                  | —                       | Finding #4       | Finding #3              | Finding #4                |
| **M-3**         | 🟡 Major   | Explicit `.mdx` filenames, adapt `docs/guides/*`, cite benchmark spec            | Finding #5         | Finding #4              | —                | Finding #6              | Finding #6                |
| **N-1**         | 🟢 Nit     | Clarify direct reference to root `DESIGN.md` without symlink                     | —                  | Finding #5              | Finding #7       | Finding #6              | —                         |
| **N-2**         | 🟢 Nit     | Add `npm run format:md`, `node --test`, and `## Done criteria` section           | —                  | —                       | Finding #6       | —                       | Finding #7                |
