# Verba Implementation Plans & Roadmap (`docs/plans`)

> **A language layer for your software. Words, everywhere.**
>
> Verba is a cross-runtime, zero-parser localization engine combining GNU Gettext developer ergonomics (`.po` catalogs) with Ahead-of-Time compiled Unicode MessageFormat 2.0 (MF2) and CLDR rules in an 8-byte aligned binary format (`sMO`). See [`docs/intent/verba_intent.md`](../intent/verba_intent.md) and [`AGENTS.md`](../../AGENTS.md).

## Overview

This directory preserves both the strategic phased milestone roadmap and the tactical sprint execution plans for building Verba.

- **Strategic Roadmap**: [`development_roadmap.md`](./development_roadmap.md) outlines high-level multi-phase milestones (Toolchain, Universal Runtimes, Framework Integrations, and Hardening).
- **Execution Plans**: Individual plan documents (`001` through `019`) define self-contained tasks for autonomous executors with exact verification criteria and dependency constraints.

These plans are written for autonomous executor subagents with zero prior context. Execute in the order below unless dependencies specify otherwise. Each executor must read the assigned plan fully before starting, honor its STOP conditions, run all verification commands, and update its status row upon completion.

---

## Execution Order & Status

| Plan                                                     | Title                                                           | Priority | Effort | Depends on    | Status              |
| :------------------------------------------------------- | :-------------------------------------------------------------- | :------- | :----- | :------------ | :------------------ |
| **[001](001-git-init-and-gitignore.md)**                 | Initialize Git Repository and Baseline .gitignore               | P1       | S      | —             | DONE                |
| **[002](002-agents-rules-contract.md)**                  | Establish Project Rules and Agent Contract (AGENTS.md)          | P1       | S      | 001           | DONE                |
| **[003](003-ci-workflow-baseline.md)**                   | Establish GitHub Actions CI Workflow Baseline                   | P2       | S      | 001           | DONE                |
| **[004](004-smo-golden-binary-fixture.md)**              | sMO Golden Binary Fixture and Test Vector Generator             | P1       | M      | 001, 002      | DONE                |
| **[005](005-go-cli-scaffolding-cross-compile.md)**       | Scaffolding Go CLI Project and Cross-Compilation Harness        | P1       | M      | 001, 002      | DONE                |
| **[006](006-config-and-discovery-engine.md)**            | Configuration and Discovery Engine (verba.config.json)          | P1       | M      | 005           | DONE                |
| **[007](007-treesitter-ast-extractor.md)**               | Tree-sitter AST Extraction Engine (Go, JS/TS, Python)           | P1       | L      | 006           | DONE                |
| **[008](008-dual-mode-po-envelope-sync.md)**             | Dual-Mode PO/POT Envelope & Catalog Sync (init/merge)           | P1       | M      | 007           | DONE                |
| **[009](009-cldr-bytecode-and-smo-compiler.md)**         | CLDR Modulo Bytecode & sMO Binary Compiler (compile)            | P1       | L      | 004, 008      | DONE                |
| **[010](010-static-contract-checker-cli.md)**            | Static Contract Checker (verba check)                           | P2       | M      | 007, 008      | DONE                |
| **[011](011-go-runtime-zero-alloc.md)**                  | Go Zero-Allocation Runtime Reader                               | P1       | M      | 004, 009      | DONE                |
| **[012](012-typescript-javascript-runtime.md)**          | TypeScript/JavaScript Zero-Parser Runtime (<5KB)                | P1       | M      | 004, 011      | DONE                |
| **[013](013-python-runtime-memoryview.md)**              | Python Zero-Parser Runtime (memoryview)                         | P1       | M      | 004, 011      | DONE                |
| **[014](014-rust-core-and-wasm-reader.md)**              | Native C Core Reader (libverba & C-FFI)                         | P1       | M      | 004, 011      | DONE                |
| **[014b](014b-rust-runtime-crate.md)**                   | Rust Zero-Copy Runtime Crate                                    | P1       | M      | 004, 011      | DONE                |
| **[015](015-cross-runtime-isomorphism-suite.md)**        | Cross-Runtime Isomorphism Suite & Empirical Benchmarks          | P1       | L      | 011-014b      | DONE                |
| **[016](016-web-framework-integrations.md)**             | Web Framework Integrations & Template Bindings                  | P2       | M      | 011, 012      | DONE                |
| **[017](017-github-actions-ci-action.md)**               | GitHub Actions CI Action (verba-action)                         | P2       | S      | 009, 010      | DONE                |
| **[018](018-integration-samples-and-guides.md)**         | End-to-End Integration Samples & Zero-Flicker SSR               | P2       | M      | 011, 012, 016 | DONE                |
| **[019](019-ai-translation-drafting-plugin.md)**         | AI Translation Drafting Sample / Plugin                         | P2       | M      | 008, 010      | POST-MVP / DEFERRED |
| **[020](020-unified-documentation-website.md)**          | Unified Documentation Website (Astro 7.4+ & Starlight)          | P2       | L      | 018           | TODO                |
| **[021](021-expanded-standalone-reference-examples.md)** | Lean Standalone Reference Examples (FastAPI, Rust CLI, Fastify) | P2       | M      | 011-014b      | TODO                |
| **[022](022-gettext-to-verba-migration-ports.md)**       | Real-World GNU Gettext Migration Ports (GTK4 Desktop & CLI)     | P2       | M      | 014, 014b     | TODO                |
| **[023](023-declarative-ui-and-xml-extraction.md)**      | Android Declarative UI and XML Extraction Bridge                | P1       | M      | 008, 009      | TODO                |
| **[024](024-kotlin-runtime-and-android-reference.md)**   | Native Kotlin Runtime & Android Compose Reference               | P1       | L      | 004, 009, 023 | TODO                |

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
    P18 --> P20["Plan 020: Unified Docs Website"]
    P11 --> P21["Plan 021: Standalone Reference Examples"]
    P12 --> P21
    P13 --> P21
    P14b --> P21
    P14 --> P22["Plan 022: GNU Gettext Migration Ports"]
    P14b --> P22
    P08 --> P23["Plan 023: Android XML Extraction Bridge"]
    P09 --> P23
    P04 --> P24["Plan 024: Native Kotlin Runtime & Android"]
    P09 --> P24
    P23 --> P24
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
- **014b requires 004 & 011:** Rust runtime crate mirrors the validated Go zero-allocation runtime semantics and parses sMO binaries against the Plan 004 golden fixture.
- **015 requires 011-014b:** Cross-runtime isomorphism tests require all 5 runtime implementations (Go, TS/JS, Python, C, Rust) to verify bit-for-bit identical output.
- **016 requires 011 & 012:** Web framework bindings require stable Go and TypeScript runtimes for SSR hydration adapters.
- **017 requires 009 & 010:** GitHub Action wraps the Go CLI binary distribution, compilation, and static contract checker.
- **018 requires 011, 012, 016:** End-to-End integration samples demonstrate full-stack SSR across Go backend and client framework bindings.
- **020 requires 018:** Website documentation integrates real-world usage guides, quickstarts, and verified code examples from earlier integration samples.
- **021 requires 011, 012, 013, 014b:** Standalone reference examples demonstrate practical integration with the native Go, JS/TS, Python, and Rust runtimes.
- **022 requires 014, 014b:** GNU Gettext migration examples link directly to the native C99 core (`runtime/core`) and Rust crate (`runtime/rust`).
- **023 requires 008, 009:** Android resource XML extraction and Mode A export build on PO envelope sync and CLDR compilation logic.
- **024 requires 004, 009, 023:** Native Kotlin runtime reads golden `sMO` binaries and complements the Android XML resource bridge for modern mobile apps.

---

## Findings Considered and Rejected

- **Pure Code Generation without Binary (`.go`/`.ts` output):** Rejected during architectural ideation. Dynamic binary deployments (`.smo`) are essential to preserve decoupled translation delivery without recompiling host binaries ([ADR-002](../decisions/0002-smo-binary-format-decision-trees.md), [`verba.md`](../ideas/verba.md)).
- **Client-Side Heavy ICU/MF2 Parser Bundles:** Rejected. Exceeds bundle size budgets and causes SSR hydration mismatches across browser engines ([ADR-004](../decisions/0004-isomorphic-runtime-canonical-cldr.md)).
- **Runtime Expression Strings / Custom PEL:** Rejected in favor of official Unicode MF2 syntax pre-compiled into Ahead-of-Time jump matrices ([ADR-001](../decisions/0001-po-envelope-with-mf2-syntax.md), [ADR-002](../decisions/0002-smo-binary-format-decision-trees.md)).
