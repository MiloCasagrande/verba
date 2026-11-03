# Stage 8 — Intermediate Zoom Out Review Report

- **Target Document**: [`docs/plans/020-unified-documentation-website.md`](../plans/020-unified-documentation-website.md) (Lines 1–138)
- **Prior Reports Audited**: [`docs/egm/zoom_out_report.md`](zoom_out_report.md), [`docs/egm/comprehension_report.md`](comprehension_report.md), [`docs/egm/critic_report.md`](critic_report.md)
- **Reviewer**: Skeptical Architect (Zoom Out Goldfish)
- **Standard**: `zoom-out-standard`

---

## High-Altitude Synthesis of Stage 5, 6, and 7 Findings

Evaluating the Stage 6 (Comprehension) and Stage 7 (Critic) findings alongside the Stage 5 Initial Zoom Out reveals that several ambiguities flagged downstream are direct symptoms of reinventing existing components rather than reusing `@verba/runtime` and `@astrojs/starlight` built-ins. Below are the consolidated architectural rulings to resolve all open findings with minimal code and zero over-engineering.

---

## Consolidated Architectural Findings & Simplification Guardrails

### 1. Resolve Starlight `/docs/` Routing via Subdirectory Convention (`src/content/docs/docs/`), Not Frontmatter Per File

- **Severity**: Blocker
- **Affected Scope**: [Architecture (Line 7)](../plans/020-unified-documentation-website.md#L7), [Scope (Lines 50, 58–63)](../plans/020-unified-documentation-website.md#L50-L63), [Step 2 (Lines 88–93)](../plans/020-unified-documentation-website.md#L88-L93), and [Step 5 (Lines 118–123)](../plans/020-unified-documentation-website.md#L118-L123)
- **Simplicity Rationale**:
  Both Stage 6 (#1) and Stage 7 (#1, Blocker) identified that `@astrojs/starlight` has no plugin-level `base` option and that placing `index.mdx` at `website/src/content/docs/index.mdx` collides with `website/src/pages/index.astro` at `/`.
  Between the two remedies proposed in Stage 7—(a) nesting content under `website/src/content/docs/docs/...` or (b) adding manual `slug: docs/...` frontmatter to every MDX file—**always choose the filesystem convention (`website/src/content/docs/docs/`)**. Requiring manual `slug:` frontmatter in every MDX file is error-prone boilerplate that breaks Starlight's `autogenerate: { directory: 'docs/...' }` sidebar config. Nesting under `src/content/docs/docs/` solves routing and sidebar autogeneration with zero configuration overhead.

### 2. Eliminate Custom Bytecode Re-Implementation in `PluralPlayground.svelte` by Importing `@verba/runtime`

- **Severity**: Major
- **Affected Scope**: [Scope (Lines 49, 55)](../plans/020-unified-documentation-website.md#L49-L55) and [Step 3 (`PluralPlayground.svelte`, Lines 101–104)](../plans/020-unified-documentation-website.md#L101-L104)
- **Simplicity Rationale**:
  Stage 6 (#2) and Stage 7 (#5) flagged that Step 3 fails to specify the exact 8-byte CLDR opcodes and lists incorrect operand names (`n, i, v, w` instead of `n, i, v, f` from [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md)).
  However, as flagged in Stage 5 (#1), `PluralPlayground.svelte` should **not** re-implement the 8-byte CLDR modulo bytecode interpreter at all. [`runtime/js/src/cldr.ts`](../../runtime/js/src/cldr.ts#L1-L318) (exported via [`runtime/js/src/index.ts`](../../runtime/js/src/index.ts#L14-L23)) already implements `parseOperands`, `decodeInstruction`, `matchInstruction`, `evaluateCategory`, `Category`, and `Operand` (`N, I, V, F`).
  By adding `"@verba/runtime": "file:../runtime/js"` to `website/package.json` and importing `parseOperands` and `evaluateCategory` directly into `PluralPlayground.svelte` (alongside 3–4 static `Uint8Array` sample locale rules such as English, Polish, Arabic, and Russian), we:
  1. Delete ~150 lines of duplicate client-side parser/evaluator code,
  2. Automatically resolve the Stage 6 and Stage 7 spec/operand discrepancies, and
  3. Dogfood the actual JavaScript runtime in the website.

### 3. Keep `smoke.test.mjs` Simple, Deterministic, and Independent of Unbuilt Plans (021–024)

- **Severity**: Major
- **Affected Scope**: [Status (Line 30)](../plans/020-unified-documentation-website.md#L30), [Commands (Line 40)](../plans/020-unified-documentation-website.md#L40), [Scope (Lines 64–65)](../plans/020-unified-documentation-website.md#L64-L65), and [Step 6 (Lines 127–132)](../plans/020-unified-documentation-website.md#L127-L132)
- **Simplicity Rationale**:
  Stage 5 (#3, #4), Stage 6 (#3), and Stage 7 (#2, #4, #6) all converged on `website/tests/smoke.test.mjs`. To prevent over-engineering and cross-plan deadlocks:
  1. **No Multi-Language AST Parsers**: Do not build an AST parser for 6 languages in `smoke.test.mjs`. Constrain `smoke.test.mjs` (run via `node --test website/tests/smoke.test.mjs` using `import.meta.dirname` resolution) to:
     - Verifying `website/dist/index.html` and `website/dist/docs/index.html` (plus expected guide routes) exist and are non-empty.
     - Checking a small, explicit map of canonical API identifiers (e.g., `VerbaRuntime`, `Catalog`, `verba_lookup`, `VerbaCatalog`) against existing source files in `runtime/{go,core,js,python,rust}` using simple string/regex inclusion.
  2. **Graceful Optional Check for Plans 021–024**: Do **not** block Plan 020 on Plans 021, 022, and 024. Instead, specify that `smoke.test.mjs` checks `runtime/kotlin` and `examples/*` only if those directories exist on disk (`fs.existsSync`), skipping them cleanly prior to Plans 021–024 landing.
  3. **CI Trigger Scope**: As Stage 7 (#4) noted, include `runtime/**` and `examples/**` alongside `website/**` and `DESIGN.md` in `.github/workflows/ci.yml` triggers so runtime API renames are caught by the docs smoke test.

### 4. Use Native Starlight `<Tabs syncKey="verba_lang_pref">` in `/docs/` MDX Pages

- **Severity**: Major
- **Affected Scope**: [Scope (Line 54)](../plans/020-unified-documentation-website.md#L54) and [Step 3 (`LanguageTabs.svelte`, Lines 97–100)](../plans/020-unified-documentation-website.md#L97-L100)
- **Simplicity Rationale**:
  Reiterating Stage 5 (#2): `@astrojs/starlight/components` already provides `<Tabs syncKey="verba_lang_pref">` and `<TabItem>` out of the box for `.mdx` documentation pages. Do not build a custom DOM event bus to mutate markdown code fences across `/docs/`. Scope `LanguageTabs.svelte` strictly to the standalone marketing landing page (`src/pages/index.astro`), reading/writing `localStorage` (`starlight-synced-tabs__verba_lang_pref` or `verba_lang_pref`), while `/docs/` MDX pages use Starlight's built-in `<Tabs syncKey="verba_lang_pref">`.

### 5. Minimal Theme Synchronization & CSS Consolidation

- **Severity**: Major
- **Affected Scope**: [Global Constraints (Line 19)](../plans/020-unified-documentation-website.md#L19), [Scope (Lines 53, 56)](../plans/020-unified-documentation-website.md#L53-L56), [Step 1 (Lines 82–84)](../plans/020-unified-documentation-website.md#L82-L84), and [Step 4 (`LandingLayout.astro`, Line 109)](../plans/020-unified-documentation-website.md#L109)
- **Simplicity Rationale**:
  Stage 7 (#3) pointed out that `LandingLayout.astro` and Starlight must share the same theme selector contract (`:root[data-theme='light']` / `:root[data-theme='dark']` and `localStorage.getItem('starlight-theme')`) so navigating between `/` and `/docs/` does not invert or desynchronize light/dark mode.
  To keep this minimal:
  - Have `LandingLayout.astro` read/write Starlight's standard `starlight-theme` key and set `document.documentElement.dataset.theme`.
  - Define light and dark token values in `tokens.css` under `:root` (dark default) and `:root[data-theme='light']` matching [`DESIGN.md`](../../DESIGN.md#L61-L87).

### 6. Adapt Existing `docs/guides/` and `docs/specs/` Content Instead of Authoring from Scratch

- **Severity**: Nit
- **Affected Scope**: [Step 4 (Line 114)](../plans/020-unified-documentation-website.md#L114) and [Step 5 (Lines 118–123)](../plans/020-unified-documentation-website.md#L118-L123)
- **Simplicity Rationale**:
  Combining Stage 5 (#5), Stage 6 (#4, #5), and Stage 7 (#7):
  - Step 5 should explicitly state that `/docs/` pages adapt content from [`docs/guides/getting_started.md`](../guides/getting_started.md) and [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md), and use Starlight's `autogenerate: { directory: 'docs/...' }` sidebar configuration with explicit target filenames (e.g., `docs/getting-started/installation.mdx`, `docs/getting-started/quickstart.mdx`, `docs/runtimes/{go,c,js,python,rust,kotlin}.mdx`, `docs/migrations/gettext.mdx`, `docs/specs/smo-format.mdx`).
  - Step 4's benchmark showcase should reference existing benchmark figures from [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md) rather than inventing new benchmarks.
  - Note in Scope that root [`DESIGN.md`](../../DESIGN.md) is referenced directly without creating a redundant `website/DESIGN.md` symlink.
