# Unified Documentation Site, Reference Ecosystem, Gettext Migration Ports, and Declarative UI / Android Integration

- **Author:** @MiloCasagrande
- **Date:** 2026-11-02

## Overview

This feature establishes the Verba public web presence, expands standalone ecosystem reference implementations, provides concrete Gettext migration ports, and introduces full support for declarative UI, XML extraction, and the Android ecosystem (including a native Kotlin/Java runtime).

Specifically, it delivers:

1. **Astro + Svelte Web Platform (`website/`)**: A unified site hosting the marketing homepage at `/` and the Starlight documentation portal at `/docs/`, using `@astrojs/svelte` for interactive components and clean, manually maintained code snippets.
2. **Expanded Standalone Reference Projects (`examples/`)**: Fully runnable, CI-verified reference projects for Python (FastAPI), Rust (CLI), and JavaScript (Express & Fastify).
3. **Real-World Gettext-to-Verba Migration Ports**: Comprehensive migration reference implementations covering a C99 GNOME GTK4 desktop application and a C/Rust CLI tool.
4. **Declarative UI & XML Extraction Architecture**: Engine extensions for extracting translatable strings from GTK GtkBuilder XML, KDE/Qt `.ui` and QML files, and Android `strings.xml` resources.
5. **Android & Kotlin/JVM Ecosystem Integration**:
   - Inbound extraction from `res/values/strings.xml` and outbound export to localized Android XML for standard AAPT2 builds.
   - Native Kotlin/Java runtime reader (`runtime/kotlin` or `runtime/jvm`) operating over `sMO` binaries via `ByteBuffer`.
   - Gettext-style inline natural string ergonomics in Kotlin and Java source code (`_("natural string")`).

---

## Analysis & Architectural Decisions

### 1. Astro with Svelte Integration (`@astrojs/svelte`)

Astro provides first-class support for Svelte via `@astrojs/svelte`. Interactive widgets on the website (interactive demo components, translation playgrounds, and language switchers) will be authored as lightweight Svelte 5 components with minimal client-side hydration cost.

### 2. Manual Snippet Maintenance Over Transclusion

File transclusion with synthetic region tags (`// #region`) was rejected to prevent cluttering production example applications. Code in `examples/` remains clean and idiomatic. Documentation code snippets in Starlight markdown are maintained as targeted snippets, with CI linting verifying that documented symbols and routes exist in the reference implementations.

### 3. C99 GNOME GTK4 Reference Application

The GTK4 migration example (`examples/migration-gtk-c/`) builds its UI programmatically in C99 using standard GTK4 widget constructors. It provides Gettext-compatible macros wrapping `libverba` (`runtime/core`):

- `_("message_id")` $\rightarrow$ `verba_resolve(g_catalog, id, NULL, NULL)`
- `C_("context", "message_id")` $\rightarrow$ `verba_resolve(g_catalog, id, context, NULL)`
- `ngettext("msgid", "plural", n)` $\rightarrow$ plural modulo resolution via `libverba`

### 4. Declarative UI & XML Extraction Research

Expanding `verba extract` beyond Tree-sitter language ASTs requires structured XML/markup parsers:

- **GNOME / GTK (GtkBuilder XML)**:
  - Format: XML files with `.ui` extensions.
  - Attributes: `<property name="label" translatable="yes" comments="Translator note" context="cart">Add to Cart</property>`.
- **KDE / Qt**:
  - **Qt Designer (`.ui`)**: XML files containing `<item><property name="text"><string>Hello</string></property></item>`.
  - **QML (Qt Quick)**: Declarative JS-like syntax using `qsTr("Hello")`, `i18n("Hello")`, and `i18np("One item", "%1 items", count)`.

### 5. Android Ecosystem & Native Kotlin/Java Runtime

Android support requires a dual-track strategy bridging traditional Android build systems and Verba's zero-parser binary pipeline:

- **Dual Compilation & Target Interchange**:
  - `verba compile`: Compiles `.po` catalogs into 8-byte aligned `sMO` binaries for direct consumption by the Verba Kotlin runtime.
  - `verba export --target android`: Generates standard `res/values-{locale}/strings.xml` and `<plurals>` definitions for standard Android AAPT2 build pipelines.
- **Native Kotlin/Java Zero-Parser Runtime (`runtime/kotlin`)**:
  - Uses JVM `ByteBuffer` (supporting direct or memory-mapped buffers) to parse `sMO` binaries with zero heap allocations for static lookups.
  - Executes the embedded 8-byte CLDR modulo bytecode instructions for plural resolution without requiring runtime `java.text.MessageFormat` or ICU4J.
  - Bit-for-bit xxHash64 hash parity with Go, C, JS/TS, Python, and Rust.
- **Inline Natural String Ergonomics in Kotlin/Java**:
  - Maintains Gettext developer ergonomics: natural language strings in code (e.g. `_("Shopping Cart")`, `_p("One item", "%d items", count)`).
  - Tree-sitter AST extraction handles Kotlin (`.kt`) and Java (`.java`) calls.

---

## Goals vs. Non-Goals

### In-Scope Goals

- **Unified Web Application (`website/`)**: Single Astro 7.4+ + Starlight project hosting `/` (marketing) and `/docs/` (documentation).
- **Svelte Component Integration**: Interactive components authored with `@astrojs/svelte`.
- **Clean Code Snippets**: Snippets maintained inside markdown files; reference code in `examples/` remains free of artificial marker comments.
- **Expanded Reference Projects (`examples/`)**:
  - `examples/python-fastapi/` (FastAPI backend + `runtime/python`)
  - `examples/rust-cli/` (Clap CLI tool + `runtime/rust`)
  - `examples/js-express/` (Express server + `runtime/js`)
  - `examples/js-fastify/` (Fastify server + `runtime/js`)
  - `examples/android-app/` (Android sample app using Kotlin runtime)
- **Real-World Gettext Migration Ports**:
  - `examples/migration-gtk-c/`: C99 GTK4 desktop application using Meson build system.
  - `examples/migration-cli/`: Terminal tool demonstrating C and Rust Gettext migration.
- **Declarative UI Extractor Architecture**: XML/GtkBuilder/Qt/QML/Android XML parsing in `internal/extractor`.
- **Android Toolchain & Kotlin Runtime**: `res/values/strings.xml` extraction/export, Kotlin/Java AST extraction, and `runtime/kotlin` reader.

### Out-of-Scope Non-Goals

- **Code Transclusion Preprocessing**: No custom Vite file transclusion or region extraction tags.
- **Vue Integration**: Vue is excluded in favor of Svelte.
- **Full iOS Storyboard / Stringsdict XML**: Apple resource formats are deferred to a future phase.

---

## Alternatives Weighed

- **Raw File Transclusion with Named Regions**: Rejected. Adding `// #region` tags to production example code hurts readability and introduces noise.
- **Separate Subdomain Builds (`docs.verba.TLD` / `verba.TLD`)**: Rejected in favor of a unified Astro deployment serving the homepage at `/` and documentation at `/docs/`.
- **Relying Exclusively on AAPT2 XML for Android**: Rejected. A native Kotlin runtime reading `sMO` allows Android apps to perform dynamic Over-The-Air (OTA) translation loading, instant zero-restart locale switching, and shared Kotlin Multiplatform (KMP) logic.

---

## Staging & Implementation Roadmap

Implementation is sequenced into five tactical plans:

| Plan    | Title                                                                    | Priority | Effort | Depends on          | Deliverables                                                                                       |
| :------ | :----------------------------------------------------------------------- | :------- | :----- | :------------------ | :------------------------------------------------------------------------------------------------- |
| **020** | **Unified Astro & Svelte Documentation Website**                         | P2       | M      | 018                 | Astro 7.4+, Starlight, `@astrojs/svelte`, marketing landing page at `/`, docs portal at `/docs/`   |
| **021** | **Standalone Reference Examples (FastAPI, Rust CLI, Express, Fastify)**  | P2       | M      | 011, 012, 013, 014b | 4 standalone runnable projects with unit tests and CI integration                                  |
| **022** | **Gettext-to-Verba Migration Ports (GTK4 C Desktop & C/Rust CLI)**       | P2       | L      | 014, 014b, 021      | C99 GTK4 desktop app, C/Rust CLI tool, Meson/Make build scripts, migration guide                   |
| **023** | **Declarative UI & XML Extraction Engine (GtkBuilder, Qt/KDE, Android)** | P2       | L      | 007, 022            | XML parser for GtkBuilder `.ui`, Qt Designer `.ui`/QML, Android `strings.xml`, and outbound export |
| **024** | **Native Kotlin/JVM Runtime & Android Reference Application**            | P2       | L      | 004, 011, 023       | `runtime/kotlin` zero-parser reader, Kotlin/Java AST extraction, `examples/android-app/`           |
