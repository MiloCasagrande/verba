# Verba Implementation Plans & Roadmap (`docs/plans`)

> **A language layer for your software. Words, everywhere.**
>
> Verba is a cross-runtime, zero-parser localization engine combining GNU Gettext developer ergonomics (`.po` catalogs) with Ahead-of-Time compiled Unicode MessageFormat 2.0 (MF2) and CLDR rules in an 8-byte aligned binary format (`sMO`). See [`docs/intent/verba_intent.md`](../intent/verba_intent.md) and [`AGENTS.md`](../../AGENTS.md).

## Overview

This directory preserves both the strategic phased milestone roadmap and the tactical sprint execution plans for building and hardening Verba.

- **Strategic Roadmap**: [`development_roadmap.md`](./development_roadmap.md) outlines high-level multi-phase milestones (Toolchain, Universal Runtimes, Framework Integrations, Core Hardening, AST Extraction Upgrade, Ecosystem Expansion, and Post-MVP Horizon).
- **Execution Plans**: Individual plan documents (`001` through `041`) define self-contained tasks for autonomous executors with exact verification criteria and dependency constraints.

These plans are written for autonomous executor subagents with zero prior context. Execute in the order below unless dependencies specify otherwise. Each executor must read the assigned plan fully before starting, honor its STOP conditions, run all verification commands, and update its status row upon completion.

---

## Execution Order & Status

| Plan                                                                  | Title                                                                                | Priority | Effort | Depends on    | Status              |
| :-------------------------------------------------------------------- | :----------------------------------------------------------------------------------- | :------- | :----- | :------------ | :------------------ |
| **[001](001-git-init-and-gitignore.md)**                              | Initialize Git Repository and Baseline .gitignore                                    | P1       | S      | —             | DONE                |
| **[002](002-agents-rules-contract.md)**                               | Establish Project Rules and Agent Contract (AGENTS.md)                               | P1       | S      | 001           | DONE                |
| **[003](003-ci-workflow-baseline.md)**                                | Establish GitHub Actions CI Workflow Baseline                                        | P2       | S      | 001           | DONE                |
| **[004](004-smo-golden-binary-fixture.md)**                           | sMO Golden Binary Fixture and Test Vector Generator                                  | P1       | M      | 001, 002      | DONE                |
| **[005](005-go-cli-scaffolding-cross-compile.md)**                    | Scaffolding Go CLI Project and Cross-Compilation Harness                             | P1       | M      | 001, 002      | DONE                |
| **[006](006-config-and-discovery-engine.md)**                         | Configuration and Discovery Engine (verba.config.json)                               | P1       | M      | 005           | DONE                |
| **[007](007-treesitter-ast-extractor.md)**                            | Tree-sitter AST Extraction Engine (Go, JS/TS, Python)                                | P1       | L      | 006           | DONE                |
| **[008](008-dual-mode-po-envelope-sync.md)**                          | Dual-Mode PO/POT Envelope & Catalog Sync (init/merge)                                | P1       | M      | 007           | DONE                |
| **[009](009-cldr-bytecode-and-smo-compiler.md)**                      | CLDR Modulo Bytecode & sMO Binary Compiler (compile)                                 | P1       | L      | 004, 008      | DONE                |
| **[010](010-static-contract-checker-cli.md)**                         | Static Contract Checker (verba check)                                                | P2       | M      | 007, 008      | DONE                |
| **[011](011-go-runtime-zero-alloc.md)**                               | Go Zero-Allocation Runtime Reader                                                    | P1       | M      | 004, 009      | DONE                |
| **[012](012-typescript-javascript-runtime.md)**                       | TypeScript/JavaScript Zero-Parser Runtime (<5KB)                                     | P1       | M      | 004, 011      | DONE                |
| **[013](013-python-runtime-memoryview.md)**                           | Python Zero-Parser Runtime (memoryview)                                              | P1       | M      | 004, 011      | DONE                |
| **[014](014-rust-core-and-wasm-reader.md)**                           | Native C Core Reader (libverba & C-FFI)                                              | P1       | M      | 004, 011      | DONE                |
| **[014b](014b-rust-runtime-crate.md)**                                | Rust Zero-Copy Runtime Crate                                                         | P1       | M      | 004, 011      | DONE                |
| **[015](015-cross-runtime-isomorphism-suite.md)**                     | Cross-Runtime Isomorphism Suite & Empirical Benchmarks                               | P1       | L      | 011-014b      | DONE                |
| **[016](016-web-framework-integrations.md)**                          | Web Framework Integrations & Template Bindings                                       | P2       | M      | 011, 012      | DONE                |
| **[017](017-github-actions-ci-action.md)**                            | GitHub Actions CI Action (verba-action)                                              | P2       | S      | 009, 010      | DONE                |
| **[018](018-integration-samples-and-guides.md)**                      | End-to-End Integration Samples & Zero-Flicker SSR                                    | P2       | M      | 011, 012, 016 | DONE                |
| **[025](025-repo-hygiene-and-toolchain-alignment.md)**                | Restore Ignored Benchmark/Fixture Sources & Align Go/CI Toolchain (`DX-01`)          | P1       | S      | 001, 004, 015 | DONE                |
| **[026](026-ci-pipeline-and-isomorphism-verification.md)**            | Expand CI Pipeline, Compiler Isomorphism & React Render Tests (`TEST-01`)            | P1       | M      | 003, 015, 025 | DONE                |
| **[027](027-harden-smo-bounds-checking-all-runtimes.md)**             | Harden sMO Binary Bounds Checking Across Go, C, and Rust (`BUG-01`)                  | P1       | M      | 026           | DONE                |
| **[028](028-locale-fallback-cycle-guard-and-c-rust-parity.md)**       | Guard Locale Fallback Chains & Add C/Rust Fallback Traversal (`SEC-01`)              | P1       | M      | 027           | TODO                |
| **[029](029-cli-io-error-propagation-and-path-security.md)**          | Propagate CLI I/O Errors, Sanitize Paths & Support Config Flags/Env (`BUG-02`)       | P1       | M      | 026           | TODO                |
| **[030](030-js-packaging-buffer-alignment-and-ssr-hydration.md)**     | Decouple React Root Export, Realign Node Buffers & Fix SSR Hydration (`BUG-03`)      | P1       | M      | 028           | TODO                |
| **[031](031-deterministic-named-parameter-resolution.md)**            | Fix Multi-Parameter Named Argument Ordering Across Compiler & Runtimes (`BUG-05`)    | P1       | M      | 028, 030      | TODO                |
| **[032](032-persist-hash-seed-and-guard-64kb-offsets.md)**            | Persist Hash Collision Seed in sMO Header & Guard 64KB Offsets (`BUG-06`)            | P1       | M      | 031           | TODO                |
| **[033](033-cldr-bytecode-category-encoding-and-vm.md)**              | Encode Target Category in 8-Byte CLDR Bytecode & Pure Bytecode VM (`ARCH-01`)        | P1       | L      | 032           | TODO                |
| **[034](034-extractor-plural-context-markers-and-checker.md)**        | Support Plural `_n` & Contextual `_p` Markers, Call-Site `vars` & Checker (`BUG-07`) | P2       | M      | 029           | TODO                |
| **[035](035-c-runtime-alloc-reentrancy-and-json-runner.md)**          | Fix C Runtime `verba_resolve_alloc`, Ring Buffer & JSON Runner (`BUG-08`)            | P2       | S      | 031           | TODO                |
| **[036](036-go-middleware-locale-funcmap-and-header-bounds.md)**      | Make Go HTTP Middleware `FuncMap` Locale-Aware & Bound Headers (`BUG-09`)            | P2       | S      | 028           | TODO                |
| **[037](037-multidimensional-mf2-matrices-and-number-formatting.md)** | Implement Multidimensional MF2 Jump Matrices & `:number` Formatting (`ARCH-02`)      | P2       | L      | 031, 033      | TODO                |
| **[038](038-mmap-loading-and-zero-alloc-parameterized-hotpath.md)**   | Implement Zero-Copy `mmap` Loading in Go/Python & Zero-Alloc `AppendT` (`PERF-01`)   | P2       | M      | 031           | TODO                |
| **[039](039-reconcile-specs-and-roadmap-docs.md)**                    | Reconcile Specifications, ADRs, Roadmap & Guides with Codebase (`DOCS-01`)           | P2       | S      | 029, 032, 033 | TODO                |
| **[040](040-ast-lexer-extraction-engine-upgrade.md)**                 | Upgrade JS/TS/JSX & Python Extractor to Structured AST/Token Parsers (`DIR-03`)      | P1       | L      | 034           | TODO                |
| **[020](020-unified-documentation-website.md)**                       | Unified Documentation Website (Astro 7.4+ & Starlight) (`DIR-02`)                    | P2       | L      | 018, 039      | TODO                |
| **[021](021-expanded-standalone-reference-examples.md)**              | Lean Standalone Reference Examples (FastAPI, Rust CLI, Fastify) (`DIR-02`)           | P2       | M      | 033, 037      | TODO                |
| **[022](022-gettext-to-verba-migration-ports.md)**                    | Real-World GNU Gettext Migration Ports (GTK4 Desktop & CLI) (`DIR-02`)               | P2       | M      | 033, 035      | TODO                |
| **[023](023-declarative-ui-and-xml-extraction.md)**                   | Android Declarative UI and XML Extraction Bridge (`DIR-02`)                          | P1       | M      | 034, 040      | TODO                |
| **[024](024-kotlin-runtime-and-android-reference.md)**                | Native Kotlin Runtime & Android Compose Reference (`DIR-02`)                         | P1       | L      | 023, 033      | TODO                |
| **[019](019-ai-translation-drafting-plugin.md)**                      | AI Translation Drafting Sample / Plugin                                              | P2       | M      | 008, 010      | POST-MVP / DEFERRED |
| **[041](041-ota-signed-manifest-and-worker-loader.md)**               | Over-The-Air Signed Manifest Pipeline & Dedicated Web Worker Loader (`DIR-01`)       | P2       | L      | 030, 032, 033 | POST-MVP / DEFERRED |

_Status values: `TODO` | `IN PROGRESS` | `DONE` | `POST-MVP / DEFERRED` | `BLOCKED` (with reason) | `REJECTED` (with reason)_  
_Priority: `P1` = Critical path (toolchain & core runtimes) | `P2` = Ecosystem, CI & tooling_  
_Effort: `S` = Small (<1 day) | `M` = Medium (1–3 days) | `L` = Large (>3 days / multi-component)_

---

## Dependency Graph

```mermaid
flowchart TD
    P01["Plan 001: Git Init & .gitignore"] --> P02["Plan 002: AGENTS.md Contract"]
    P01 --> P03["Plan 003: CI Workflow Baseline"]
    P02 --> P04["Plan 004: sMO Golden Binary Fixture"]
    P02 --> P05["Plan 005: Go CLI Scaffolding"]
    P05 --> P06["Plan 006: Config & Discovery Engine"]
    P06 --> P07["Plan 007: Tree-sitter AST Extractor"]
    P07 --> P08["Plan 008: Dual-Mode PO Envelope & Sync"]
    P04 --> P09["Plan 009: CLDR Bytecode & sMO Compiler"]
    P08 --> P09
    P07 --> P10["Plan 010: Static Contract Checker"]
    P08 --> P10
    P09 --> P11["Plan 011: Go Zero-Alloc Runtime"]
    P04 --> P11
    P11 --> P12["Plan 012: TS/JS Runtime (<5KB)"]
    P11 --> P13["Plan 013: Python Runtime (memoryview)"]
    P11 --> P14["Plan 014: Native C Core Reader (libverba)"]
    P11 --> P14b["Plan 014b: Rust Runtime Crate"]
    P11 --> P15["Plan 015: Isomorphism & Benchmarks"]
    P12 --> P15
    P13 --> P15
    P14 --> P15
    P14b --> P15
    P11 --> P16["Plan 016: Web Framework Integrations"]
    P12 --> P16
    P09 --> P17["Plan 017: GitHub Actions CI Action"]
    P10 --> P17
    P11 --> P18["Plan 018: End-to-End SSR Samples"]
    P12 --> P18
    P16 --> P18
    P15 --> P25["Plan 025: Repo Hygiene & Toolchain (DX-01)"]
    P25 --> P26["Plan 026: CI & Isomorphism Suite (TEST-01)"]
    P26 --> P27["Plan 027: Harden sMO Bounds Checking (BUG-01)"]
    P27 --> P28["Plan 028: Fallback Cycle Guard & Parity (SEC-01)"]
    P26 --> P29["Plan 029: CLI I/O & Path Security (BUG-02)"]
    P28 --> P30["Plan 030: JS Packaging, Buffer & SSR (BUG-03)"]
    P28 --> P31["Plan 031: Named Parameter Ordering (BUG-05)"]
    P30 --> P31
    P31 --> P32["Plan 032: Persist Hash Seed & 64KB Guard (BUG-06)"]
    P32 --> P33["Plan 033: CLDR Bytecode VM (ARCH-01)"]
    P29 --> P34["Plan 034: Plural/Context Markers & Checker (BUG-07)"]
    P31 --> P35["Plan 035: C Alloc, Ring Buffer & Runner (BUG-08)"]
    P28 --> P36["Plan 036: Go Middleware Locale FuncMap (BUG-09)"]
    P31 --> P37["Plan 037: Multi-Dim MF2 & Number Format (ARCH-02)"]
    P33 --> P37
    P31 --> P38["Plan 038: Zero-Copy mmap & AppendT (PERF-01)"]
    P29 --> P39["Plan 039: Reconcile Specs & Docs (DOCS-01)"]
    P32 --> P39
    P33 --> P39
    P34 --> P40["Plan 040: Structured AST/Lexer Extractor (DIR-03)"]
    P18 --> P20["Plan 020: Unified Docs Website (DIR-02)"]
    P39 --> P20
    P33 --> P21["Plan 021: Standalone Reference Examples (DIR-02)"]
    P37 --> P21
    P33 --> P22["Plan 022: GNU Gettext Migration Ports (DIR-02)"]
    P35 --> P22
    P34 --> P23["Plan 023: Android XML Extraction Bridge (DIR-02)"]
    P40 --> P23
    P23 --> P24["Plan 024: Native Kotlin Runtime & Android (DIR-02)"]
    P33 --> P24
    P30 -.-> P41["Plan 041: OTA Manifest & Worker (DIR-01 Deferred)"]
    P33 -.-> P41
```

### Dependency Notes

- **002 requires 001:** Version control must be active before committing the agent contract and creating symlinks.
- **003 requires 001:** Git must be initialized before setting up GitHub Actions workflows.
- **004 requires 002:** The golden binary generator must adhere to the 32-byte primary header, 8-byte sub-table alignment (`offset % 8 === 0`), and Little-Endian invariants codified in `AGENTS.md`.
- **005 requires 002:** Go module creation and CLI command scaffolding must follow the naming, directory, and verification conventions in `AGENTS.md`.
- **006 requires 005:** Configuration loading requires the Go workspace initialized in Plan 005.
- **007 requires 006:** Extraction needs project boundary discovery, markers, and glob filters.
- **008 requires 007:** PO catalog generation serializes messages extracted from AST call-sites.
- **009 requires 004 & 008:** The Ahead-of-Time compiler compiles parsed PO catalogs into the 8-byte aligned `sMO` format validated against the Plan 004 golden fixture.
- **010 requires 007 & 008:** Static checking cross-references extracted AST call-sites against PO entries.
- **011 requires 004 & 009:** Go runtime parses compiled `sMO` binaries and evaluates embedded CLDR modulo bytecode.
- **012, 013, 014, 014b require 011:** TS/JS, Python, C, and Rust runtimes mirror the validated Go zero-allocation runtime semantics and test vectors.
- **015 requires 011-014b:** Cross-runtime isomorphism tests require all 5 runtime implementations (Go, TS/JS, Python, C, Rust) to verify bit-for-bit identical output.
- **016 requires 011 & 012:** Web framework bindings require stable Go and TypeScript runtimes for SSR hydration adapters.
- **017 requires 009 & 010:** GitHub Action wraps the Go CLI binary distribution, compilation, and static contract checker.
- **018 requires 011, 012, 016:** End-to-End integration samples demonstrate full-stack SSR across Go backend and client framework bindings.
- **025 (`DX-01`) requires 001, 004, 015:** Must run FIRST before any other plan so `.gitignore` no longer hides `bench*` and `testdata/fixtures/bidi.smo`, restoring `cargo test --all-targets` and clean worktree checkouts.
- **026 (`TEST-01`) requires 003, 015, 025:** Expands GitHub Actions CI across all 5 runtimes and adds `verba compile` isomorphism roundtrips once all fixtures and benchmarks are tracked by Plan 025.
- **027 (`BUG-01`) requires 026:** Bounds-checking tests across Go, C, and Rust rely on the multi-runtime CI harness established in Plan 026.
- **028 (`SEC-01`) requires 027:** Locale fallback hop-limit guards and C/Rust fallback chain traversal build directly on the bounds-checked catalog readers in Plan 027.
- **029 (`BUG-02`) requires 026:** CLI I/O error propagation, path traversal sanitization, and flag/env configuration are verified by the Go test suite in CI.
- **030 (`BUG-03`/`04`) requires 028:** JS `VerbaRuntime` multi-locale routing and SSR hydration build on the multi-catalog lookup semantics refined in Plan 028.
- **031 (`BUG-05`) requires 028 & 030:** Deterministic alphabetical variable indexing across compiler and all 5 runtimes touches the same runtime entry-resolution paths hardened in Plans 028 and 030.
- **032 (`BUG-06`) requires 031:** Persisting the 16-bit hash collision seed in header bytes `10..12` and enforcing 64KB string-pool offset checks builds on the compiler pipeline updated in Plan 031.
- **033 (`ARCH-01`) requires 032:** Bit-packing `TargetCategory`, `FlagNegate`, and `FlagOrGroup` into byte 0 of the 8-byte CLDR instruction and replacing hardcoded language switches in all 5 runtimes builds on the binary compiler and fixture generator updated in Plan 032.
- **034 (`BUG-07`) requires 029:** Extractor support for `_n` plural / `_p` contextual markers, call-site `{ vars: [...] }`, and `{var}` checker extraction builds on the hardened CLI and config pipeline from Plan 029.
- **035 (`BUG-08`) requires 031:** C `verba_resolve_alloc` dynamic length retry, `verba_resolve` 4-slot thread-local ring buffer, and `runner.c` nested JSON parsing build on the C parameter resolution changes in Plan 031.
- **036 (`BUG-09`) requires 028:** Go HTTP middleware `FuncMapWithLocale`/`FuncMapFromContext` and bounded `Accept-Language` parsing build on Go `Runtime.T` multi-locale lookup from Plan 028.
- **037 (`ARCH-02`) requires 031 & 033:** Multidimensional MF2 Cartesian jump matrices (`EntryTypeMultiDynamic = 0x03`) and `:number` formatting (`segType = 0x02`) extend the bytecode evaluator from Plan 033 and variable indexer from Plan 031.
- **038 (`PERF-01`) requires 031:** Zero-copy `mmap` catalog loading in Go/Python and zero-allocation `Catalog.AppendT` build on the Go/Python parameter resolution paths updated in Plan 031.
- **039 (`DOCS-01`) requires 029, 032, 033:** Specification and guide reconciliation documents the finalized binary header (`hash_seed`), 24B locale table entry, bit-packed CLDR bytecode, and CLI flags from Plans 029, 032, and 033.
- **040 (`DIR-03`) requires 034:** Structured lexical/AST extraction for JS/TS/JSX and Python preserves all marker, plural (`_n`), context (`_p`), and `vars: [...]` contracts defined in Plan 034.
- **020–024 (`DIR-02`) require 033–040:** The documentation website, reference examples, GNU Gettext migration ports, and Android/Kotlin runtime build on top of the hardened compiler, pure CLDR bytecode VM, and upgraded AST extractor.
- **019 & 041 (`DIR-01`) are `POST-MVP / DEFERRED`:** Deferred to a future horizon after Phase 4a/4b and Phase 5 (`DIR-02`) are complete.

---

## Findings Considered and Rejected

- **Pure Code Generation without Binary (`.go`/`.ts` output):** Rejected during architectural ideation. Dynamic binary deployments (`.smo`) are essential to preserve decoupled translation delivery without recompiling host binaries ([ADR-002](../decisions/0002-smo-binary-format-decision-trees.md), [`verba.md`](../ideas/verba.md)).
- **Client-Side Heavy ICU/MF2 Parser Bundles:** Rejected. Exceeds bundle size budgets and causes SSR hydration mismatches across browser engines ([ADR-004](../decisions/0004-isomorphic-runtime-canonical-cldr.md)).
- **Runtime Expression Strings / Custom PEL:** Rejected in favor of official Unicode MF2 syntax pre-compiled into Ahead-of-Time jump matrices ([ADR-001](../decisions/0001-po-envelope-with-mf2-syntax.md), [ADR-002](../decisions/0002-smo-binary-format-decision-trees.md)).
- **CGO Tree-sitter Dependency in `verba` CLI:** Rejected for `DIR-03` (`Plan 040`). Adding C-based `go-tree-sitter` grammars would break `CGO_ENABLED=0` single-binary cross-compilation (`scripts/build_dist.sh`); pure-Go state-machine lexers and recursive-descent call/JSX parsers achieve AST-grade precision without sacrificing zero-CGO portability.
