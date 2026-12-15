# Verba: Development Roadmap

> **A language layer for your software. Words, everywhere.**

This roadmap outlines the phased execution of the Verba project, moving from the toolchain and binary compiler to multi-runtime libraries, core hardening, AST extraction upgrades, and ecosystem expansion.

---

## Phase 1: Toolchain & Data Foundation (`verba` CLI)

_Objective: Build the cross-compiled Go CLI, the extraction engine, and the binary compiler._

- [x] **Task 1.1: Binary Protocol & Decision Matrix Layout (`sMO`).** Finalize the 32-byte 8-byte-aligned binary header (`VERB` magic bytes), Little-Endian layout, and compact CLDR modulo bytecode structs ([ADR-002](../decisions/0002-smo-binary-format-decision-trees.md), [ADR-004](../decisions/0004-isomorphic-runtime-canonical-cldr.md)).
- [x] **Task 1.2: Go CLI Scaffolding & Cross-Compilation.** Initialize the `verba` CLI project structure in Go with a cross-compilation pipeline (GoReleaser + Zig) and pure-Go `CGO_ENABLED=0` portability.
- [x] **Task 1.3: Source Extraction Engine.** Implement extraction for Go, JS/TS, and Python with configurable markers, context (`msgctxt`), translator comments (`#.`), and latent variable declarations (`vars: [...]`).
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
- [x] **Task 2.8: Cross-Runtime Isomorphism Verification Suite.** Build an automated test runner that executes identical test cases across Go, Python, JS, C, and Rust to assert bit-identical UTF-8 string output.

---

## Phase 3: Ecosystem & Framework Integrations

_Objective: Seamless integration into modern full-stack workflows._

- [x] **Task 3.1: Web Framework Integrations.** Provide bindings and middlewares for React (`@verba/runtime/react`) and Go `net/http` + `html/template`.
- [x] **Task 3.2: CI/CD GitHub Action.** Publish `verba-action` to automate string extraction and check for missing translations during PRs.
- [x] **Task 3.3: Developer Guides & Integration Samples.** Create example full-stack projects showing Go/SSR + Browser hydration with zero flicker.

---

## Phase 4a: Verification Baseline & Core Hardening (Plans 025–039)

_Objective: Restore repository/CI hygiene first (`DX-01`, `TEST-01`), then harden binary safety, multi-runtime isomorphism, CLDR bytecode evaluation, and zero-copy performance across the entire stack._

- [x] **Task 4.1: Repository Hygiene & Toolchain Alignment (Plan 025 / `DX-01`).** Fix `.gitignore` (`bench*` and `*.smo` rules), generate `testdata/fixtures/bidi.smo` deterministically, track all 5 benchmark files, and align `.github/workflows/ci.yml` (`go-version: "1.27"`) and `scripts/run_ci_checks.sh`.
- [x] **Task 4.2: Multi-Runtime CI Pipeline & Compiler Isomorphism (Plan 026 / `TEST-01`).** Expand `.github/workflows/ci.yml` across Go, Node/TS, Python, C, and Rust; add `verba compile` `.po` $\rightarrow$ `.smo` roundtrip verification to `tests/verify_isomorphism.py` and real React rendering tests.
- [x] **Task 4.3: Binary Bounds Checking Across Runtimes (Plan 027 / `BUG-01`).** Enforce strict bounds validation on every sub-table offset, variable index, jump matrix slot, and string pool slice in Go, C, and Rust.
- [x] **Task 4.4: Locale Fallback Cycle Guard & C/Rust Parity (Plan 028 / `SEC-01`).** Bound `FallbackIdx` traversal to `len(locales)` hops with self-loop detection, implement fallback traversal in C and Rust, and fix multi-catalog fallback lookup in Go `Runtime.T` and JS `VerbaRuntime.t`.
- [x] **Task 4.5: CLI I/O Error Propagation & Path Sanitization (Plan 029 / `BUG-02`).** Propagate all filesystem errors in `verba`, sanitize locale codes and `localesDir` against path traversal, and add CLI flags/env overrides.
- [ ] **Task 4.6: JS Packaging, Buffer Alignment & SSR Example Hydration (Plan 030 / `BUG-03` & `BUG-04`).** Decouple React from `@verba/runtime` root entry, realign unaligned Node `Buffer` slices for `BigUint64Array`, and fix `/runtime.js` browser hydration in `examples/fullstack-ssr`.
- [ ] **Task 4.7: Deterministic Multi-Parameter Resolution (Plan 031 / `BUG-05`).** Enforce canonical alphabetical variable indexing in `verba compile` and remove the single-arg `"count"`/`"n"`/`"name"` override when multiple arguments are passed across all 5 runtimes.
- [ ] **Task 4.8: Persist Hash Seed & Guard 64KB Offsets (Plan 032 / `BUG-06`).** Store `uint16(hasher.Seed())` in `.smo` header bytes `10..12`, wire seeded `xxhash64` across all 5 runtimes, auto-set `FlagBiDiAuto` on RTL locales, and guard against >64KB `uint16` offset wrap-around.
- [ ] **Task 4.9: Pure 8-Byte CLDR Bytecode VM (Plan 033 / `ARCH-01`).** Bit-pack `TargetCategory`, `FlagNegate`, and `FlagOrGroup` into byte 0 of the 8-byte CLDR instruction, preserve decimal `OperandN` precision, and remove all hardcoded language switches from Go, JS, Python, Rust, and C.
- [ ] **Task 4.10: Plural/Contextual Extraction Markers & Checker Alignment (Plan 034 / `BUG-07`).** Support `_n` plural and `_p`/`tctx` contextual extraction signatures, parse call-site `{ vars: [...] }`, and match `{var}` placeholders in `verba check`. Also re-enable the default `_`, `_p`, `_n`, `_c` markers and `args` marker signatures that Plan 029 left out.
- [ ] **Task 4.11: C Runtime Dynamic Allocation, Ring Buffer & JSON Runner (Plan 035 / `BUG-08`).** Fix `verba_resolve_alloc` >1,024B truncation, add a 4-slot thread-local ring buffer to `verba_resolve`, and support nested JSON braces in `runtime/core/tests/runner.c`.
- [ ] **Task 4.12: Go Middleware Locale-Aware `FuncMap` & Bounded Headers (Plan 036 / `BUG-09`).** Add `FuncMapWithLocale`, `FuncMapFromContext`, and `Handler` middleware to `runtime/go/verba` and bound `parseAcceptLanguage` to 32 tags.
- [ ] **Task 4.13: Multidimensional MF2 Jump Matrices & `:number` Formatting (Plan 037 / `ARCH-02`).** Implement `EntryTypeMultiDynamic = 0x03` $N$-dimensional Cartesian jump matrices and `segType = 0x02` locale-aware `:number` formatting across the compiler and all 5 runtimes.
- [ ] **Task 4.14: Zero-Copy `mmap` Loading & Zero-Alloc `AppendT` (Plan 038 / `PERF-01`).** Implement `syscall.Mmap` in Go `LoadFile`, `mmap.mmap` in Python `Catalog.from_file`, stack-buffered parameter formatting, and `Catalog.AppendT`.
- [ ] **Task 4.15: Specification & Documentation Reconciliation (Plan 039 / `DOCS-01`).** Reconcile `docs/specs/`, `docs/decisions/`, and `docs/guides/` with the hardened binary layout, CLDR bytecode encoding, and runtime APIs.

---

## Phase 4b: Structured AST/Lexer Extraction Upgrade (Plan 040 / `DIR-03`)

_Objective: Upgrade JS/TS/JSX and Python source extraction from regex heuristics to structured pure-Go lexical/AST parsers while preserving `CGO_ENABLED=0` portability._

- [ ] **Task 4.16: Structured JS/TS/JSX & Python AST/Token Extraction (Plan 040 / `DIR-03`).** Replace regex scanning in `internal/extractor/` with dedicated pure-Go state-machine lexers and recursive-descent call/JSX parsers handling regex literals, nested `${...}` template expressions, `<T id="..." />` JSX elements, Python adjacent string concatenation, and keyword arguments.

---

## Phase 5: Website, Ecosystem Expansion & Mobile (Plans 020–024 / `DIR-02`)

_Objective: Official documentation website, standalone reference implementations, GNU Gettext migration bridges, and Android/Kotlin mobile support._

- [ ] **Task 5.1: Unified Documentation Website (Plan 020 / `DIR-02`).** Build single Astro 7.4+ project hosting marketing landing page and Starlight documentation with Open Props 1.7+ design tokens and interactive Svelte 5 components (`LanguageTabs.svelte`, `PluralPlayground.svelte`).
- [ ] **Task 5.2: Lean Standalone Reference Examples (Plan 021 / `DIR-02`).** Implement standalone, fully runnable reference projects for Python FastAPI, Rust Clap CLI, and Node.js Fastify.
- [ ] **Task 5.3: GNU Gettext Migration Reference Ports (Plan 022 / `DIR-02`).** Implement drop-in replacement reference projects for C99 GNOME GTK4 (`libverba.a`) and dual POSIX C / Rust CLI tools.
- [ ] **Task 5.4: Android XML Resource Bridge & Rejection Gate (Plan 023 / `DIR-02`).** Implement inbound extraction of Android XML strings/plurals to PO and outbound export to Android XML with strict `E_UNSUPPORTED_MF2` compile-time rejection gate for Mode B MF2 entries.
- [ ] **Task 5.5: Native Kotlin Runtime & Android Compose Reference (Plan 024 / `DIR-02`).** Implement zero-parser JVM/Kotlin reader with pure `XxHash64`, embedded CLDR modulo evaluator, thread-safe `object Verba` singleton registry, and Jetpack Compose sample app with uncompressed asset mapping.

---

## Post-MVP / Deferred Horizon (Plans 019 & 041)

_Objective: Deferred capabilities reserved for future post-MVP milestones._

- [ ] **Task 6.1: Optional AI Translation Plugin (Plan 019 — `POST-MVP / DEFERRED`).** Implement optional `verba translate --draft` CI plugin for automated MF2 drafting.
- [ ] **Task 6.2: Over-The-Air Signed Manifest Pipeline & Dedicated Web Worker Loader (Plan 041 / `DIR-01` — `POST-MVP / DEFERRED`).** Implement `verba manifest` with SHA-256 content-addressed filenames and Ed25519 signature verification alongside `@verba/runtime/worker`.
