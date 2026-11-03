# Plan 020: Unified Astro & Svelte Documentation Website (`website/`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Establish the official public web presence and documentation portal in `website/`, hosting the marketing landing page at `/` and the Starlight documentation portal at `/docs/`, styled with Open Props design tokens and featuring interactive Svelte 5 playgrounds.

**Architecture:** A single Astro 7.4+ web application in `website/` where standard Astro pages (`src/pages/index.astro`) serve the marketing showcase at `/` and `@astrojs/starlight` serves technical guides under `/docs/*`. To keep documentation files flat on disk under `website/src/content/docs/` without colliding with `/` at the root route, `website/src/content.config.ts` uses `docsLoader({ generateId })` to prefix every Starlight entry ID with `docs/`. Global CSS layers bind [Open Props](https://open-props.style/) (1.7+) and design tokens from [`DESIGN.md`](../../DESIGN.md) to both `:root` (dark) and `:root[data-theme='light']` selectors shared between `LandingLayout.astro` and Starlight (`starlight-theme`). Interactive widgets are authored in Svelte 5 (`LanguageTabs.svelte` for the landing page and `PluralPlayground.svelte` importing the CLDR bytecode evaluator directly from `@verba/runtime`), while `/docs/*.mdx` pages use Starlight's native `<Tabs syncKey="verba_lang_pref">` component. Code snippets and built routes are validated in CI via `website/tests/smoke.test.mjs`.

**Tech Stack:** Astro 7.4+, `@astrojs/starlight`, Svelte 5, `@astrojs/svelte`, Open Props 1.7+, `@verba/runtime` (`file:../runtime/js`), TypeScript, CSS custom properties, Node.js test runner (`node:test`).

**Spec:** [`docs/designs/website_ecosystem_and_gettext_migration.md`](../designs/website_ecosystem_and_gettext_migration.md), [`DESIGN.md`](../../DESIGN.md), [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md), [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md), and [`AGENTS.md`](../../AGENTS.md).

---

## Global Constraints

- **Single Web App Root**: All web dependencies and Astro assets MUST live strictly under `website/`. The root `package.json` remains dedicated to dev tools (markdownlint, prettier).
- **Astro 7.4+ & Open Props 1.7+ Floor**: `website/package.json` must configure `astro: ^7.4.0`, `open-props: ^1.7.0`, and `"@verba/runtime": "file:../runtime/js"`.
- **Design Token & Theme Synchronization Contract**: All colors, fluid font scales, and spacing MUST bind to the tokens specified in [`DESIGN.md`](../../DESIGN.md). Both `tokens.css` and `starlight.css` must scope dark and light tokens to `:root, :root[data-theme='dark']` and `:root[data-theme='light']`, and `LandingLayout.astro` must synchronize with Starlight's `starlight-theme` `localStorage` key and `document.documentElement.dataset.theme`.
- **Subpath Route Split via `generateId`**: Documentation files live flat in `website/src/content/docs/*.mdx`, while `website/src/content.config.ts` prefixes all Starlight entry IDs with `docs/` so `src/pages/index.astro` owns `/` and Starlight owns `/docs/*`.
- **Reuse `@verba/runtime` & Starlight Built-Ins**: `PluralPlayground.svelte` MUST import `parseOperands`, `decodeInstruction`, `matchInstruction`, `evaluateCategory`, `Category`, and `Operand` from `@verba/runtime` rather than re-implementing the CLDR bytecode interpreter. Documentation `.mdx` pages under `/docs/` MUST use Starlight's native `<Tabs syncKey="verba_lang_pref">` and `<TabItem>` components.
- **Zero Region Tags in Examples**: Do NOT insert synthetic transclusion markers (`// #region`) into `examples/`. Code blocks in documentation are authored cleanly in `.mdx` files and validated by `website/tests/smoke.test.mjs`.

---

## Status

- **Priority**: P2 (Ecosystem & Docs)
- **Effort**: L (3–4 days)
- **Risk**: LOW
- **Depends on**: `docs/plans/018-integration-samples-and-guides.md`, `docs/designs/website_ecosystem_and_gettext_migration.md`, `DESIGN.md`
- **Category**: website
- **Planned at**: 2026-11-03

## Commands you will need

| Purpose                      | Command                                    | Expected on success                      |
| :--------------------------- | :----------------------------------------- | :--------------------------------------- |
| Build JS runtime             | `npm run build --prefix runtime/js`        | exit 0, `runtime/js/dist/` updated       |
| Install website dependencies | `cd website && npm install`                | exit 0, dependencies resolved            |
| Build website                | `npm run build --prefix website`           | exit 0, static output in `website/dist/` |
| Run smoke tests              | `node --test website/tests/smoke.test.mjs` | all tests pass, exit 0                   |
| Format markdown docs         | `npm run format:md`                        | exit 0                                   |
| Lint markdown docs           | `npm run lint:md`                          | exit 0, 0 issues                         |

---

## Scope

**In scope**:

- `.markdownlint-cli2.jsonc` & `.prettierignore`: Ignore `website/node_modules/**` and `website/dist/**` so root markdown linting and formatting never collide with website build artifacts.
- `website/package.json`: Astro 7.4+, Starlight, Svelte 5, Open Props 1.7+, and local `@verba/runtime` (`file:../runtime/js`).
- `website/astro.config.mjs`: Single Astro configuration registering `@astrojs/starlight` and `@astrojs/svelte` with sidebar categories under `docs/*`.
- `website/src/content.config.ts`: Content Layer configuration using `docsLoader({ generateId })` to route flat `website/src/content/docs/` files to `/docs/*`.
- `website/tsconfig.json`: TypeScript configuration extending `astro/tsconfigs/strict`.
- `website/src/assets/logo.svg`, `logo-mark.svg`, `favicon.svg`: Vector brand assets matching [`DESIGN.md`](../../DESIGN.md).
- `website/src/styles/open-props.css`, `tokens.css`, `starlight.css`: CSS layers binding Open Props to Verba dark/light theme selectors (`[data-theme='dark']` / `[data-theme='light']`) and Starlight overrides.
- `website/src/components/LanguageTabs.svelte`: Landing page multi-language snippet switcher synced with `localStorage` (`starlight-synced-tabs__verba_lang_pref`).
- `website/src/components/PluralPlayground.svelte`: Interactive CLDR 8-byte modulo bytecode playground powered by `@verba/runtime` (`runtime/js/src/cldr.ts`).
- `website/src/layouts/LandingLayout.astro`: Marketing layout for `/` sharing Starlight's `starlight-theme` state.
- `website/src/pages/index.astro`: Marketing landing page (hero, value propositions, empirical benchmark table from [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md), interactive playground).
- `website/src/content/docs/index.mdx`: Documentation portal index (`/docs/`).
- `website/src/content/docs/design.mdx`: Public design token and brand identity reference adapted directly from root [`DESIGN.md`](../../DESIGN.md) (no `website/DESIGN.md` symlink).
- `website/src/content/docs/getting-started/installation.mdx` & `quickstart.mdx`: Installation and CLI workflow guides adapted from [`docs/guides/getting_started.md`](../guides/getting_started.md).
- `website/src/content/docs/runtimes/{go,c,js,python,rust,kotlin}.mdx`: Runtime guides for all six target languages using Starlight `<Tabs syncKey="verba_lang_pref">`.
- `website/src/content/docs/migrations/gnu-gettext.mdx`: GNU Gettext (`libintl`) to Verba (`libverba`) migration guide.
- `website/src/content/docs/specs/smo-format.mdx` & `cldr-bytecode.mdx`: Technical specifications adapted from [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md).
- `website/tests/smoke.test.mjs`: CWD-independent `node:test` suite verifying built HTML routes and validating documented API symbols against `runtime/` (and optionally `runtime/kotlin` and `examples/*` when present).
- `.github/workflows/ci.yml`: `docs-build` job building `@verba/runtime`, building `website/`, and running `smoke.test.mjs`.

**Out of scope**:

- Server-side translation editor / collaborative TMS UI.
- Custom Vite transclusion plugins or multi-language AST parsers in `smoke.test.mjs`.
- Vue 3 integration.

---

## Implementation Steps

### Step 1: Project Scaffolding, Linter Ignore Rules & Design Token CSS Layers

- [ ] Update `.markdownlint-cli2.jsonc` to ignore website build and content artifacts:

  ```jsonc
  {
    "config": {
      "default": true,
      "MD013": false,
      "MD033": false,
      "MD041": true,
      "MD007": true,
    },
    "ignores": [
      "node_modules/**",
      "**/node_modules/**",
      "website/dist/**",
      "website/.astro/**",
    ],
  }
  ```

- [ ] Create or update `.prettierignore` at repository root containing:

  ```text
  node_modules/
  website/node_modules/
  website/dist/
  website/.astro/
  ```

- [ ] Create `website/package.json`:

  ```json
  {
    "name": "verba-website",
    "version": "0.1.0",
    "private": true,
    "type": "module",
    "scripts": {
      "dev": "astro dev",
      "build": "astro build",
      "preview": "astro preview",
      "test": "node --test tests/smoke.test.mjs"
    },
    "dependencies": {
      "@astrojs/starlight": "^0.32.0",
      "@astrojs/svelte": "^7.0.0",
      "@verba/runtime": "file:../runtime/js",
      "astro": "^7.4.0",
      "open-props": "^1.7.0",
      "svelte": "^5.0.0"
    }
  }
  ```

- [ ] Create `website/tsconfig.json`:

  ```json
  {
    "extends": "astro/tsconfigs/strict",
    "include": [".astro/types.d.ts", "**/*"],
    "exclude": ["dist"]
  }
  ```

- [ ] Create `website/src/assets/logo-mark.svg` using the 64x64 vector specification from [`DESIGN.md` Section 2.2](../../DESIGN.md):

  ```xml
  <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none">
    <defs>
      <linearGradient id="verba-indigo" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#4f46e5" />
        <stop offset="100%" stop-color="#3730a3" />
      </linearGradient>
      <linearGradient id="verba-teal" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#2dd4bf" />
        <stop offset="100%" stop-color="#0f766e" />
      </linearGradient>
    </defs>
    <path d="M12 16L32 48L24 48L8 16Z" fill="url(#verba-indigo)" />
    <path d="M52 16L32 48L40 48L56 16Z" fill="url(#verba-teal)" />
    <circle cx="32" cy="20" r="4" fill="#2dd4bf" />
  </svg>
  ```

- [ ] Create `website/src/assets/logo.svg` pairing the 64x64 mark with the "verba" wordmark and "_Words, everywhere_" subtitle:

  ```xml
  <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 240 64" fill="none">
    <defs>
      <linearGradient id="verba-indigo-w" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#4f46e5" />
        <stop offset="100%" stop-color="#3730a3" />
      </linearGradient>
      <linearGradient id="verba-teal-w" x1="0%" y1="0%" x2="100%" y2="100%">
        <stop offset="0%" stop-color="#2dd4bf" />
        <stop offset="100%" stop-color="#0f766e" />
      </linearGradient>
    </defs>
    <path d="M12 16L32 48L24 48L8 16Z" fill="url(#verba-indigo-w)" />
    <path d="M52 16L32 48L40 48L56 16Z" fill="url(#verba-teal-w)" />
    <circle cx="32" cy="20" r="4" fill="#2dd4bf" />
    <text x="68" y="36" font-family="Inter, system-ui, sans-serif" font-size="28" font-weight="600" letter-spacing="-0.02em" fill="currentColor">verba</text>
    <text x="70" y="52" font-family="Inter, system-ui, sans-serif" font-size="11" font-style="italic" fill="#64748b">Words, everywhere</text>
  </svg>
  ```

- [ ] Create `website/src/assets/favicon.svg` with adaptive `@media (prefers-color-scheme: dark)` styling:

  ```xml
  <svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 64 64" fill="none">
    <style>
      .facet-left { fill: #3730a3; }
      .facet-right { fill: #0f766e; }
      .apex { fill: #0f766e; }
      @media (prefers-color-scheme: dark) {
        .facet-left { fill: #818cf8; }
        .facet-right { fill: #2dd4bf; }
        .apex { fill: #2dd4bf; }
      }
    </style>
    <path class="facet-left" d="M12 16L32 48L24 48L8 16Z" />
    <path class="facet-right" d="M52 16L32 48L40 48L56 16Z" />
    <circle class="apex" cx="32" cy="20" r="4" />
  </svg>
  ```

- [ ] Create `website/src/styles/open-props.css`:

  ```css
  @import "open-props/style";
  @import "open-props/normalize";
  ```

- [ ] Create `website/src/styles/tokens.css` defining dark and light mode tokens synchronized via `:root[data-theme='dark']` and `:root[data-theme='light']`:

  ```css
  :root,
  :root[data-theme="dark"] {
    --brand-primary: var(--indigo-4, #818cf8);
    --brand-accent: var(--teal-4, #2dd4bf);
    --surface-1: var(--gray-12, #0f172a);
    --surface-2: var(--gray-11, #1e293b);
    --surface-3: var(--gray-10, #334155);
    --surface-4: var(--gray-9, #475569);
    --text-1: var(--gray-0, #f8fafc);
    --text-2: var(--gray-4, #94a3b8);
    --code-bg: var(--gray-12, #0b0f19);
    --status-success: var(--green-4, #4ade80);
    --status-warning: var(--yellow-4, #facc15);
    --status-danger: var(--red-4, #f87171);
    --font-sans:
      "Inter", system-ui, -apple-system, BlinkMacSystemFont, "Segoe UI", Roboto,
      sans-serif;
    --font-mono:
      "JetBrains Mono", "Fira Code", ui-monospace, SFMono-Regular, Menlo,
      Monaco, Consolas, monospace;
  }

  :root[data-theme="light"] {
    --brand-primary: var(--indigo-9, #3730a3);
    --brand-accent: var(--teal-7, #0f766e);
    --surface-1: var(--gray-0, #f8fafc);
    --surface-2: var(--gray-1, #f1f5f9);
    --surface-3: var(--gray-2, #e2e8f0);
    --surface-4: var(--gray-3, #cbd5e1);
    --text-1: var(--gray-12, #0f172a);
    --text-2: var(--gray-8, #64748b);
    --code-bg: var(--gray-1, #f1f5f9);
    --status-success: var(--green-8, #166534);
    --status-warning: var(--yellow-8, #854d0e);
    --status-danger: var(--red-8, #991b1b);
  }
  ```

- [ ] Create `website/src/styles/starlight.css` binding Starlight variables to Verba semantic tokens:

  ```css
  :root,
  :root[data-theme="dark"],
  :root[data-theme="light"] {
    --sl-color-accent-low: var(--indigo-2, #c7d2fe);
    --sl-color-accent: var(--brand-primary);
    --sl-color-accent-high: var(--indigo-11, #312e81);
    --sl-color-white: var(--text-1);
    --sl-color-gray-1: var(--text-2);
    --sl-color-gray-2: var(--surface-4);
    --sl-color-gray-3: var(--surface-3);
    --sl-color-gray-5: var(--surface-2);
    --sl-color-gray-6: var(--surface-1);
    --sl-font-system: var(--font-sans);
    --sl-font-mono: var(--font-mono);
  }
  ```

### Step 2: Single-Directory Astro & Starlight Subpath Configuration (`/docs/*`)

- [ ] Create `website/src/content.config.ts` using `docsLoader({ generateId })` so flat files in `website/src/content/docs/` resolve exclusively under `/docs/*` while `website/src/pages/index.astro` serves `/`:

  ```ts
  import { defineCollection } from "astro:content";
  import { docsLoader } from "@astrojs/starlight/loaders";
  import { docsSchema } from "@astrojs/starlight/schema";

  export const collections = {
    docs: defineCollection({
      loader: docsLoader({
        generateId: ({ entry }) => {
          const slug = entry.replace(/\.[^.]+$/, "").replace(/\/index$/, "");
          return slug === "index" ? "docs" : `docs/${slug}`;
        },
      }),
      schema: docsSchema(),
    }),
  };
  ```

- [ ] Create `website/astro.config.mjs`:

  ```js
  import { defineConfig } from "astro/config";
  import starlight from "@astrojs/starlight";
  import svelte from "@astrojs/svelte";

  export default defineConfig({
    integrations: [
      starlight({
        title: "Verba",
        tagline: "Words, everywhere.",
        favicon: "/favicon.svg",
        logo: {
          src: "./src/assets/logo-mark.svg",
        },
        customCss: [
          "./src/styles/open-props.css",
          "./src/styles/tokens.css",
          "./src/styles/starlight.css",
        ],
        sidebar: [
          {
            label: "Overview",
            items: [
              { label: "Introduction", slug: "docs" },
              { label: "Design System", slug: "docs/design" },
            ],
          },
          {
            label: "Getting Started",
            autogenerate: { directory: "docs/getting-started" },
          },
          {
            label: "Runtime Guides",
            autogenerate: { directory: "docs/runtimes" },
          },
          {
            label: "Gettext Migration",
            autogenerate: { directory: "docs/migrations" },
          },
          {
            label: "Technical Specs",
            autogenerate: { directory: "docs/specs" },
          },
        ],
      }),
      svelte(),
    ],
  });
  ```

### Step 3: Interactive Svelte 5 Components (`LanguageTabs.svelte` & `PluralPlayground.svelte`)

- [ ] Create `website/src/components/LanguageTabs.svelte` using Svelte 5 runes (`$props`, `$state`, `$effect`) and reading/writing Starlight's tab storage key (`starlight-synced-tabs__verba_lang_pref`):

  ```svelte
  <script lang="ts">
    interface SnippetItem {
      id: string;
      label: string;
      code: string;
    }

    let {
      snippets = [],
      storageKey = "starlight-synced-tabs__verba_lang_pref",
    }: {
      snippets: SnippetItem[];
      storageKey?: string;
    } = $props();

    let activeId = $state(snippets[0]?.id ?? "go");

    $effect(() => {
      if (typeof window === "undefined") return;
      const saved = window.localStorage.getItem(storageKey);
      if (saved && snippets.some((s) => s.id === saved)) {
        activeId = saved;
      }
      const onSync = (e: Event) => {
        const detail = (e as CustomEvent<string>).detail;
        if (detail && snippets.some((s) => s.id === detail)) {
          activeId = detail;
        }
      };
      window.addEventListener("verba:lang-change", onSync);
      return () => window.removeEventListener("verba:lang-change", onSync);
    });

    function selectTab(id: string) {
      activeId = id;
      if (typeof window !== "undefined") {
        window.localStorage.setItem(storageKey, id);
        window.dispatchEvent(new CustomEvent("verba:lang-change", { detail: id }));
      }
    }

    let activeSnippet = $derived(
      snippets.find((s) => s.id === activeId) ?? snippets[0]
    );
  </script>

  <div class="verba-tabs">
    <div class="verba-tab-list" role="tablist" aria-label="Runtime language">
      {#each snippets as item (item.id)}
        <button
          type="button"
          role="tab"
          aria-selected={activeId === item.id}
          class:active={activeId === item.id}
          onclick={() => selectTab(item.id)}
        >
          {item.label}
        </button>
      {/each}
    </div>
    {#if activeSnippet}
      <pre class="verba-code-block"><code>{activeSnippet.code}</code></pre>
    {/if}
  </div>

  <style>
    .verba-tabs {
      border: 1px solid var(--surface-3);
      border-radius: var(--radius-3, 8px);
      background: var(--code-bg);
      overflow: hidden;
    }
    .verba-tab-list {
      display: flex;
      flex-wrap: wrap;
      gap: var(--size-1, 4px);
      padding: var(--size-2, 8px);
      background: var(--surface-2);
      border-bottom: 1px solid var(--surface-3);
    }
    button {
      background: transparent;
      color: var(--text-2);
      border: none;
      border-bottom: 2px solid transparent;
      padding: var(--size-1, 4px) var(--size-3, 12px);
      font-family: var(--font-sans);
      font-size: var(--font-size-0, 0.875rem);
      cursor: pointer;
    }
    button.active {
      color: var(--text-1);
      border-bottom-color: var(--brand-accent);
      font-weight: 600;
    }
    .verba-code-block {
      margin: 0;
      padding: var(--size-4, 16px);
      font-family: var(--font-mono);
      font-size: var(--font-size-0, 0.875rem);
      color: var(--text-1);
      overflow-x: auto;
    }
  </style>
  ```

- [ ] Create `website/src/components/PluralPlayground.svelte` importing `Category`, `RuleType`, `Operand`, `parseOperands`, `decodeInstruction`, `matchInstruction`, and `evaluateCategory` directly from `@verba/runtime`:

  ```svelte
  <script lang="ts">
    import {
      Category,
      RuleType,
      Operand,
      parseOperands,
      decodeInstruction,
      matchInstruction,
      evaluateCategory,
    } from "@verba/runtime";

    interface LocalePreset {
      locale: string;
      label: string;
      description: string;
      bytecode: Uint8Array;
    }

    const PRESETS: LocalePreset[] = [
      {
        locale: "en",
        label: "English (en)",
        description: "i = 1 and v = 0 -> one; else other",
        bytecode: new Uint8Array([
          RuleType.Cardinal, Operand.I, 0, 0, 1, 0, 1, 0,
          RuleType.Cardinal, Operand.V, 0, 0, 0, 0, 0, 0,
        ]),
      },
      {
        locale: "pl",
        label: "Polish (pl)",
        description: "1 -> one; 2..4 (not 12..14) -> few; else many/other",
        bytecode: new Uint8Array([
          RuleType.Cardinal, Operand.I, 0, 0, 1, 0, 1, 0,
          RuleType.Cardinal, Operand.I, 10, 0, 2, 0, 4, 0,
        ]),
      },
      {
        locale: "ru",
        label: "Russian (ru)",
        description: "i % 10 = 1 (!11) -> one; 2..4 (!12..14) -> few; else many",
        bytecode: new Uint8Array([
          RuleType.Cardinal, Operand.I, 10, 0, 1, 0, 1, 0,
          RuleType.Cardinal, Operand.I, 10, 0, 2, 0, 4, 0,
        ]),
      },
      {
        locale: "ar",
        label: "Arabic (ar)",
        description: "0 -> zero; 1 -> one; 2 -> two; 3..10 -> few; 11..99 -> many",
        bytecode: new Uint8Array([
          RuleType.Cardinal, Operand.N, 100, 0, 3, 0, 10, 0,
          RuleType.Cardinal, Operand.N, 100, 0, 11, 0, 99, 0,
        ]),
      },
    ];

    const CATEGORY_NAMES: Record<number, string> = {
      [Category.Zero]: "zero",
      [Category.One]: "one",
      [Category.Two]: "two",
      [Category.Few]: "few",
      [Category.Many]: "many",
      [Category.Other]: "other",
    };

    let selectedLocale = $state("pl");
    let numericInput = $state("3");

    let activePreset = $derived(
      PRESETS.find((p) => p.locale === selectedLocale) ?? PRESETS[0]
    );
    let operands = $derived(parseOperands(numericInput));
    let categoryId = $derived(
      evaluateCategory(activePreset.locale, activePreset.bytecode, numericInput)
    );
    let categoryLabel = $derived(CATEGORY_NAMES[categoryId] ?? "other");
    let decodedFirstRule = $derived(decodeInstruction(activePreset.bytecode, 0));
    let firstRuleMatches = $derived(
      operands ? matchInstruction(decodedFirstRule, operands) : false
    );
  </script>

  <section class="playground" aria-label="CLDR Modulo Bytecode Playground">
    <div class="controls">
      <label>
        <span>Target Locale</span>
        <select bind:value={selectedLocale}>
          {#each PRESETS as preset (preset.locale)}
            <option value={preset.locale}>{preset.label}</option>
          {/each}
        </select>
      </label>
      <label>
        <span>Numeric Input (n)</span>
        <input type="text" bind:value={numericInput} />
      </label>
    </div>

    <p class="rule-desc">{activePreset.description}</p>

    <div class="results">
      <div class="card">
        <h4>Resolved CLDR Category</h4>
        <output class="badge">{categoryLabel}</output>
      </div>
      {#if operands}
        <div class="card">
          <h4>CLDR Operands (n, i, v, f, t, w)</h4>
          <code>
            n={operands.n} | i={operands.i.toString()} | v={operands.v} | f={operands.f.toString()} | t={operands.t.toString()} | w={operands.w}
          </code>
        </div>
      {/if}
      <div class="card">
        <h4>8-Byte Rule #0 ([Type, Operand, Mod, Min, Max])</h4>
        <code>
          [{Array.from(activePreset.bytecode.slice(0, 8))
            .map((b) => "0x" + b.toString(16).padStart(2, "0"))
            .join(", ")}] (match: {firstRuleMatches})
        </code>
      </div>
    </div>
  </section>

  <style>
    .playground {
      border: 1px solid var(--surface-3);
      border-radius: var(--radius-3, 8px);
      padding: var(--size-5, 24px);
      background: var(--surface-2);
    }
    .controls {
      display: grid;
      grid-template-columns: repeat(auto-fit, minmax(200px, 1fr));
      gap: var(--size-4, 16px);
    }
    label {
      display: flex;
      flex-direction: column;
      gap: var(--size-1, 4px);
      font-size: var(--font-size-0, 0.875rem);
    }
    select,
    input {
      padding: var(--size-2, 8px);
      border-radius: var(--radius-2, 4px);
      border: 1px solid var(--surface-4);
      background: var(--surface-1);
      color: var(--text-1);
      font-family: var(--font-mono);
    }
    .rule-desc {
      color: var(--text-2);
      font-size: var(--font-size-0, 0.875rem);
      margin: var(--size-3, 12px) 0;
    }
    .results {
      display: grid;
      gap: var(--size-3, 12px);
    }
    .card {
      padding: var(--size-3, 12px);
      background: var(--surface-1);
      border: 1px solid var(--surface-3);
      border-radius: var(--radius-2, 4px);
    }
    .card h4 {
      margin: 0 0 var(--size-1, 4px) 0;
      font-size: var(--font-size-0, 0.875rem);
      color: var(--text-2);
    }
    .badge {
      display: inline-block;
      padding: 2px 10px;
      border-radius: 9999px;
      background: var(--brand-accent);
      color: var(--surface-1);
      font-family: var(--font-mono);
      font-weight: 700;
    }
  </style>
  ```

### Step 4: Marketing Landing Page (`/`)

- [ ] Create `website/src/layouts/LandingLayout.astro`:
  - Imports `../styles/open-props.css` and `../styles/tokens.css`.
  - Includes an inline head script that reads `localStorage.getItem('starlight-theme')` (defaulting to `'dark'` or OS preference) and sets `document.documentElement.dataset.theme` before first paint so theme state stays synchronized between `/` and `/docs/`.
  - Renders header with `logo.svg`, navigation links (`/docs/`, `/docs/design/`, GitHub repository), and a theme toggle button updating `document.documentElement.dataset.theme` and `localStorage.setItem('starlight-theme', nextTheme)`.
  - Renders footer with license, spec links, and brand tagline (_Words, everywhere_).
- [ ] Create `website/src/pages/index.astro`:
  - Hero section featuring headline, value proposition, quick install snippet, and `<LanguageTabs client:load snippets={...} />` showcasing Go, C, JavaScript, Python, Rust, and Kotlin lookups.
  - Architectural comparison cards (Zero-Parser Runtimes, 8-Byte CLDR Modulo Bytecode, Dual-Mode PO Envelope, 8-Byte Aligned `sMO` Binary).
  - Empirical micro-benchmark table citing exact figures from [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md):
    - **Go**: `10.89 ns/op` (`91.8 M ops/sec`, `0 allocs/op`)
    - **C (C99)**: `11.69 ns/op` (`85.5 M ops/sec`, `0 allocs/op`, `~25 KB libverba.a`)
    - **Rust**: `16.48 ns/op` (`60.7 M ops/sec`, `0 allocs/op`)
    - **JS / TS**: `660.85 ns/op` (`1.51 M ops/sec`, `4,115 bytes` gzipped)
    - **Python**: `2,078 ns/op` (`0.48 M ops/sec`, `memoryview` zero-copy)
  - Embedded `<PluralPlayground client:visible />` interactive demonstration.

### Step 5: Starlight Documentation Hierarchy (`website/src/content/docs/*.mdx`)

All Starlight documentation files MUST use the `.mdx` extension and live flat under `website/src/content/docs/` (routed to `/docs/*` via `content.config.ts`). Multi-language code blocks inside `.mdx` files use Starlight's native `<Tabs syncKey="verba_lang_pref">` and `<TabItem>` from `@astrojs/starlight/components`:

- [ ] Author `website/src/content/docs/index.mdx`: Documentation portal overview, architectural invariants, and links to runtime guides.
- [ ] Author `website/src/content/docs/design.mdx`: Visual design system reference, OKLCH color swatches, and typography scale tables adapted directly from root [`DESIGN.md`](../../DESIGN.md) (no `website/DESIGN.md` symlink).
- [ ] Author `website/src/content/docs/getting-started/installation.mdx` and `website/src/content/docs/getting-started/quickstart.mdx`: CLI installation, `verba init`, `verba extract`, `verba check`, and `verba compile` workflow adapted from [`docs/guides/getting_started.md`](../guides/getting_started.md).
- [ ] Author `website/src/content/docs/runtimes/go.mdx` (`LoadFile`, `LoadBytes`, `Catalog.Lookup`, `Catalog.Get`), `c.mdx` (`verba_load_file`, `verba_lookup`, `verba_resolve`, `verba_free`), `js.mdx` (`VerbaRuntime`, `Catalog`, `evaluateCategory`, `parseOperands`), `python.mdx` (`Catalog`, `VerbaRuntime`, `evaluate_category`), `rust.mdx` (`Catalog::from_bytes`, `OwnedCatalog`), and `kotlin.mdx` (`VerbaCatalog`, `Verba.resolve`, `Verba.resolvePlural`).
- [ ] Author `website/src/content/docs/migrations/gnu-gettext.mdx`: Step-by-step migration guide from GNU Gettext (`libintl`) to `libverba` (`verba_gettext_compat.h`).
- [ ] Author `website/src/content/docs/specs/smo-format.mdx` and `website/src/content/docs/specs/cldr-bytecode.mdx`: 32-byte `sMO` header layout, 8-byte alignment rules, and 8-byte CLDR modulo bytecode specification adapted from [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md) with an embedded `<PluralPlayground client:visible />`.

### Step 6: Automated Smoke Tests & CI Integration

- [ ] Create `website/tests/smoke.test.mjs` using `node:test`, `node:assert/strict`, and `import.meta.dirname` so it is CWD-independent and gracefully handles optional directories from Plans 021–024:

  ```js
  import { test } from "node:test";
  import assert from "node:assert/strict";
  import fs from "node:fs";
  import path from "node:path";

  const websiteDir = path.resolve(import.meta.dirname, "..");
  const repoRoot = path.resolve(websiteDir, "..");
  const distDir = path.join(websiteDir, "dist");
  const docsContentDir = path.join(websiteDir, "src", "content", "docs");

  test("built HTML routes exist for landing page (/) and Starlight (/docs/*)", () => {
    const expectedRoutes = [
      "index.html",
      "docs/index.html",
      "docs/design/index.html",
      "docs/getting-started/installation/index.html",
      "docs/getting-started/quickstart/index.html",
      "docs/runtimes/go/index.html",
      "docs/runtimes/c/index.html",
      "docs/runtimes/js/index.html",
      "docs/runtimes/python/index.html",
      "docs/runtimes/rust/index.html",
      "docs/runtimes/kotlin/index.html",
      "docs/migrations/gnu-gettext/index.html",
      "docs/specs/smo-format/index.html",
      "docs/specs/cldr-bytecode/index.html",
    ];

    for (const rel of expectedRoutes) {
      const fullPath = path.join(distDir, rel);
      assert.ok(fs.existsSync(fullPath), `Missing built HTML route: ${rel}`);
    }
  });

  test("runtime guides reference canonical API symbols exported by runtime/", () => {
    const runtimeContracts = [
      {
        doc: "runtimes/go.mdx",
        source: "runtime/go/README.md",
        symbols: ["LoadFile", "Catalog", "Lookup"],
      },
      {
        doc: "runtimes/c.mdx",
        source: "runtime/core/include/verba.h",
        symbols: [
          "verba_load_file",
          "verba_lookup",
          "verba_resolve",
          "verba_free",
        ],
      },
      {
        doc: "runtimes/js.mdx",
        source: "runtime/js/src/index.ts",
        symbols: [
          "VerbaRuntime",
          "Catalog",
          "evaluateCategory",
          "parseOperands",
        ],
      },
      {
        doc: "runtimes/python.mdx",
        source: "runtime/python/verba/__init__.py",
        symbols: ["Catalog", "VerbaRuntime", "evaluate_category"],
      },
      {
        doc: "runtimes/rust.mdx",
        source: "runtime/rust/src/lib.rs",
        symbols: ["Catalog", "from_bytes", "OwnedCatalog"],
      },
    ];

    for (const contract of runtimeContracts) {
      const docContent = fs.readFileSync(
        path.join(docsContentDir, contract.doc),
        "utf8",
      );
      const srcContent = fs.readFileSync(
        path.join(repoRoot, contract.source),
        "utf8",
      );
      for (const sym of contract.symbols) {
        assert.ok(
          srcContent.includes(sym),
          `Expected symbol ${sym} in ${contract.source}`,
        );
        assert.ok(
          docContent.includes(sym),
          `Expected doc ${contract.doc} to document symbol ${sym}`,
        );
      }
    }

    // Check Kotlin guide symbols; verify against runtime/kotlin if Plan 024 has been executed
    const kotlinDoc = fs.readFileSync(
      path.join(docsContentDir, "runtimes/kotlin.mdx"),
      "utf8",
    );
    for (const sym of ["VerbaCatalog", "Verba.resolve"]) {
      assert.ok(
        kotlinDoc.includes(sym),
        `Expected kotlin.mdx to document ${sym}`,
      );
    }
    const kotlinRuntimeDir = path.join(repoRoot, "runtime", "kotlin");
    if (fs.existsSync(kotlinRuntimeDir)) {
      const ktFiles = fs.readdirSync(kotlinRuntimeDir, { recursive: true });
      assert.ok(ktFiles.length > 0, "runtime/kotlin exists and is non-empty");
    }
  });
  ```

- [ ] Update `.github/workflows/ci.yml` by appending the `docs-build` job under `jobs:`:

  ```yaml
  docs-build:
    name: Build Website & Smoke Tests
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Code
        uses: actions/checkout@v4

      - name: Setup Node.js
        uses: actions/setup-node@v4
        with:
          node-version: 20
          cache: npm

      - name: Build JS Runtime
        working-directory: runtime/js
        run: |
          npm ci
          npm run build

      - name: Install & Build Website
        working-directory: website
        run: |
          npm install
          npm run build

      - name: Run Website Smoke Tests
        run: node --test website/tests/smoke.test.mjs
  ```

### Step 7: Verification & Health Gates

- [ ] Run `npm run build --prefix runtime/js`.
- [ ] Run `cd website && npm install && npm run build`.
- [ ] Run `node --test website/tests/smoke.test.mjs`.
- [ ] Run `npm run format:md`.
- [ ] Run `npm run lint:md`.

---

## Done criteria

- [ ] `website/dist/index.html` and `website/dist/docs/index.html` build cleanly from a single `website/` Astro 7.4+ project.
- [ ] `PluralPlayground.svelte` imports and executes `@verba/runtime` CLDR modulo evaluation without duplicate parser code.
- [ ] `node --test website/tests/smoke.test.mjs` exits 0 with all tests passing.
- [ ] `npm run format:md` and `npm run lint:md` exit 0 with 0 issues.
- [ ] Update Plan 020 status to `DONE` in [`docs/plans/README.md`](./README.md).
