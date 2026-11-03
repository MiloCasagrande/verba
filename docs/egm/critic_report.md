# Goldfish Critic Review Report

**Target:** [`docs/plans/020-unified-documentation-website.md`](../plans/020-unified-documentation-website.md#L1-L74) (`Lines 1–74`, FeatureRange)
**References Audited:** [`docs/designs/website_ecosystem_and_gettext_migration.md`](../designs/website_ecosystem_and_gettext_migration.md), [`DESIGN.md`](../../DESIGN.md), [`AGENTS.md`](../../AGENTS.md), [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md)

## Reviewer Status

| Reviewer         | Status    |
| ---------------- | --------- |
| `egm-design`     | completed |
| `egm-structural` | completed |
| `egm-style`      | completed |

## Severity Summary

- 🔴 **Blockers:** 1
- 🟡 **Major:** 3
- 🟢 **Nits:** 3

---

## Prioritized Findings (Blockers -> Major -> Nits)

### 1. Starlight Root Route Collision Between `src/pages/index.astro` and `src/content/docs/index.mdx` - Severity: 🔴 Blocker

- **Reviewer Lens:** `egm-design`
- **Affected Scope:** [Lines 7, 21, 50, 57–63](../plans/020-unified-documentation-website.md#L50-L63)
- **Discrepancy Description:**
  Line 50 states that `website/astro.config.mjs` mounts Starlight under `/docs/`, while Lines 57–58 place the marketing landing page at `website/src/pages/index.astro` (`/`) and the documentation index at `website/src/content/docs/index.mdx`. In `@astrojs/starlight`, there is no plugin-level `base` option (setting Astro's global `base: '/docs'` moves the entire site, including `src/pages/index.astro`, under `/docs/`). Starlight derives routes directly from file paths relative to `src/content/docs/`. Placing `index.mdx` directly in `src/content/docs/index.mdx` without a `docs/` directory prefix or `slug: docs` frontmatter causes Starlight to register `/` as a documentation route, colliding with `src/pages/index.astro` and failing to serve `/docs/`.
- **Rationale & Recommendation:**
  Update **Scope** ([Lines 58–63](../plans/020-unified-documentation-website.md#L58-L63)) and **Architecture** ([Line 7](../plans/020-unified-documentation-website.md#L7)) to nest Starlight content under `website/src/content/docs/docs/` (i.e., `website/src/content/docs/docs/index.mdx`, `website/src/content/docs/docs/design.mdx`, `website/src/content/docs/docs/getting-started/`, etc.) or explicitly mandate `slug: docs/...` frontmatter so Starlight generates routes strictly under `/docs/*` while `src/pages/index.astro` cleanly owns `/`.

---

### 2. Unspecified Cross-Plan Ordering for Smoke Test Symbol Verification - Severity: 🟡 Major

- **Reviewer Lens:** `egm-structural`, `egm-design`
- **Affected Scope:** [Lines 7, 30, 61–62, 64](../plans/020-unified-documentation-website.md#L30-L64)
- **Discrepancy Description:**
  Line 30 declares `Depends on: docs/designs/website_ecosystem_and_gettext_migration.md, DESIGN.md`. However, Lines 61–62 include documentation guides for the Kotlin runtime (`runtime/kotlin`, introduced in Plan 024) and GNU Gettext migrations (`examples/migration-*`, introduced in Plan 022), and Line 7 / Line 64 state that `website/tests/smoke.test.mjs` statically validates markdown code snippets against reference implementations in `examples/` (Plans 021 & 022) and `runtime/`. Because [`website_ecosystem_and_gettext_migration.md` Section 6](../designs/website_ecosystem_and_gettext_migration.md#L480-L500) defines Plans 020–024 across parallel workstreams, running `smoke.test.mjs` before Plans 021, 022, and 024 merge will fail if those directories do not yet exist.
- **Rationale & Recommendation:**
  Either:
  1. Add existing runtime plans and Plans 021, 022, and 024 to `Depends on` ([Line 30](../plans/020-unified-documentation-website.md#L30)), **or**
  2. Specify in [Line 64](../plans/020-unified-documentation-website.md#L64) that `website/tests/smoke.test.mjs` strictly validates against existing `runtime/` directories and gracefully skips or gates symbol checks for target directories (`examples/*`, `runtime/kotlin`) that have not yet been scaffolded on the current branch.

---

### 3. Dark/Light Theme Selector Contract Missing for Starlight & Landing Page Synchronization - Severity: 🟡 Major

- **Reviewer Lens:** `egm-design`
- **Affected Scope:** [Lines 19, 53, 56](../plans/020-unified-documentation-website.md#L19-L56)
- **Discrepancy Description:**
  Line 19 and Line 53 require `tokens.css` and `starlight.css` to bind [`DESIGN.md`](../../DESIGN.md#L61-L87) tokens to Starlight variables (`--sl-color-*`), and Line 56 introduces a custom `LandingLayout.astro` for `/`. However, [`DESIGN.md` Section 6](../../DESIGN.md#L133-L146) only shows a single `:root` block. Starlight manages themes using `:root` (dark by default) and `:root[data-theme='light']` persisted in `localStorage` (`starlight-theme`). Without explicitly specifying the `[data-theme='light']` / `[data-theme='dark']` selector contract and shared `starlight-theme` storage key across `tokens.css`, `starlight.css`, and `LandingLayout.astro`, switching themes between `/` and `/docs/` will desynchronize or render inverted contrast tokens.
- **Rationale & Recommendation:**
  Update [Line 19](../plans/020-unified-documentation-website.md#L19) and [Line 53](../plans/020-unified-documentation-website.md#L53) to specify that `tokens.css` defines light and dark semantic mappings scoped to `:root[data-theme='light']` and `:root[data-theme='dark']` (with `@media (prefers-color-scheme)` fallback), and that `LandingLayout.astro` ([Line 56](../plans/020-unified-documentation-website.md#L56)) shares Starlight's `data-theme` attribute and `starlight-theme` `localStorage` key.

---

### 4. CI Path Filter Allows Silent Documentation Drift When `runtime/` or `examples/` Change - Severity: 🟡 Major

- **Reviewer Lens:** `egm-design`
- **Affected Scope:** [Lines 7, 64–65](../plans/020-unified-documentation-website.md#L64-L65)
- **Discrepancy Description:**
  Line 64 states that `website/tests/smoke.test.mjs` statically validates markdown code snippet symbols against `runtime/` and `examples/`. However, Line 65 restricts the `.github/workflows/ci.yml` trigger strictly to pull requests touching `website/**` or `DESIGN.md`. If a PR modifies an exported function or struct in `runtime/**` or `examples/**` without touching `website/**`, the smoke test will not run on that PR, allowing breaking symbol changes to merge undetected.
- **Rationale & Recommendation:**
  Expand the CI trigger path list in [Line 65](../plans/020-unified-documentation-website.md#L65) to include `runtime/**` and `examples/**` alongside `website/**` and `DESIGN.md`.

---

### 5. `PluralPlayground.svelte` Scope Should Reference Canonical `data_model_and_format.md` Bytecode Spec - Severity: 🟢 Nit

- **Reviewer Lens:** `egm-structural`, `egm-design`
- **Affected Scope:** [Lines 11, 55, 63](../plans/020-unified-documentation-website.md#L11-L63)
- **Discrepancy Description:**
  Line 11 (`**Spec:**`) lists `website_ecosystem_and_gettext_migration.md`, `DESIGN.md`, and `AGENTS.md`, omitting [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md) even though `AGENTS.md` Section 4 requires referencing it for binary structures and Lines 55 and 63 directly implement and document the `sMO` format and CLDR modulo bytecode. (Notably, `data_model_and_format.md` Section 2.1 defines operands `n, i, v, f` and all 6 categories `zero, one, two, few, many, other`, whereas the downstream step on Line 104 mentions `n, i, v, w` and only 4 categories).
- **Rationale & Recommendation:**
  Add [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md) to `**Spec:**` on [Line 11](../plans/020-unified-documentation-website.md#L11) and reference it in [Line 55](../plans/020-unified-documentation-website.md#L55) (and align Line 104 to operands `n, i, v, f` and categories `zero, one, two, few, many, other`).

---

### 6. `Commands you will need` Table Inconsistency with Node.js Test Runner & Working Directory - Severity: 🟢 Nit

- **Reviewer Lens:** `egm-style`
- **Affected Scope:** [Lines 9, 38–40](../plans/020-unified-documentation-website.md#L38-L40)
- **Discrepancy Description:**
  Line 9 lists `Node.js test runner` (`node --test`) in the Tech Stack, while Line 40 invokes `node website/tests/smoke.test.mjs` from the repository root (whereas Line 38 uses `cd website && npm install` and Line 39 uses `npm run build --prefix website`). If `smoke.test.mjs` uses `node:test` and resolves `dist/index.html` relative to `process.cwd()`, running it from the repository root vs. `website/` will fail unless path resolution uses `import.meta.dirname`.
- **Rationale & Recommendation:**
  Update [Line 40](../plans/020-unified-documentation-website.md#L40) to `node --test website/tests/smoke.test.mjs` (or `npm test --prefix website`) and note in [Line 64](../plans/020-unified-documentation-website.md#L64) that `smoke.test.mjs` resolves paths via `import.meta.dirname` so it is CWD-independent.

---

### 7. Minor Directory Tree Divergence on `website/DESIGN.md` - Severity: 🟢 Nit

- **Reviewer Lens:** `egm-structural`
- **Affected Scope:** [Lines 49–65](../plans/020-unified-documentation-website.md#L49-L65)
- **Discrepancy Description:**
  [`docs/designs/website_ecosystem_and_gettext_migration.md` Section 4.2.1 (Line 168)](../designs/website_ecosystem_and_gettext_migration.md#L168) includes `website/DESIGN.md` ("Symlink or reference to root DESIGN.md") in the `website/` directory layout, whereas Plan 020's **In scope** list (Lines 49–65) omits `website/DESIGN.md` in favor of `website/src/content/docs/design.mdx` referencing root `../../DESIGN.md`.
- **Rationale & Recommendation:**
  Explicitly note in **Scope** ([Line 59](../plans/020-unified-documentation-website.md#L59)) that root `DESIGN.md` is referenced directly without duplicating or symlinking `website/DESIGN.md`, keeping a single file on disk.
