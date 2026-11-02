# Stage 5: Initial Zoom Out Review Report

**Target Document**: `plans/README.md` (lines 1..91)  
**Context Reference**: `docs/ideas/verba.md`  
**Review Focus**: High-altitude simplicity, minimalism, YAGNI, architecture viability, system boundaries, and codebase reuse.

---

## Executive Summary

An architectural audit of [`plans/README.md`](plans/README.md#L1-L91) against the core philosophy and product concept in [`docs/ideas/verba.md`](docs/ideas/verba.md) reveals high overall conceptual alignment in the core binary and zero-parser runtime strategy. However, there are significant architectural discrepancies, YAGNI scope creep regarding AI translation in the core CLI, dependency graph desynchronization around the native systems runtimes (C vs. Rust), and missing prerequisites in the CI action pipeline.

---

## Findings

### 🔴 Blocker: Core CLI Scope Creep & YAGNI Violation in Plan 019 (AI Translation)

- **Observation & Affected Scope**: [`plans/README.md` (lines 32, 66–67)](plans/README.md#L32) and [`plans/019-ai-translation-drafting-plugin.md`](plans/019-ai-translation-drafting-plugin.md#L1-L12).
  - Plan 019 schedules `verba translate --draft` directly as a core CLI command with internal REST/Gemini API dependencies (`internal/translate`, `internal/cli`).
  - This directly violates the core non-negotiable architectural boundary established in [`docs/ideas/verba.md` (line 83)](docs/ideas/verba.md#L83):
    > **Not Doing (and Why)**: _Built-in AI Translation in Core CLI — Why: Kept strictly as an optional plugin for later to keep the core toolchain deterministic, fast, offline-capable, and free from external API dependencies and vendor lock-in._
  - Furthermore, [`docs/ideas/verba.md` (lines 69–74)](docs/ideas/verba.md#L69-L74) explicitly defines AI translation as **What's Out (Post-MVP)**.
- **Impact / Technical Risk**:
  - Compromises the core toolchain's offline-first, zero-network, deterministic execution model.
  - Introduces premature LLM vendor dependencies and API maintenance burden into the core binary before foundational runtime verification is finalized.
- **Actionable Recommendation**:
  - Remove Plan 019 from the core CLI implementation table and dependency graph in `plans/README.md`.
  - Relegate AI drafting to an external post-MVP CI plugin/script or separate repo tool, preserving the core Go CLI as a standalone, deterministic compiler and extractor.

---

### 🟡 Major: Architectural Desynchronization and Systems Runtime Redundancy (Plan 014 vs. 014b)

- **Observation & Affected Scope**: [`plans/README.md` (lines 26–28, 57–61, 82–83)](plans/README.md#L26-L28).
  - **Naming & Content Mismatch**: Table line 26 links `014-rust-core-and-wasm-reader.md` but titles it `Native C Core Reader (libverba & C-FFI)`, while the Mermaid diagram (line 57) names it `Plan 014: Rust Core & Wasm Reader`. The underlying file implements C99 `libverba`.
  - **Omission in Graph**: Plan 014b (`014b-rust-runtime-crate.md`) was introduced as a parallel Rust crate but is entirely absent from the Mermaid dependency graph.
  - **Count Discrepancy in Verification**: Dependency note line 83 states: _`015 requires 011-014: Cross-runtime isomorphism tests require all 4 runtime implementations`_, even though there are now 5 runtimes (Go, JS, Python, C, Rust).
  - **Over-Engineering**: [`docs/ideas/verba.md` (line 29, 63)](docs/ideas/verba.md#L29) originally called for a single reference reader (`libverba`) for C-like languages. Maintaining two distinct systems runtimes (C99 `libverba` and pure Rust `runtime/rust`) creates unnecessary dual maintenance in the core engine.
- **Impact / Technical Risk**:
  - Executor subagents face contradictory instructions regarding file paths, titles, and dependencies.
  - Isomorphism testing (Plan 015) is decoupled from Plan 014b.
- **Actionable Recommendation**:
  - Reconcile Plan 014 and 014b in `plans/README.md`: rename `014-rust-core-and-wasm-reader.md` to accurately reflect its C99 scope, or consolidate into a single Rust core exposing C-FFI (`cdylib`).
  - Add Plan 014b to the Mermaid dependency graph and update note 83 to accurately reference all target runtimes.

---

### 🟡 Major: Incomplete Prerequisites in Plan 017 (GitHub Actions CI Action)

- **Observation & Affected Scope**: [`plans/README.md` (lines 30, 64)](plans/README.md#L30).
  - The table specifies `Depends on: 005, 010`, and the Mermaid diagram routes only `P10 --> P17`.
  - However, Plan 017 (`verba-action`) is specified to execute the full CI verification lifecycle: source AST extraction, POT/PO catalog synchronization checks (`verba merge`), static contract validation (`verba check`), and AOT binary compilation (`verba compile`).
- **Impact / Technical Risk**:
  - An executor attempting Plan 017 after only 005 and 010 would encounter a CLI without extraction (007), synchronization (008), or binary compilation (009), causing execution failure.
- **Actionable Recommendation**:
  - Correct the dependency specification for Plan 017 in `plans/README.md` to `008, 009, 010` (or `009, 010`), ensuring the CLI pipeline is fully implemented before building the wrapper GitHub Action.

---

### 🟢 Nit: Dependency Drift in Plan 018 and Priority Flattening

- **Observation & Affected Scope**: [`plans/README.md` (lines 29–31, 65)](plans/README.md#L29-L31).
  - **Dependency Inconsistency**: Table line 31 lists Plan 018 dependencies as `011, 016`, whereas [`plans/018-integration-samples-and-guides.md` (line 28)](plans/018-integration-samples-and-guides.md#L28) explicitly requires `011, 012, 016` (as it validates full-stack hydration between Go and JS/TS).
  - **Flattened Priorities**: Almost all downstream tasks (web framework bindings 016, CI action 017, sample apps 018) are marked as `P1`, obscuring the natural precedence between Phase 2 core runtimes and Phase 3 ecosystem integrations.
- **Impact / Technical Risk**:
  - Minor scheduling ambiguity during autonomous subagent execution.
- **Actionable Recommendation**:
  - Update Plan 018 dependencies in the table to `011, 012, 016`.
  - Re-align priorities so that Phase 3 ecosystem items (016, 017, 018) are marked `P2`, keeping `P1` reserved for foundational compiler and runtime deliverables.
