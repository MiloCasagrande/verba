# Comprehension Report — Plan 020: Unified Astro & Svelte Documentation Website (`website/`)

**Target Document**: [`docs/plans/020-unified-documentation-website.md`](../plans/020-unified-documentation-website.md)
**FeatureRange**: `1..74`
**DetailedRange**: `75..138`

## Paraphrase of Feature Specification

This plan proposes building the official public web presence and documentation portal for Verba inside a self-contained `website/` directory, keeping the repository root `package.json` exclusively for markdown linting and formatting tools. The application uses a single Astro 7.4+ setup that serves a custom marketing homepage at `/` and mounts an `@astrojs/starlight` documentation portal under `/docs/` (covering getting started, Go/C/JS/Python/Rust/Kotlin runtimes, GNU Gettext migrations, design tokens, and binary/bytecode specs). Visual styling is unified via Open Props 1.7+ and semantic CSS tokens defined in `DESIGN.md`, while client-side interactivity is provided by two Svelte 5 components: `LanguageTabs.svelte` (for syncing multi-language code snippet tabs via `localStorage`) and `PluralPlayground.svelte` (for visualizing 8-byte CLDR modulo plural evaluation). Rather than polluting reference code in `examples/` with transclusion region tags, documentation code snippets are written directly in markdown and validated in CI by a static Node.js smoke test (`website/tests/smoke.test.mjs`).

## Paraphrase of Implementation Plan

The implementation proceeds in seven sequential steps starting with scaffolding `website/package.json`, `website/tsconfig.json`, SVG brand assets (`logo.svg`, `logo-mark.svg`, `favicon.svg`), and three CSS files (`open-props.css`, `tokens.css`, `starlight.css`) that map Open Props variables to Verba semantic tokens and Starlight overrides. Step 2 configures `website/astro.config.mjs` to register Svelte and Starlight (mounted at `/docs/` with four sidebar categories) while routing `src/pages/index.astro` to `/`. Step 3 builds the `LanguageTabs.svelte` and `PluralPlayground.svelte` components in Svelte 5, and Step 4 builds `LandingLayout.astro` and the `/` marketing page featuring hero install commands, architectural cards, and benchmark comparisons. Step 5 authors the MDX documentation pages across `index.mdx`, `design.mdx`, `getting-started/`, `runtimes/`, `migrations/`, and `specs/`, followed by Step 6 and Step 7 which add `website/tests/smoke.test.mjs` and a `docs-build` job in `.github/workflows/ci.yml` to verify built HTML output, snippet symbols, and markdown lint health.

---

## Comprehension Findings

### 1. Ambiguous Mechanism: How `@astrojs/starlight` Coexists with a Custom `/` Page and Mounts Exclusively Under `/docs/`

- **Severity**: Major
- **Affected Scope**: [020-unified-documentation-website.md](../plans/020-unified-documentation-website.md#L88-L93) (Step 2: Astro & Starlight Configuration) and [website_ecosystem_and_gettext_migration.md](../designs/website_ecosystem_and_gettext_migration.md#L208)
- **Discrepancy Description & Rationale**: Step 2 states: _"Register `@astrojs/starlight()` mounted at `/docs/`"_ and _"Verify `src/pages/index.astro` resolves at `/` and Starlight handles `/docs/*`"_. However, in Astro/Starlight, `@astrojs/starlight` does not have a plugin-scoped `mount` or `base` option of its own (Astro's `base: '/docs'` would move the entire Astro site, including `src/pages/index.astro`, under `/docs/`). Instead, routing Starlight strictly under `/docs/*` while keeping `src/pages/index.astro` at `/` works by placing Starlight content inside `src/content/docs/docs/...` (or using Starlight's slug routing / disabling `index.mdx` at root). Furthermore, Step 5 ([line 118](../plans/020-unified-documentation-website.md#L118)) places the docs index at `website/src/content/docs/index.mdx`, which in standard Starlight resolves to `/` and collides with `website/src/pages/index.astro` unless configured otherwise. A naive implementer will not know the exact Astro/Starlight configuration mechanism intended to achieve the `/` vs `/docs/*` split without route collision.

### 2. Undefined Specification Detail: `PluralPlayground.svelte` 8-Byte CLDR Modulo Bytecode Algorithm & Locale Rule Table

- **Severity**: Major
- **Affected Scope**: [020-unified-documentation-website.md](../plans/020-unified-documentation-website.md#L101-L104) (Step 3: Interactive Svelte 5 Components)
- **Discrepancy Description & Rationale**: Step 3 instructs the implementer to: _"Implement the 8-byte CLDR modulo bytecode algorithm (`[Type, Operand, Modulus, Min, Max]`) in client-side TypeScript"_ and _"Display computed category (`one`, `few`, `many`, `other`) and operand flags (`n`, `i`, `v`, `w`) in real time."_ Neither `020-unified-documentation-website.md` nor `docs/designs/website_ecosystem_and_gettext_migration.md` links to [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md) where the exact numeric opcodes for `Type`, `Operand`, boolean conjunctions (AND/OR), and byte layouts of the 8-byte instruction are defined, nor does the plan specify which sample locales and pre-compiled bytecode rules `PluralPlayground.svelte` should include in its locale selector.

### 3. Vague Mechanism: Static Symbol Validation in `website/tests/smoke.test.mjs`

- **Severity**: Major
- **Affected Scope**: [020-unified-documentation-website.md](../plans/020-unified-documentation-website.md#L127-L129) (Step 6: Automated Smoke Tests & CI Integration)
- **Discrepancy Description & Rationale**: Step 6 states that `website/tests/smoke.test.mjs` _"Scans markdown code blocks and validates that referenced symbols match exported APIs in `runtime/` and `examples/`."_ As a fresh reader, it is unclear how a lightweight Node.js `.mjs` script is expected to validate exported symbols across six different programming languages (Go, C99, Python, JS/TS, Rust, and Kotlin) in `runtime/` and `examples/`—and notably, `runtime/kotlin/` and the new `examples/` directories are planned in separate parallel plans (Plans 021–024) that may not exist yet when Plan 020 runs. The plan should specify the exact validation heuristic (e.g., regex/substring matching against a known symbol allowlist or specific files, and how missing future runtimes/examples are handled).

### 4. Unstated Details: Exact File Names in Subdirectories and Source of Benchmark Stats

- **Severity**: Nit
- **Affected Scope**: [020-unified-documentation-website.md](../plans/020-unified-documentation-website.md#L92) (Step 2), [line 114](../plans/020-unified-documentation-website.md#L114) (Step 4), and [lines 120-123](../plans/020-unified-documentation-website.md#L120-L123) (Step 5)
- **Discrepancy Description & Rationale**:
  1. Step 5 lists directory names (`getting-started/`, `runtimes/`, `migrations/`, `specs/`) and lists topics for each, but does not specify the exact `.md`/`.mdx` filenames to create in each subdirectory or whether sidebar categories in `astro.config.mjs` (Step 2) should use Starlight's `autogenerate: { directory: '...' }` or explicit file slugs.
  2. Step 4 ([line 114](../plans/020-unified-documentation-website.md#L114)) requires a _"Micro-benchmark performance showcase comparing `sMO` lookups against traditional gettext and JSON i18n runtimes"_, but does not state the reference benchmark numbers to display or link to an existing benchmark document in `docs/`.

### 5. Minor Inconsistency: `website/DESIGN.md` Symlink vs. Direct Relative Link

- **Severity**: Nit
- **Affected Scope**: [020-unified-documentation-website.md](../plans/020-unified-documentation-website.md#L47-L66) (Scope) vs. [website_ecosystem_and_gettext_migration.md](../designs/website_ecosystem_and_gettext_migration.md#L168) (Section 4.2.1)
- **Discrepancy Description & Rationale**: The design spec's directory tree in Section 4.2.1 includes `website/DESIGN.md` (_"Symlink or reference to root DESIGN.md"_), whereas `020-unified-documentation-website.md` omits `website/DESIGN.md` and instead authors `website/src/content/docs/design.mdx` directly from root `DESIGN.md`. Clarifying that no `website/DESIGN.md` symlink is needed avoids confusion when comparing the plan against the spec tree.
