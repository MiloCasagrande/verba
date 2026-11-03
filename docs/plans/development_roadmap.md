# Verba: Development Roadmap

> **A language layer for your software. Words, everywhere.**

This roadmap outlines the phased execution of the Verba project, moving from the toolchain and binary compiler to multi-runtime libraries and verification.

---

## Phase 1: Toolchain & Data Foundation (`verba` CLI)

_Objective: Build the cross-compiled Go CLI, the extraction engine, and the binary compiler._

- [x] **Task 1.1: Binary Protocol & Decision Matrix Layout (`sMO`).** Finalize the 32-byte 8-byte-aligned binary header (`VERB` magic bytes), Little-Endian layout, and compact CLDR modulo bytecode structs ([ADR-002](../decisions/0002-smo-binary-format-decision-trees.md), [ADR-004](../decisions/0004-isomorphic-runtime-canonical-cldr.md)).
- [x] **Task 1.2: Go CLI Scaffolding & Cross-Compilation.** Initialize the `verba` CLI project structure in Go with a cross-compilation pipeline (GoReleaser + Zig) and batched Tree-sitter Cgo bindings.
- [x] **Task 1.3: Tree-sitter AST Extraction Engine.** Implement extraction for Go, JS/TS, and Python with configurable markers, context (`msgctxt`), translator comments (`#.`), and latent variable declarations (`vars: [...]`).
- [x] **Task 1.4: Dual-Mode POT/PO Generator & Synchronizer.** Implement `verba init` and `verba merge` to manage standard Gettext plurals (Mode A) and Unicode MF2 envelopes with `#, mf2-format` (Mode B).
- [x] **Task 1.5: MF2 Compiler & Zero-Collision Invariant.** Implement `verba compile` to parse LDML 45+ MF2 syntax, verify 100% hash collision freedom, compile CLDR modulo bytecode, and emit optimized `sMO` binaries with interned string deduplication.
- [x] **Task 1.6: Static Contract Checker (`verba check`).** Implement compile-time validation asserting all MF2 variables across PO files match source code call-sites.
- [x] **Task 1.7: Toolchain Test Suite.** Verify roundtrip extraction, POT generation, and `sMO` compilation against test source projects.

---

## Phase 2: Universal Zero-Parser Runtimes & Empirical Benchmarking

_Objective: Implement native and compiled client/server runtimes, verify bit-for-bit isomorphism, and benchmark native vs Rust/Wasm._

- [x] **Task 2.1: Canonical CLDR Bytecode Evaluator.** Implement the lightweight modulo condition matcher for cardinal and ordinal rules.
- [x] **Task 2.2: JavaScript/TypeScript Runtime (Node.js & Browser).** Implement the zero-parser native client library (<5KB minified/gzipped) using `BigUint64Array` over 8-byte-aligned buffers with BiDi isolation.
- [x] **Task 2.3: Go Runtime (Zero-Allocation).** Implement the native Go reader using streaming hashing (`xxhash.Digest` / stack buffers) and zero-copy memory mapping (`mmap`).
- [x] **Task 2.4: Python Runtime.** Implement the native typed Python reader with `memoryview` binary slicing.
- [x] **Task 2.5: Rust/C Core Reference Reader (`libverba`).** Implement the zero-copy Rust/C reader for C-like languages and WebAssembly compilation.
- [x] **Task 2.6: Empirical Benchmark (Native vs. Rust/Wasm).** Measure native JS vs Rust-Wasm in the browser and native Go/Python vs C-FFI to select the fastest implementation per ecosystem.
- [x] **Task 2.7: Safe Fallback Pipeline.** Implement 3-tier resolution (Active Locale $\rightarrow$ Parent Locale $\rightarrow$ In-Code Raw String + Parameter Replacer).
- [x] **Task 2.8: Cross-Runtime Isomorphism Verification Suite.** Build an automated test runner that executes identical test cases across Go, Python, and JS to assert bit-identical UTF-8 string output.

---

## Phase 3: Ecosystem & Framework Integrations

_Objective: Seamless integration into modern full-stack workflows._

- [x] **Task 3.1: Web Framework Integrations.** Provide plugins/middlewares for React/Next.js, Vue/Nuxt, and Go `html/template` / templ.
- [x] **Task 3.2: CI/CD GitHub Action.** Publish `verba-action` to automate string extraction and check for missing translations during PRs.
- [x] **Task 3.3: Developer Guides & Integration Samples.** Create example full-stack projects showing Go/SSR + Browser hydration with zero flicker.
- [ ] **Task 3.4: Optional AI Translation Plugin.** Implement optional `verba translate --draft` CI plugin for automated MF2 drafting.

---

## Phase 4: Hardening & Production Release

_Objective: Performance validation and public release._

- [ ] **Task 4.1: Performance Benchmarking.** Measure $O(1)$ lookup latency, memory consumption, and binary file size against standard gettext and ICU.
- [ ] **Task 4.2: Public Documentation & RFC Launch.** Prepare public documentation, release packages on npm, Go package index, and PyPI.

---

## Phase 5: Website, Ecosystem Expansion & Mobile

_Objective: Official documentation website, standalone reference implementations, GNU Gettext migration bridges, and Android/Kotlin mobile support._

- [ ] **Task 5.1: Unified Documentation Website (Plan 020).** Build single Astro 7.4+ project hosting marketing landing page and Starlight documentation with Open Props 1.7+ design tokens and interactive Svelte 5 components (`LanguageTabs.svelte`, `PluralPlayground.svelte`).
- [ ] **Task 5.2: Lean Standalone Reference Examples (Plan 021).** Implement standalone, fully runnable reference projects for Python FastAPI, Rust Clap CLI, and Node.js Fastify.
- [ ] **Task 5.3: GNU Gettext Migration Reference Ports (Plan 022).** Implement drop-in replacement reference projects for C99 GNOME GTK4 (`libverba.a`) and dual POSIX C / Rust CLI tools.
- [ ] **Task 5.4: Android XML Resource Bridge & Rejection Gate (Plan 023).** Implement inbound extraction of Android XML strings/plurals to PO and outbound export to Android XML with strict `E_UNSUPPORTED_MF2` compile-time rejection gate for Mode B MF2 entries.
- [ ] **Task 5.5: Native Kotlin Runtime & Android Compose Reference (Plan 024).** Implement zero-parser JVM/Kotlin reader with pure `XxHash64`, embedded CLDR modulo evaluator, thread-safe `object Verba` singleton registry, and Jetpack Compose sample app with uncompressed asset mapping.
