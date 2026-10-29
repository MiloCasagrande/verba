# Verba: The Modern Gettext

> **A language layer for your software. Words, everywhere.**

_Verba_ (Latin for _words_, plural of _verbum_) is an isomorphic linguistic engine and modern successor to GNU Gettext.

---

## Problem Statement

How might we build a universal, high-precision successor to GNU Gettext that allows developers to author natural strings in any source language, while guaranteeing zero-flicker SSR hydration and modern Unicode MessageFormat 2 expressiveness across C, Rust, Go, Python, and the browser—without heavy runtime ICU dependencies?

---

## Recommended Direction: The High-Precision Systems Engine

Verba positions itself as the **universal modern replacement for GNU Gettext**. For over thirty years, Gettext has dominated systems and backend software due to its ergonomic brilliance: developers author natural sentences directly in code, translators exchange standard PO files, and runtime lookups use simple compiled binary tables (`.mo`). However, Gettext is fundamentally constrained: it only supports single-dimensional integer plurals, has zero awareness of grammatical gender or nuanced CLDR rules, and breaks in modern full-stack web applications where disparate client/server formatters cause Server-Side Rendering (SSR) hydration flickers.

Verba modernizes the entire stack while preserving Gettext's beloved workflow:

1. **Developer Experience:** Developers write natural strings in their language of choice (English, French, German, Japanese, etc.) using lightweight in-code markers with context and translator notes.
2. **Translation Standards:** Under the hood, Verba pairs standard GNU Gettext PO files with official **Unicode MessageFormat 2.0 (MF2)** syntax in a dual-mode envelope, fully compatible with existing CAT/TMS tools (Crowdin, Poedit, Lokalise).
3. **High-Performance Binary Format:** The compiler bakes translations into **`sMO` (Semantic MO)**—a 32-byte aligned, zero-copy, Little-Endian binary format with compile-time zero-collision guarantees and compact CLDR modulo bytecode (<128 bytes per locale).

### Toolchain & Runtime Architecture

- **`verba` CLI:** Implemented natively in **Go** and cross-compiled across target platforms (using GoReleaser + Zig for Cgo Tree-sitter bindings). It handles AST string extraction, POT generation, PO synchronization, compile-time zero-collision validation, contract checking, and binary compilation.
- **Universal Zero-Parser Runtimes:**
  - **C-like & Systems Languages (C, C++, Rust):** Implemented in **Rust/C** (`libverba`) as a zero-copy, sub-microsecond shared library / crate.
  - **Managed Languages (Go, Python, TypeScript/JS):** Implemented natively in each ecosystem for zero-dependency packaging (e.g. native Go with `mmap` and streaming hash; native JS <5KB using `BigUint64Array`).
  - **Empirical Performance Rule:** All implementations will be benchmarked against the Rust/C core. If the Rust/C core (or a compiled WebAssembly binary in the browser) measurably outperforms the native implementation in throughput and memory, the engine will adopt the compiled core via FFI/Wasm.

---

## Key Assumptions to Validate

- [ ] **PO + MF2 Interoperability in Translation Tooling:** Validate that major CAT/TMS platforms (Crowdin, Lokalise, Poedit) correctly handle `.po` files containing `#, mf2-format` flags and `.match` blocks without corrupting syntax during translation passes.
  - _Test:_ Create a synthetic PO test suite containing simple count plurals and complex MF2 selectors; import and export across Crowdin and Poedit to verify roundtrip fidelity.
- [ ] **Cross-Language Bit-for-Bit SSR Isomorphism:** Validate that Go SSR output and React/Vue client hydration produce 100% identical UTF-8 strings for floating-point numbers, grouping separators, and CLDR plural categories across English, French, Polish, and Arabic.
  - _Test:_ Run automated cross-runtime test runner asserting byte equality across Go, Python, and Node/Browser for identical inputs.
- [ ] **Zero-Allocation Hot-Path Performance:** Validate that Go streaming hash lookups (`xxhash.Digest` / stack buffers) and JS `BigUint64Array` lookups execute in under 100 nanoseconds with 0 heap allocations per lookup.
  - _Test:_ Go benchmarks (`go test -bench=. -benchmem`) comparing Verba against standard Gettext and `go-i18n`.
- [ ] **Native vs. Wasm/C-FFI Benchmark:** Measure whether a Rust-compiled WebAssembly module outperforms native TypeScript TypedArray slicing in modern browser V8/JSC engines.
  - _Test:_ Browser micro-benchmarks measuring 100k string lookups and interpolation passes.

---

## MVP Scope

### What’s In

1. **The Native Go CLI Toolchain (`verba`):**
   - Implemented in Go and cross-compiled.
   - Tree-sitter AST extraction for **Go, TypeScript/JavaScript, and Python**.
   - Configurable markers (`_`, `_p`, `_n`) and source locale profiling (non-English source code support).
   - Dual-mode POT/PO generator (standard Gettext plurals for 1D counts; Unicode LDML 45+ MF2 for multidimensional rules).
   - Compiler (`verba compile`) emitting 32-byte aligned, Little-Endian `sMO` binaries with compile-time zero-collision guarantees and compact CLDR modulo bytecode.
   - Static contract checker (`verba check`) verifying that all MF2 variables across PO files match source code call-sites.
2. **Universal Zero-Parser Runtimes:**
   - **Go Runtime:** Zero-allocation streaming hash, optional `mmap` zero-copy lookups.
   - **JavaScript/TypeScript Runtime:** Micro-library (<5KB gzipped), direct `ArrayBuffer` TypedArray views, zero external dependencies.
   - **Python Runtime:** Typed reader with `memoryview` zero-copy slicing.
   - **Rust/C Core Prototype (`libverba`):** Reference reader for C-like languages and Wasm benchmarks.
3. **Linguistic & Typographic Guardrails:**
   - Embedded canonical decimal and grouping number separators.
   - Automated Unicode BiDi isolation (`\u2068` / `\u2069`) for RTL locales (Arabic, Hebrew).
   - 3-tier safe fallback pipeline (Active Locale $\rightarrow$ Parent Locale $\rightarrow$ Raw Template Regex Interpolation).

### What’s Out (Post-MVP)

- Production C/C++ packaging distribution (planned for Phase 3 via `libverba` shared library).
- WebAssembly browser packaging (deferred until micro-benchmarks prove it outperforms native JS <5KB TypedArrays).
- AI translation agent plugin (planned as an optional CI add-on).
- Live CDN edge streaming / hot-reloading daemons.

---

## Not Doing (and Why)

- **Pure Code Generation (Emitting `.go`/`.ts` instead of `.smo`)** — _Why:_ Recompiling the entire application binary for every copy change or language addition breaks the core Gettext philosophy of decoupled translation deployments.
- **Full Client-Side ICU / MF2 Parsers** — _Why:_ Shipping megabyte-sized ICU parsers to the browser bloats client bundles and causes runtime version skew; Verba strictly computes decisions Ahead-of-Time in the compiler.
- **Autonomous Morphological Inflection of Base Words** — _Why:_ CLDR does not generate natural language word forms (e.g. inflecting French nouns). Translators provide the variants; Verba provides the deterministic rule routing.
- **Built-in AI Translation in Core CLI** — _Why:_ Kept strictly as an optional plugin for later to keep the core toolchain deterministic, fast, offline-capable, and free from external API dependencies and vendor lock-in.

---

## Open Questions

1. **Tree-sitter Go Cross-Compilation Pipeline:** Should the cross-compilation pipeline standardize on GoReleaser with `zig cc` or Dockerized musl toolchains to build Cgo dependencies across Darwin, Linux, and Windows?
2. **Wasm vs. Native JS Threshold:** At what dictionary size does a compiled Rust-Wasm binary overcome the JS-to-Wasm boundary call overhead compared to pure V8 `DataView` operations?
