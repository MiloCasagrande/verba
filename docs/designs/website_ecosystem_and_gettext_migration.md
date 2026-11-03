# Unified Documentation Site, Reference Ecosystem, Gettext Migration Ports, and Declarative UI / Android Integration

- **Author:** @MiloCasagrande
- **Date:** 2026-11-02
- **Status:** Approved (Finalized)
- **Target Plans:** [020](../plans/020-unified-documentation-website.md), [021](../plans/021-expanded-standalone-reference-examples.md), [022](../plans/022-gettext-to-verba-migration-ports.md), [023](../plans/023-declarative-ui-and-xml-extraction.md), [024](../plans/024-kotlin-runtime-and-android-reference.md)

---

## 1. The Problem

Verba provides high-performance, Ahead-of-Time compiled internationalization using compact `sMO` binary catalogs and zero-parser runtimes. However, several critical adoption and architectural barriers prevent broader production deployment:

1. **Lack of a Unified Public Web Presence**:
   Developers evaluating Verba lack a central, searchable, modern documentation portal. There is no official web destination explaining core architectural concepts (e.g., zero-parser runtimes, 8-byte aligned `sMO` binaries, and CLDR modulo bytecode), hosting interactive translation playgrounds, or providing switchable multi-language code snippets.
2. **Narrow Standalone Example Coverage**:
   While core runtimes (Go, C, JS/TS, Python, Rust) have basic test harnesses, the repository lacks complete, realistic standalone reference applications. Developers building modern web services (Python FastAPI, JavaScript Express, Fastify) or systems CLIs (Rust Clap) lack authoritative, copy-pasteable patterns for catalog initialization, request-scoped locale negotiation, and zero-allocation message resolution.
3. **High Migration Friction from GNU Gettext**:
   Legacy software stacks—particularly Linux desktop applications built with C99 and GNOME/GTK, and systems command-line utilities—remain anchored to GNU Gettext. Adopters require drop-in macro shims (`_()`, `C_()`, `ngettext()`), build system integrations (Meson, Make), and side-by-side migration roadmaps showing how to replace `libintl` and `.mo` binaries without rewriting business logic.
4. **No Declarative UI Markup or XML Extraction**:
   Verba's extraction pipeline (`verba extract`) relies on Tree-sitter AST grammars for programming language source files. It cannot discover translatable strings embedded in declarative UI layouts and markup resources, such as GNOME GtkBuilder `.ui` XML, KDE/Qt Designer `.ui` and QML files, or Android `strings.xml`.
5. **Absence of Android & JVM Ecosystem Support**:
   Android is one of the world's largest application targets. Android developers currently cannot leverage Verba's zero-parser binary catalogs or shared translation assets because Verba lacks:
   - Inbound extraction from and outbound export to Android `res/values/strings.xml` for standard AAPT2 builds.
   - A native Kotlin/Java zero-parser runtime (`runtime/kotlin`) executing directly on `ByteBuffer` without JNI overhead or ICU4J weight.
   - Natural language Gettext ergonomics (`_("string")`) in Kotlin and Java source code.

---

## 2. Overview

This design addresses developer onboarding, ecosystem reference implementations, GNU Gettext migration, and Android integration across three decoupled, phased tracks:

```mermaid
flowchart TD
    subgraph RuntimesEcosystem ["Runtime & Reference Ecosystem"]
        RefExamples["Reference Examples (examples/)\n• FastAPI • Rust Clap • Fastify"]
        GettextPorts["Gettext Migration Ports (examples/)\n• C99 GTK4 Meson • C/Rust CLI"]
        CoreC["runtime/core (libverba.a / verba.h)"]
        KotlinRuntime["Kotlin/JVM Runtime (runtime/kotlin)\n• ByteBuffer Zero-Parser • Modulo Bytecode"]
        AndroidApp["Android Reference App (examples/android-app/)"]
        CoreC --> GettextPorts
    end

    subgraph ExtractionCompilation ["Toolchain Enhancements (cmd/verba & internal/)"]
        AndroidExtractor["Android XML Extractor (internal/extractor)\n• res/values/strings.xml & plurals.xml"]
        DualCompile["Android Exporter (cmd/verba export)\n• Mode A strings.xml Export • Mode B E_UNSUPPORTED_MF2 Gate"]
    end

    subgraph Web ["Web & Documentation (website/)"]
        Astro["Astro 7.4+ + Starlight (/docs/)"]
        Landing["Marketing Homepage (/)"]
        SvelteWidgets["Svelte 5 Playgrounds & Switchers"]
    end

    RuntimesEcosystem -. showcases & tests .-> Web
    ExtractionCompilation --> AndroidApp
```

1. **Astro + Svelte Web Platform (`website/`)**:
   A unified static web application hosting the marketing landing page at `/` and the comprehensive Starlight documentation portal at `/docs/`. Interactive UI widgets (plural rule visualizers and language switchers) are implemented with `@astrojs/svelte`. Markdown code snippets are maintained cleanly without synthetic region markers, verified through automated CI smoke tests.
2. **Expanded Standalone Reference Projects (`examples/`)**:
   Production-ready, standalone projects featuring end-to-end translation loading, request middleware, and testing suites for:
   - `examples/python-fastapi/` (Python 3.10+ async REST API)
   - `examples/rust-cli/` (Rust Clap CLI tool)
   - `examples/js-fastify/` (Node.js Fastify high-performance service)
3. **Real-World GNU Gettext Migration Ports**:
   Practical, runnable reference ports demonstrating zero-downtime migration:
   - `examples/migration-gtk-c/`: A C99 GNOME GTK4 desktop application using Meson, linking against `runtime/core` (`libverba`) with drop-in C API macro shims, and using standard `meson i18n` for GtkBuilder string extraction.
   - `examples/migration-cli/`: A dual C and Rust CLI utility demonstrating Makefile updates, catalog compilation, and macro compatibility.
4. **Android Resource Extraction & Export Bridge (`internal/extractor` & `cmd/verba`)**:
   - Inbound extraction: parsing Android `res/values/strings.xml` and `<plurals>` into standard PO catalogs.
   - Outbound export: `verba export --target android` generating localized Android XML resources for Mode A entries, with an explicit compile-time rejection gate for Mode B MF2 entries.
5. **Android & Kotlin/JVM Native Ecosystem**:
   - A zero-parser Kotlin/Java runtime (`runtime/kotlin`) operating over memory-mapped or direct `ByteBuffer` instances with 8-byte alignment verification.
   - Embedded 8-byte CLDR modulo bytecode execution for plural resolution with zero runtime regexes, CLDR tables, or external dependencies.
   - Thread-safe `object Verba` singleton managing active catalog state via `AtomicReference<VerbaCatalog>`.
   - Android sample app (`examples/android-app/`) demonstrating instant in-app locale switching in Jetpack Compose from pre-compiled local `assets/locales/*.smo`.

---

## 3. Goals & Non-Goals

### 3.1 Goals

- **Unified Web Application**: Deliver a single Astro 7.4+ + Starlight project in `website/` serving `/` (marketing showcase) and `/docs/` (documentation).
- **Design System & Open Props Integration**: Adopt the latest [Open Props](https://open-props.style/) (1.7+) for standardized design tokens covering typography, fluid type scales, responsive spacing, surface elevations, and animation curves.
- **Authoritative `DESIGN.md` Token Contract**: Author a comprehensive `DESIGN.md` defining all design tokens, semantic dark/light color mappings, typography hierarchies, and component styling rules.
- **Brand Identity & Logo Design**: Formulate the official Verba visual identity, including a vector logo (SVG), logomark, favicon, and a cohesive color palette pairing deep Indigo with vibrant Teal and adaptive Slate surfaces.
- **Svelte 5 Interactive Components**: Embed lightweight interactive widgets (plural rule visualizers, language switcher tabs) via `@astrojs/svelte`.
- **Clean Markdown Code Snippets**: Keep reference example source code idiomatic and free of artificial transclusion comments; maintain focused snippets directly in markdown with CI symbol checks.
- **Standalone Reference Applications**: Build, test, and integrate three standalone web and CLI reference projects in `examples/` across Python (FastAPI), Rust (Clap), and Node.js (Fastify).
- **Complete Gettext Migration Guides & Ports**: Provide working C99 GTK4 and CLI applications illustrating full migration from `gettext()`/`libintl` to `verba_resolve()`/`libverba` (`runtime/core`), with Meson and Make build files.
- **Android Resource Extraction & Mode A Export**: Implement inbound Android XML extraction and outbound Mode A export with strict compile-time rejection of Mode B MF2 entries.
- **Native JVM/Kotlin Zero-Parser Runtime**: Implement `runtime/kotlin` supporting standard 8-byte aligned `sMO` binaries via `ByteBuffer`, matching xxHash64 parity and zero-heap static lookups.
- **Android Reference Application**: Provide `examples/android-app/` demonstrating instant in-app locale switching in Jetpack Compose via `runtime/kotlin` reading local `assets/locales/*.smo`.

### 3.2 Non-Goals

- **Synthetic File Transclusion Engine**: We do not implement custom Vite or remark plugins to parse `// #region` comments across repository boundaries.
- **Vue Integration**: Vue 3 is excluded; Svelte 5 is the sole UI framework integrated with Astro.
- **Custom Desktop XML / QML Parsers**: Verba does not build ad-hoc Go parsers for GtkBuilder XML, Qt Designer XML, or QML. Desktop projects use standard upstream tools (`meson i18n`, `xgettext --language=Glade`, `lupdate`) to generate `.pot` files.
- **Over-The-Air (OTA) Remote Distribution Service**: Verba is an AOT compilation toolchain and zero-parser binary runtime. The mobile reference app does not implement remote network downloaders or translation CDNs.
- **Mode B Android XML Export**: Android XML does not support multidimensional MF2 match syntax; Mode B export to AAPT2 XML is rejected at compile time.
- **iOS Storyboard & Stringsdict XML Extraction**: Apple `.storyboard`, `.xib`, and `.stringsdict` extraction is deferred to a subsequent milestone.
- **Full In-Memory Translation Editing UI on Website**: The documentation playground will evaluate pre-compiled or client-side compiled inputs, but will not serve as a collaborative PO/XLIFF translation management system (TMS).
- **AAPT2 Replacement**: Verba does not replace Android's native resource packaging tool; it integrates with it through export and provides an alternative dynamic runtime via `sMO`.

---

## 4. Technical Plan

### 4.1 System Topology & Architectural Data Flow

The following sequence and data flow illustrates the end-to-end lifecycle from string extraction through binary compilation and runtime execution across both desktop/server and Android targets:

```mermaid
flowchart LR
    subgraph Extraction ["Extraction Pipeline"]
        SourceCode["Source Codebases\n(Go, C, JS, Py, Rs, Kt)"]
        AndroidXml["Android XML Resources\n(res/values/strings.xml)"]
        GtkUi["Desktop UI Markup\n(GtkBuilder .ui, Qt .ui)"]

        ExtractCLI["verba extract"]
        MesonI18n["meson i18n / xgettext"]
        PotCatalog["messages.pot"]

        SourceCode --> ExtractCLI
        AndroidXml --> ExtractCLI
        ExtractCLI --> PotCatalog
        GtkUi --> MesonI18n --> PotCatalog
    end

    subgraph TranslationWorkflow ["Translation Workflow"]
        PotCatalog --> PoFiles["locales/{lang}/messages.po"]
    end

    subgraph CompilationPipeline ["Compilation & Export Pipeline"]
        PoFiles --> CompileCLI["verba compile"]
        CompileCLI --> SmoBinary["locales/{lang}.smo\n(32B Header, 8B Aligned, CLDR Bytecode)"]

        PoFiles --> ExportCLI["verba export --target android"]
        ExportCLI --> CheckMode{"Catalog Mode Check"}
        CheckMode -->|Mode A (1D Plural)| AndroidOut["res/values-{lang}/\nstrings.xml & plurals.xml"]
        CheckMode -->|Mode B (MF2 Syntax)| RejectionError["Compilation Error:\nE_UNSUPPORTED_MF2"]
    end

    subgraph Runtimes ["Runtime Consumption"]
        SmoBinary --> ServerDesktop["Server & Desktop Runtimes\n(Go, C99 GTK4 via runtime/core, Python, JS, Rust)"]
        SmoBinary --> KotlinRuntime["runtime/kotlin\n(Zero-Parser ByteBuffer / Jetpack Compose)"]
        AndroidOut --> AndroidAapt["Android Standard Pipeline\n(AAPT2 R.string.*)"]
    end
```

---

### 4.2 Unified Documentation Website (`website/`)

#### 4.2.1 Directory Structure & Toolchain

The web platform is placed in `website/` to isolate web runtime dependencies from core Go build tooling while remaining in the same repository:

```text
website/
├── astro.config.mjs          # Astro 7.4+ configuration + Starlight (/docs/) + Svelte
├── package.json              # NPM dependencies (open-props@^1.7.0, astro@^7.4.0, @astrojs/starlight, @astrojs/svelte)
├── tsconfig.json             # TypeScript configuration for website
├── DESIGN.md                 # Symlink or reference to root DESIGN.md
├── src/
│   ├── assets/               # Brand assets & vector logos
│   │   ├── logo.svg          # Primary vector logo with wordmark
│   │   ├── logo-mark.svg     # Standalone glyph/mark
│   │   └── favicon.svg       # Vector browser favicon
│   ├── styles/               # CSS tokens & Open Props imports
│   │   ├── open-props.css    # @import "open-props/style" & "open-props/normalize"
│   │   ├── tokens.css        # Semantic design tokens binding Open Props to Verba theme
│   │   └── starlight.css     # Starlight theme overrides matching DESIGN.md
│   ├── components/           # Svelte 5 interactive widgets
│   │   ├── LanguageTabs.svelte
│   │   └── PluralPlayground.svelte
│   ├── layouts/
│   │   └── LandingLayout.astro
│   ├── pages/
│   │   └── index.astro       # Verba marketing homepage (/)
│   └── content/
│       └── docs/             # Starlight documentation hierarchy (/docs/)
│           ├── index.mdx     # Docs portal index
│           ├── design.mdx    # Public design tokens & brand guidelines page
│           ├── getting-started/
│           ├── runtimes/     # Guides for Go, C, JS, Python, Rust, Kotlin
│           ├── migrations/   # GNU Gettext to Verba migration guides
│           └── specs/        # sMO binary format & CLDR bytecode specs
└── tests/
    └── smoke.test.mjs        # CI smoke test verifying routes & snippet symbols
```

#### 4.2.2 Design System & Starlight Integration

The website leverages [Open Props](https://open-props.style/) for low-level design primitives, fluid typography scales, spacing, shadows, and animation easing curves:

```css
@import "open-props/style";
@import "open-props/normalize";
```

All design tokens are formalized in [`DESIGN.md`](../../DESIGN.md) and mapped semantically to CSS custom properties in `src/styles/tokens.css`. Starlight's default styling variables (`--sl-color-*`, `--sl-font-*`) are re-bound directly to these semantic tokens in `starlight.css`.

In `astro.config.mjs`, Starlight is mounted with a custom base path or route configuration, allowing `src/pages/index.astro` to serve the marketing landing page at `/` while Starlight manages documentation under `/docs/`.

#### 4.2.3 Brand Identity & Logo Specifications

The Verba visual identity conveys language translation, message extraction, and Ahead-of-Time compilation:

- **Vector Geometry**:
  The mark is constructed on a 64x64 SVG grid with two 45-degree angled polyline facets with a 2-pixel gap, converging to an apex.
- **Color Scales**:
  - Primary facet: Deep Indigo (`--indigo-9` in light mode, `--indigo-4` in dark mode).
  - Acceleration facet: Electric Teal (`--teal-7` in light mode, `--teal-4` in dark mode).
- **Deliverables**:
  - `logo.svg`: Horizontal wordmark pairing the mark with "verba" and the descriptor "_Words, everywhere_".
  - `logo-mark.svg`: Standalone 64x64 icon for headers, repo avatars, and app icons.
  - `favicon.svg`: Vector favicon supporting dynamic `@media (prefers-color-scheme: dark)` styling.

#### 4.2.4 Color Palette & Semantic Tokens

Full color swatches, hex fallbacks, and contrast standards are specified in [`DESIGN.md`](../../DESIGN.md). The system relies on Open Props OKLCH scales:

- **Primary Identity**: `--brand-primary` mapped to `var(--indigo-9)` (light) / `var(--indigo-4)` (dark).
- **Secondary Accent**: `--brand-accent` mapped to `var(--teal-7)` (light) / `var(--teal-4)` (dark).
- **Surfaces**: `--surface-1` through `--surface-4` spanning `var(--gray-0)` to `var(--gray-12)`.
- **Text**: `--text-1` (high-contrast primary) and `--text-2` (secondary metadata).

#### 4.2.5 Typography, Spacing, and Elevation Contract

- **Typography**:
  - UI & Body Font: `--font-sans` (`Inter, system-ui, -apple-system, sans-serif`).
  - Monospace Font: `--font-mono` (`JetBrains Mono, ui-monospace, Menlo, monospace`).
  - Fluid Sizes: Uses Open Props fluid font sizing (`--font-size-fluid-0` to `--font-size-fluid-3`) for headers, ensuring smooth scaling across mobile, tablet, and widescreen viewports.
- **Spacing & Radii**:
  - Layout spacing adheres strictly to `--size-1` (0.25rem) through `--size-10` (4rem).
  - Border radii use `--radius-2` (4px) for controls and `--radius-3` (8px) for containers/cards.
- **Shadows**:
  - Elevated surfaces use `--shadow-1` for cards and `--shadow-3` for floating dialogs and dropdown menus.

#### 4.2.6 Interactive Svelte 5 Components

- **Multi-Language Snippet Tabs (`LanguageTabs.svelte`)**:
  Provides a synchronized tab switcher across code snippets. Selecting a runtime language (e.g., Go, C, Python, JavaScript, Rust, or Kotlin) persists the user preference across all documentation pages using browser `localStorage`.
- **CLDR Modulo Bytecode Playground (`PluralPlayground.svelte`)**:
  An interactive testing tool allowing users to enter a target locale, enter numeric inputs, and visualize how the 8-byte modulo rule (`[Type, Operand, Modulus, Min, Max]`) evaluates operand flags (`n`, `i`, `v`, `w`) into plural categories (`one`, `few`, `many`, `other`) without server roundtrips.

#### 4.2.7 Snippet Verification & Integrity

To preserve code cleanliness in `examples/`, source files will not contain synthetic region markers. Instead, documentation code blocks are written directly into markdown files and verified by `website/tests/smoke.test.mjs` in CI, which parses doc code fences and statically validates referenced symbols and file paths against actual implementations in `examples/`.

---

### 4.3 Expanded Standalone Reference Ecosystem (`examples/`)

Three standalone reference projects demonstrate real-world server and systems integration:

| Project                    | Stack                           | Key Architectural Patterns Demonstrated                                                                                                                                                                                                               |
| :------------------------- | :------------------------------ | :---------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `examples/python-fastapi/` | Python 3.10+, FastAPI, Pydantic | Request middleware resolving locale from `Accept-Language` / query params; catalog pool dependency injection; async response formatting; zero-parser `runtime/python`. Local dependency: `verba = { path = "../../runtime/python", develop = true }`. |
| `examples/rust-cli/`       | Rust 2021, Clap 4               | Embedded `sMO` binary via `include_bytes!`; OS locale detection (`sys-locale`); zero-allocation resolution using `verba` Rust crate; colored CLI output. Local dependency: `verba = { path = "../../runtime/rust" }`.                                 |
| `examples/js-fastify/`     | Node.js 18+, Fastify 5          | Fastify plugin registration (`verbaFastify`); request decorator; high-throughput benchmark routes; zero-copy buffer lookups. Local dependency: `"verba": "file:../../runtime/js"`.                                                                    |

Each project is fully standalone with its own configuration, test suite, and CI entry point. In accordance with Invariant 1 (zero-parser runtimes), all examples include an explicit compilation build script or command (`verba compile locales/*.po -o locales/`) generating `.smo` binaries prior to application startup or test execution.

---

### 4.4 Real-World GNU Gettext Migration Ports (`examples/migration-*`)

#### 4.4.1 C99 GNOME GTK4 Reference Application (`examples/migration-gtk-c/`)

A functional GTK4 desktop application demonstrating full migration from `libintl` to `libverba`, utilizing the existing C99 core runtime at [`runtime/core/`](../../runtime/core):

```c
/* verba_gettext_compat.h - Drop-in Gettext Macro Compatibility */
#ifndef VERBA_GETTEXT_COMPAT_H
#define VERBA_GETTEXT_COMPAT_H

#include <verba.h>

/* Global catalog handle owned by application lifecycle */
extern verba_catalog_t *g_app_catalog;

/*
 * Fallback Invariant: verba_resolve returns msgid unmodified
 * if g_app_catalog is NULL or entry is not found.
 */
#define _(msgid) \
    verba_resolve(g_app_catalog, (msgid), NULL, NULL)

#define C_(context, msgid) \
    verba_resolve(g_app_catalog, (msgid), (context), NULL)

#endif /* VERBA_GETTEXT_COMPAT_H */
```

- **Runtime & Library Origin**: Links against `runtime/core` (`libverba.a` compiled via `runtime/core/Makefile` or Meson subproject), including `<verba.h>` from `runtime/core/include/`.
- **Lifecycle Management**:
  - `g_application_startup()`: Loads the catalog via `g_app_catalog = verba_load_file("locales/en.smo");`.
  - `g_application_shutdown()`: Releases resources via `verba_free(g_app_catalog); g_app_catalog = NULL;`.
  - In-app locale switching simply frees the old handle and calls `verba_load_file()` with the new locale `.smo`.
- **Declarative UI String Extraction**: Replaces ad-hoc parsers with standard `meson i18n` / `xgettext --language=Glade`, extracting GtkBuilder `.ui` files into `po/messages.pot`, which `verba compile` compiles Ahead-of-Time into `locales/{lang}.smo`.

#### 4.4.2 Dual POSIX C / Rust CLI Tool (`examples/migration-cli/`)

A cross-language terminal utility demonstrating:

- Replacement of `gettext()` in traditional C codebases managed with standard Makefiles, linking to `runtime/core`.
- Porting legacy C Gettext tools to modern Rust CLI equivalents using `verba` crates (`runtime/rust`).
- Step-by-step conversion of PO catalogs and `POTFILES.in` tracking files into Verba configuration.

---

### 4.5 Android Resource Bridge (`internal/extractor` & `cmd/verba`)

Rather than duplicating upstream desktop extraction tools (such as `xgettext` or `meson i18n`), Verba's declarative extraction engine in Go focuses specifically on Android resource interoperability:

```mermaid
flowchart TD
    AndroidXml["res/values/strings.xml"] --> Extractor["internal/extractor/android.go"]
    Extractor --> PotCatalog["messages.pot"]
    PotCatalog --> PoFiles["locales/{lang}.po"]

    PoFiles --> ExportCLI["verba export --target android"]
    ExportCLI --> Gate{"Mode Check"}
    Gate -->|Mode A (1D Plurals)| AndroidOut["res/values-{lang}/strings.xml"]
    Gate -->|Mode B (#, mf2-format)| Rejection["Hard Compile Error:\nE_UNSUPPORTED_MF2"]
```

#### 4.5.1 Inbound Android XML Extraction

`internal/extractor/android.go` parses Android resource files (`res/values/strings.xml` and `plurals.xml`) into standard PO entries:

- Maps `<string name="msg_id">Text</string>` to `msgid "msg_id"` and `msgstr "Text"`.
- Maps `<plurals name="items">` to `msgid_plural` entries.

#### 4.5.2 Outbound Export & Mode B Rejection Gate

`cmd/verba/export.go` compiles `.po` catalogs into localized Android resource directories (`res/values-{bcp47}/strings.xml`):

- **Mode A (Supported)**: Standard 1D count strings and plurals are exported to valid Android `<string>` and `<plurals>` elements.
- **Mode B Rejection Invariant**: Because Android XML cannot represent multidimensional selectors or complex MF2 expression trees, any entry flagged with `#, mf2-format` causes `verba export --target android` to abort compilation with a clear error diagnostic:
  `E_UNSUPPORTED_MF2: Mode B multidimensional MF2 messages cannot be exported to Android XML; use runtime/kotlin with sMO binaries.`

---

### 4.6 Native Kotlin/JVM Runtime (`runtime/kotlin`)

#### 4.6.1 Zero-Parser Engine Architecture

`runtime/kotlin` provides a high-performance JVM reader that adheres to the non-negotiable architectural invariants:

1. **Memory-Mapped Direct Buffer**: Reads `sMO` binaries directly through `java.nio.ByteBuffer` without deserialization or intermediate heap objects for catalog tables.
2. **Standard Little-Endian Encoding**: Decodes 32-bit and 64-bit integers with explicit `ByteOrder.LITTLE_ENDIAN`.
3. **8-Byte Alignment Verification**: Strictly asserts that table offsets satisfy `offset % 8 == 0`.
4. **xxHash64 Parity**: Implements standard 64-bit xxHash matching Go, C, Rust, and JavaScript runtimes.
5. **CLDR Modulo Bytecode Interpreter**:
   Executes embedded 8-byte rule records (`[Type, Operand, Modulus, Min, Max]`) to compute plural categories (`one`, `few`, `many`, `other`) using integer arithmetic with zero regexes and zero external CLDR libraries.

#### 4.6.2 Kotlin Public API Surface & Concurrency Model

```kotlin
package dev.verba

import java.nio.ByteBuffer
import java.util.concurrent.atomic.AtomicReference

class VerbaCatalog private constructor(private val buffer: ByteBuffer) {
    companion object {
        fun fromByteBuffer(buffer: ByteBuffer): VerbaCatalog
        fun fromBytes(bytes: ByteArray): VerbaCatalog = fromByteBuffer(ByteBuffer.wrap(bytes))
    }

    fun resolve(msgid: String, context: String? = null, args: Map<String, Any?>? = null): String
    fun resolvePlural(msgid: String, msgidPlural: String, count: Long, context: String? = null, args: Map<String, Any?>? = null): String
}

/**
 * Thread-safe global catalog registry supporting instant in-app locale switching.
 */
object Verba {
    private val activeCatalog = AtomicReference<VerbaCatalog?>(null)

    fun setCatalog(catalog: VerbaCatalog) {
        activeCatalog.set(catalog)
    }

    fun resolve(msgid: String, context: String? = null, args: Map<String, Any?>? = null): String {
        return activeCatalog.get()?.resolve(msgid, context, args) ?: msgid
    }

    fun resolvePlural(msgid: String, msgidPlural: String, count: Long, context: String? = null, args: Map<String, Any?>? = null): String {
        return activeCatalog.get()?.resolvePlural(msgid, msgidPlural, count, context, args)
            ?: if (count == 1L) msgid else msgidPlural
    }
}

// Global Ergonomic Functions (Package-level)
fun _(msgid: String): String = Verba.resolve(msgid)
fun _c(context: String, msgid: String): String = Verba.resolve(msgid, context = context)
fun _p(msgid: String, msgidPlural: String, count: Long): String = Verba.resolvePlural(msgid, msgidPlural, count)
```

#### 4.6.3 Android Reference Project (`examples/android-app/`)

A Jetpack Compose Android reference application demonstrating:

- Uncompressed asset loading from `assets/locales/{lang}.smo` using `aaptOptions { noCompress "smo" }` to guarantee 8-byte alignment for direct `FileChannel.map` access.
- Instant, zero-activity-restart dynamic locale switching via `Verba.setCatalog()`.
- Side-by-side comparison with standard Android `getString(R.string.*)`.

---

## 5. Alternatives Considered

### 5.1 Raw File Transclusion with Named Regions vs. Direct Markdown Snippets

- **Alternative Evaluated**:
  Use custom Vite or remark plugins to transclude code directly from source files in `examples/` using line ranges or named region comments (`// #region snippet_name` ... `// #endregion`).
- **Why Rejected**:
  1. _Source Code Pollution_: Inserting synthetic region comments into production reference examples pollutes clean, idiomatic code intended for developers to learn from and copy.
  2. _Refactoring Fragility_: Changes to example directory structures or line numbers frequently break documentation builds or silently transclude incorrect code slices.
  3. _Unnecessary Build Tooling Overhead_: Writing custom remark/Vite preprocessors increases build complexity in Astro.
- **Adopted Solution**:
  Documentation code snippets are maintained directly in Starlight markdown files. Code accuracy and freshness are guaranteed through a lightweight CI verification test (`tests/smoke.test.mjs` / `check_snippets.go`) that parses markdown code fences and validates that all referenced classes, function signatures, and configuration keys match exported symbols in `examples/`.

### 5.2 Separate Subdomain Deployment (`docs.verba.TLD` vs. `verba.TLD/docs/`)

- **Alternative Evaluated**:
  Host the marketing homepage on `verba.TLD` as a standalone landing site and the documentation on a distinct subdomain (`docs.verba.TLD`).
- **Why Rejected**:
  1. _Subdomain SEO Dilution_: Splitting content across subdomains fragments domain search engine authority and search indexing metrics.
  2. _Duplicate Infrastructure_: Requires two independent deployment pipelines, DNS records, and separate web build configurations.
  3. _Token & Component Duplication_: Open Props design tokens, logos, and shared interactive Svelte widgets would require packaging into an internal NPM library or duplicate maintenance.
- **Adopted Solution**:
  A single, cohesive Astro 7.4+ project in `website/` deploying the marketing homepage at `/` and the Starlight documentation portal under the `/docs/` subpath. Both surfaces share the same Open Props design tokens, Svelte 5 components, and vector brand assets.

### 5.3 Vue 3 Integration vs. Svelte 5 with Open Props

- **Alternative Evaluated**:
  Use Vue 3 (`@astrojs/vue`) for interactive documentation widgets.
- **Why Rejected**:
  1. _Hydration Overhead_: Vue's virtual DOM runtime introduces larger client-side bundle sizes for simple interactive widgets (snippet language switchers, slider calculators).
  2. _Framework Misalignment_: Svelte 5's fine-grained compile-time reactivity (runes: `$state`, `$derived`) produces minimal JavaScript payloads, aligning with Verba's core value of zero-overhead engineering.
- **Adopted Solution**:
  Integrate `@astrojs/svelte` with [Open Props](https://open-props.style/). Svelte 5 components compile down to vanilla DOM operations with virtually zero hydration overhead, perfectly matching the design token architecture documented in [`DESIGN.md`](../../DESIGN.md).

### 5.4 Android AAPT2 XML-Only Translation vs. Native Kotlin/JVM `sMO` Runtime

- **Alternative Evaluated**:
  Support Android solely by implementing `verba export --target android` to generate localized `res/values-{locale}/strings.xml` files for standard AAPT2 resource compilation, without building a native Kotlin runtime.
- **Why Rejected**:
  1. _No Multidimensional Plural Support_: Android XML and `<plurals>` format cannot express Verba's Mode B MF2 syntax (`.match $var1 $var2`). Symmetrically compiling Mode B catalogs into Android XML causes silent selector drops or corrupted output.
  2. _No Dynamic In-App Locale Switching_: Android's built-in resource system requires tearing down and recreating `Activity` stacks when switching languages at runtime.
  3. _Platform Inconsistency_: Android apps could not utilize Verba's 8-byte CLDR modulo bytecode or share compiled `.smo` binaries across Kotlin Multiplatform (KMP) targets.
- **Adopted Solution**:
  A dual-track architecture:
  - Deliver `runtime/kotlin`, a zero-parser JVM reader using `ByteBuffer` that enables dynamic in-app locale switching and native Mode B MF2 execution.
  - Deliver `verba export --target android` as an optional Mode A legacy bridge, enforcing an explicit compile-time rejection gate (`E_UNSUPPORTED_MF2`) if Mode B entries are encountered.

### 5.5 Full In-Browser Translation Management System (TMS) vs. Educational Playgrounds

- **Alternative Evaluated**:
  Build a collaborative, full-featured web-based translation editor into the documentation site allowing translators to edit `.po` catalogs, branch strings, and manage translation memories.
- **Why Rejected**:
  1. _Scope Creep_: A full TMS requires authentication, persistence databases, translation memory indices, access control, and collaborative conflict resolution—well outside the scope of an i18n build toolchain.
  2. _Duplication of Existing Solutions_: Open-source and enterprise TMS platforms (Weblate, Crowdin, Transifex) already excel at translation workflows and integrate cleanly with Verba's PO catalog envelopes.
- **Adopted Solution**:
  Focus website interactivity on developer-centric education:
  - Interactive CLDR modulo plural rule visualizer (`PluralPlayground.svelte`).
  - Synchronized multi-language code block switcher tabs (`LanguageTabs.svelte`).

---

## 6. Detailed Implementation Plan

Implementation is organized into three decoupled, parallel workstreams:

```mermaid
flowchart TD
    subgraph StreamA ["Track A: Public Portal & Reference Ecosystem"]
        Plan020["Plan 020: Unified Astro Documentation Website\n(website/, Starlight, Svelte 5, Open Props, DESIGN.md)"]
        Plan021["Plan 021: Lean Reference Examples\n(FastAPI, Rust Clap, Fastify)"]
        Plan020 -. integrates snippets .-> Plan021
    end

    subgraph StreamB ["Track B: C Systems & Desktop Migration"]
        Plan022["Plan 022: C99 GTK4 Meson & CLI Migration\n(runtime/core libverba, Meson i18n, Gettext shims)"]
    end

    subgraph StreamC ["Track C: JVM Runtime & Android Resource Bridge"]
        Plan023["Plan 023: Android Resource Bridge\n(strings.xml extractor & Mode A exporter with Mode B gate)"]
        Plan024["Plan 024: Kotlin/JVM Runtime & Android Reference App\n(ByteBuffer Engine, object Verba, local assets)"]
        Plan023 --> Plan024
    end
```

---

### 6.1 Plan 020: Unified Astro & Svelte Documentation Website (`website/`)

- **Objective**: Establish the public web presence and documentation portal in `website/`, with latest Open Props (1.7+) design tokens, Astro (7.4+), Svelte 5 interactive components, and CI smoke tests.
- **Files to Create & Modify**:
  - `website/package.json`: Configures `astro` (^7.4.0), `@astrojs/starlight`, `@astrojs/svelte`, `svelte` 5, and `open-props` (^1.7.0).
  - `website/astro.config.mjs`: Configures Starlight mounted under `/docs/`, integrates `@astrojs/svelte()`, and enables static page routing at `/`.
  - `website/tsconfig.json`: TypeScript configuration for the web app.
  - `website/src/assets/logo.svg`, `logo-mark.svg`, `favicon.svg`: Vector brand assets matching [`DESIGN.md`](../../DESIGN.md).
  - `website/src/styles/open-props.css`, `tokens.css`, `starlight.css`: CSS layers importing Open Props, defining semantic tokens, and overriding Starlight variables.
  - `website/src/components/LanguageTabs.svelte`: Synchronized multi-language code block tab switcher with `localStorage` persistence.
  - `website/src/components/PluralPlayground.svelte`: Interactive CLDR modulo plural tester.
  - `website/src/layouts/LandingLayout.astro`: Marketing layout for the homepage.
  - `website/src/pages/index.astro`: Marketing landing page.
  - `website/src/content/docs/index.mdx`: Starlight documentation home.
  - `website/src/content/docs/design.mdx`: Public design system documentation and token reference.
  - `website/tests/smoke.test.mjs`: Automated CI test verifying route rendering and static snippet symbol validity.
  - `.github/workflows/ci.yml`: Adds documentation build gate (`npm run build && node tests/smoke.test.mjs`) triggered on `website/**` and `DESIGN.md`.
- **Verification Commands**:
  - `cd website && npm install && npm run build`
  - `node website/tests/smoke.test.mjs`

---

### 6.2 Plan 021: Lean Standalone Reference Examples (`examples/`)

- **Objective**: Deliver three standalone, fully runnable reference implementations demonstrating production web and CLI patterns.
- **Files to Create & Modify**:
  - `examples/python-fastapi/`:
    - `pyproject.toml`: FastAPI and local Verba runtime (`verba = { path = "../../runtime/python", develop = true }`).
    - `app/main.py`: Async REST endpoints, dependency injection for `VerbaCatalog`.
    - `app/middleware.py`: Request-scoped locale resolution via `Accept-Language` headers and query parameters.
    - `locales/en.po`, `locales/es.po`, `locales/fr.po`: Multi-language message catalogs.
    - `Makefile`: Target `compile` running `verba compile locales/*.po -o locales/`.
    - `tests/test_api.py`: Pytest suite verifying endpoint localization.
  - `examples/rust-cli/`:
    - `Cargo.toml`: Clap 4, `sys-locale`, and local crate `verba = { path = "../../runtime/rust" }`.
    - `src/main.rs`: CLI command parser, OS locale detection, zero-allocation message resolution.
    - `locales/en.po`, `locales/de.po`: PO catalogs and pre-compiled `.smo` binaries.
    - `build.rs`: Compiles `.po` catalogs to `.smo` using `verba compile` if modified.
    - `tests/cli_tests.rs`: Integration tests for localized terminal output.
  - `examples/js-fastify/`:
    - `package.json`: Fastify 5, local package `"verba": "file:../../runtime/js"`.
    - `src/server.js`: Fastify service demonstrating high-throughput localized routes.
    - `locales/en.po`, `locales/it.po`: Multi-language message catalogs.
    - `scripts/compile.js`: Pre-test script compiling catalogs to `.smo`.
    - `tests/server.test.js`: Benchmark and integration tests.
  - `.github/workflows/ci.yml`: Extends CI matrix to run tests across reference examples.
- **Verification Commands**:
  - Python: `cd examples/python-fastapi && make compile && pytest tests/`
  - Rust: `cargo test --manifest-path examples/rust-cli/Cargo.toml`
  - Fastify: `cd examples/js-fastify && npm install && npm test`

---

### 6.3 Plan 022: GNU Gettext-to-Verba Migration Ports (`examples/migration-*`)

- **Objective**: Provide working C99 GTK4 and terminal CLI reference implementations detailing practical migration from GNU Gettext to Verba.
- **Files to Create & Modify**:
  - `examples/migration-gtk-c/`:
    - `meson.build`: Links against `runtime/core` (`libverba.a` compiled from `runtime/core/Makefile` or Meson subproject), uses `meson i18n` to extract GtkBuilder `.ui` files to `po/messages.pot`, and adds a `custom_target` running `verba compile po/*.po -o locales/`.
    - `include/verba_gettext_compat.h`: Drop-in C macro shims for `_()`, `C_()`, `ngettext()`, mapping to `verba_resolve` with fallback to `msgid` if `g_app_catalog == NULL`.
    - `src/main.c`, `src/window.c`: Programmatic GTK4 UI with catalog initialization in `g_application_startup()` (`verba_load_file()`) and cleanup in `g_application_shutdown()` (`verba_free()`).
    - `src/window.ui`: GtkBuilder XML layout extracted via standard `meson i18n`.
    - `po/POTFILES.in`, `po/en.po`, `po/it.po`: Translation sources.
    - `README.md`: Step-by-step migration guide from `libintl` to `runtime/core`.
  - `examples/migration-cli/`:
    - `Makefile`: Demonstrates side-by-side targets (`make gettext` vs. `make verba`), compiling against `runtime/core/include/verba.h`.
    - `src/c/main.c`: POSIX C command-line tool with Gettext compatibility headers.
    - `src/rust/`: Side-by-side Rust port illustrating the modern CLI rewrite path using `runtime/rust`.
    - `README.md`: Makefile migration patterns and command line flag compatibility.
- **Verification Commands**:
  - `make -C runtime/core`
  - `cd examples/migration-gtk-c && meson setup build && ninja -C build test`
  - `make -C examples/migration-cli test`

---

### 6.4 Plan 023: Android Resource Bridge (`internal/extractor` & `cmd/verba`)

- **Objective**: Implement inbound Android XML extraction and outbound Mode A export with an explicit Mode B rejection gate.
- **Files to Create & Modify**:
  - `internal/extractor/android.go`: Streaming XML parser for `res/values/strings.xml` and `plurals.xml` mapping to PO entries.
  - `internal/exporter/android.go`: Outbound Android resource generator (`verba export --target android`) with Mode B validation check. If an entry is flagged with `#, mf2-format`, it halts compilation with `E_UNSUPPORTED_MF2`.
  - `cmd/verba/extract.go`: CLI discovery flag `--format=android`.
  - `cmd/verba/export.go`: Subcommand `verba export --target android -i locales/ -o res/`.
  - `internal/extractor/android_test.go`: Unit tests with golden `strings.xml` fixtures.
  - `internal/exporter/android_test.go`: Unit tests verifying valid Mode A export and asserting `E_UNSUPPORTED_MF2` rejection on Mode B catalogs.
- **Verification Commands**:
  - `go test -v ./internal/extractor -run TestAndroid`
  - `go test -v ./internal/exporter -run TestAndroid`

---

### 6.5 Plan 024: Native Kotlin/JVM Runtime & Android Reference Application (`runtime/kotlin` & `examples/android-app/`)

- **Objective**: Deliver a zero-parser JVM runtime reading `sMO` binaries directly from `ByteBuffer` and an Android reference application demonstrating instant in-memory locale switching in Jetpack Compose.
- **Files to Create & Modify**:
  - `runtime/kotlin/build.gradle.kts`: Multi-target JVM build configuration (JVM 11+, Android API 21+).
  - `runtime/kotlin/src/main/kotlin/dev/verba/VerbaCatalog.kt`: Core `ByteBuffer` reader implementing 32-byte header verification, 8-byte alignment assertions, and zero-allocation static lookups.
  - `runtime/kotlin/src/main/kotlin/dev/verba/Verba.kt`: Thread-safe active catalog singleton (`object Verba`) using `AtomicReference<VerbaCatalog>` for concurrent in-app language switching with fallback to `msgid`.
  - `runtime/kotlin/src/main/kotlin/dev/verba/XxHash64.kt`: Pure JVM 64-bit xxHash implementation matching Go and Rust hash parity.
  - `runtime/kotlin/src/main/kotlin/dev/verba/CldrEvaluator.kt`: Embedded 8-byte CLDR modulo bytecode interpreter for plural resolution.
  - `runtime/kotlin/src/main/kotlin/dev/verba/Ergonomics.kt`: Package-level `_()`, `_c()`, `_p()` Gettext helper functions delegating to `Verba`.
  - `runtime/kotlin/src/test/kotlin/dev/verba/VerbaCatalogTest.kt`: Test suite asserting parity against golden `sMO` binaries.
  - `examples/android-app/`:
    - `build.gradle.kts`: Android application scaffolding configuring `android.aaptOptions.noCompress "smo"` to preserve 8-byte alignment for direct `FileChannel.map` access.
    - `src/main/kotlin/dev/verba/example/MainActivity.kt`: Jetpack Compose UI with interactive language selector calling `Verba.setCatalog()`.
    - `src/main/assets/locales/en.smo`, `es.smo`, `it.smo`: Pre-compiled binary catalogs.
  - `.github/workflows/ci.yml`: Integrates `./gradlew :runtime:kotlin:test` into the CI test matrix.
- **Verification Commands**:
  - `./gradlew :runtime:kotlin:test`
