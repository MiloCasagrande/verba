# Stage 5 — Initial Zoom Out Review Report

- **Target Document**: [`docs/plans/020-unified-documentation-website.md`](../plans/020-unified-documentation-website.md) (Lines 1–138)
- **Reviewer**: Skeptical Architect (Zoom Out Goldfish)
- **Standard**: `zoom-out-standard`

---

## Findings

### 1. Reinventing the CLDR Modulo Bytecode Algorithm Instead of Reusing `@verba/runtime`

- **Severity**: Major
- **Affected Scope**: [Step 3: Interactive Svelte 5 Components (`PluralPlayground.svelte`)](../plans/020-unified-documentation-website.md#L101-L104)
- **Simplicity Rationale**:
  Line 103 instructs the implementer to _"Implements the 8-byte CLDR modulo bytecode algorithm (`[Type, Operand, Modulus, Min, Max]`) in client-side TypeScript."_
  However, a complete, battle-tested TypeScript implementation of the CLDR operand parser and 8-byte modulo bytecode evaluator already exists in [`runtime/js/src/cldr.ts`](../../runtime/js/src/cldr.ts#L1-L318) (`parseOperands`, `decodeInstruction`, `matchInstruction`, `evaluateCategory`, `Category`, `Operand`), and is exported from [`runtime/js/src/index.ts`](../../runtime/js/src/index.ts#L14-L23).
  Rewriting this bytecode interpreter inside `website/src/components/PluralPlayground.svelte` violates DRY, risks behavioral divergence between the documentation playground and the actual JavaScript runtime, and misses the opportunity for the website to dogfood `"@verba/runtime": "file:../runtime/js"` directly in `website/package.json`.

### 2. Rebuilding Synchronized Language Tabs Instead of Using Native Starlight `<Tabs syncKey>`

- **Severity**: Major
- **Affected Scope**: [Scope (`LanguageTabs.svelte`)](../plans/020-unified-documentation-website.md#L54) and [Step 3: Interactive Svelte 5 Components (`LanguageTabs.svelte`)](../plans/020-unified-documentation-website.md#L97-L100)
- **Simplicity Rationale**:
  Plan 020 proposes building a custom `LanguageTabs.svelte` component that manually manages `localStorage.getItem("verba_lang_pref")` and dispatches custom DOM events across the page to synchronize code blocks.
  `@astrojs/starlight` already provides built-in `<Tabs syncKey="verba_lang_pref">` and `<TabItem>` components (`@astrojs/starlight/components`) that implement accessible, keyboard-navigable, zero-flicker `localStorage`-synchronized tabs across all `/docs/*.mdx` pages out of the box. Building a custom Svelte tab synchronization bus for `/docs/` duplicates Starlight's core functionality. If `LanguageTabs.svelte` is still desired for the standalone marketing homepage (`/`), the plan should clarify that `/docs/` MDX pages use Starlight's native `<Tabs syncKey>` (or share the same storage key) rather than wiring custom cross-component DOM event listeners across markdown code fences.

### 3. Undeclared Sequencing Dependency on Unbuilt Reference Examples & Kotlin Runtime (Plans 021–024)

- **Severity**: Major
- **Affected Scope**: [Status (`Depends on`)](../plans/020-unified-documentation-website.md#L30), [Step 5: Starlight Documentation Hierarchy](../plans/020-unified-documentation-website.md#L121-L122), and [Step 6: Automated Smoke Tests (`smoke.test.mjs`)](../plans/020-unified-documentation-website.md#L127-L129)
- **Simplicity Rationale**:
  Line 30 states Plan 020 depends only on `docs/designs/website_ecosystem_and_gettext_migration.md` and `DESIGN.md`. However:
  1. Currently, neither `examples/` (beyond `fullstack-ssr`) nor `runtime/kotlin/` exist in the repository (they are scheduled in Plans 021, 022, and 024).
  2. Line 121–122 requires authoring guides for the Kotlin JVM runtime and GNU Gettext migrations (`libverba`).
  3. Line 129 specifies that `website/tests/smoke.test.mjs` _"Scans markdown code blocks and validates that referenced symbols match exported APIs in `runtime/` and `examples/`."_
     If Plan 020 is executed before Plans 021–024 (as its numbering and `Depends on` field imply), `smoke.test.mjs` will either fail trying to verify against non-existent `examples/` and `runtime/kotlin/` directories, or require speculative mock logic. Plan 020 should either scope `smoke.test.mjs` to verify against existing `runtime/{go,core,js,python,rust}` paths (and only check `examples/` / `runtime/kotlin` if present, or defer those checks to Plans 021–024), or explicitly declare its dependency ordering.

### 4. Over-Engineered Cross-Language Symbol Extraction in `smoke.test.mjs`

- **Severity**: Major
- **Affected Scope**: [Step 6: Automated Smoke Tests (`smoke.test.mjs`)](../plans/020-unified-documentation-website.md#L127-L129)
- **Simplicity Rationale**:
  Validating that markdown code blocks across 6 different languages (Go, C99, Python, JS/TS, Rust, Kotlin) "match exported APIs in `runtime/` and `examples/`" inside a single Node.js test script (`website/tests/smoke.test.mjs`) is a classic YAGNI trap if not bounded. Writing multi-language AST/symbol parsers in a Node smoke script is brittle and complex. The plan should constrain `smoke.test.mjs` to simple, deterministic checks: (1) verifying expected HTML output routes exist in `website/dist/`, (2) verifying internal links/assets resolve, and (3) simple substring/regex presence checks against known runtime entry files rather than full symbol table parsing.

### 5. Unmigrated Content Duplication Between `docs/` and `website/src/content/docs/`

- **Severity**: Nit
- **Affected Scope**: [Step 5: Starlight Documentation Hierarchy (`/docs/`)](../plans/020-unified-documentation-website.md#L116-L124)
- **Simplicity Rationale**:
  The repository already contains comprehensive, verified documentation in [`docs/guides/getting_started.md`](../guides/getting_started.md) (738 lines covering Go, JS/TS, Python, C, Rust, HTTP middleware, React, `<verba-text>`, and CI action) and [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md). Step 5 says "Author `getting-started/` guides... Author `runtimes/` guides... Author `specs/` guides" from scratch without mentioning adapting or sourcing from the existing `docs/guides/` and `docs/specs/` markdown files. Explicitly noting that Step 5 adapts content from `docs/guides/` and `docs/specs/` prevents rewriting 1,000+ lines of existing documentation from scratch.

### 6. Unnecessary Three-File CSS Split for Token Overrides

- **Severity**: Nit
- **Affected Scope**: [Step 1: Project Scaffolding & Design Token CSS Layers](../plans/020-unified-documentation-website.md#L82-L84)
- **Simplicity Rationale**:
  Splitting a ~50-line CSS token setup into three separate files (`open-props.css`, `tokens.css`, `starlight.css`) adds unnecessary file indirection when `DESIGN.md` itself shows the entire Starlight + token mapping takes ~30 lines of CSS. While harmless if preferred for organization, a single `website/src/styles/theme.css` (or `tokens.css` + `starlight.css`) is simpler to load and maintain in `astro.config.mjs` and `LandingLayout.astro`.
