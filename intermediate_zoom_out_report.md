# Stage 8: Intermediate Zoom Out Review Report

**Target Document**: [`plans/README.md`](plans/README.md#L1-L91)  
**Context Documents**: [`docs/ideas/verba.md`](docs/ideas/verba.md), [`AGENTS.md`](AGENTS.md), [`zoom_out_report.md`](zoom_out_report.md), [`comprehension_report.md`](comprehension_report.md), [`critic_report.md`](critic_report.md)  
**Review Focus**: High-altitude simplicity, minimalism, YAGNI, architectural boundaries, and sanity-checking proposed Stage 5–7 remediations.

---

## Executive Summary

A skeptical architectural re-evaluation of [`plans/README.md`](plans/README.md#L1-L91) against the project intent ([`docs/ideas/verba.md`](docs/ideas/verba.md)) and findings from Stages 5, 6, and 7 confirms that the master implementation plan requires structural synchronization and strict YAGNI boundary enforcement.

Specifically:

1. **AI Drafting (Plan 019)**: Must be formally marked as **Deferred / Post-MVP** and decoupled from the core Go CLI. Crucially, the remedy must **not** introduce an over-engineered dynamic plugin framework into the core CLI in the MVP milestone.
2. **Systems Runtime Alignment (Plan 014 vs. 014b)**: Because both [`runtime/core`](runtime/core) (C99 `libverba`) and [`runtime/rust`](runtime/rust) (Rust crate) are already implemented and passing tests, the index must accurately reflect both runtimes in the table, Mermaid DAG, and the 5-runtime isomorphism test suite ([Plan 015](plans/015-cross-runtime-isomorphism-suite.md)).
3. **Graph Integrity & Cleanliness**: Prerequisites for wrapper actions ([Plan 017](plans/017-github-actions-ci-action.md)) and full-stack SSR samples ([Plan 018](plans/018-integration-samples-and-guides.md)) must be connected directly without cluttering the DAG with redundant transitive edges.
4. **Context without Bloat**: Orientation can be restored with a compact 2-sentence executive summary and metadata legend without duplicating spec definitions into an oversized glossary.

---

## Findings & Architectural Evaluations

### 🔴 Blocker: Enforce Core CLI Invariant on Plan 019 without Introducing Plugin Architecture Overkill

- **Affected Scope**: [`plans/README.md` (lines 32, 66–67)](plans/README.md#L32) and [`plans/019-ai-translation-drafting-plugin.md`](plans/019-ai-translation-drafting-plugin.md).
- **YAGNI / Architectural Analysis**:
  - Plan 019 currently schedules `verba translate --draft` directly inside the Go CLI (`internal/translate`, `internal/cli`) with REST/Gemini API dependencies.
  - This breaches [`docs/ideas/verba.md` (line 83)](docs/ideas/verba.md#L83) (_"Built-in AI Translation in Core CLI — Why: Kept strictly as an optional plugin for later to keep the core toolchain deterministic, fast, offline-capable, and free from external API dependencies"_).
  - **Skeptical Check on Proposed Remedies**: Certain remediations proposed building an extensible CLI plugin architecture or dedicated action. Designing a plugin subsystem in MVP to support a Post-MVP feature is classic YAGNI over-engineering.
- **Simplicity Rationale & Recommended Remedy**:
  - Change Plan 019's status in `plans/README.md` to `POST-MVP / DEFERRED`.
  - Reframe its scope to an external standalone script/tooling example (e.g. `examples/ai-translation-drafting/` or standalone CI action) rather than modifying the core `verba` binary or engineering a dynamic plugin system.
  - Disconnect Plan 019 from the core CLI MVP dependency graph.

---

### 🔴 Blocker: Reconcile Systems Runtime Inventory and Isomorphism Test Scope (Plan 014 & 014b)

- **Affected Scope**: [`plans/README.md` (lines 26–28, 57–61, 82–83)](plans/README.md#L26-L28).
- **YAGNI / Architectural Analysis**:
  - The plan index contains severe cross-referencing contradictions:
    - Row 26 links `014-rust-core-and-wasm-reader.md` but titles it `Native C Core Reader (libverba & C-FFI)`.
    - Row 27 lists `014b` (`Rust Zero-Copy Runtime Crate`).
    - Mermaid diagram line 57 designates `P14` as `Plan 014: Rust Core & Wasm Reader` and omits `P14b` entirely.
    - Row 28 lists dependencies for Plan 015 as `011-014`, and line 83 claims Plan 015 validates _"all 4 runtime implementations"_.
  - Both [`runtime/core`](runtime/core) (C99 `libverba.a`/`dylib`) and [`runtime/rust`](runtime/rust) (Rust crate `verba`) already exist and are marked `DONE`.
- **Simplicity Rationale & Recommended Remedy**:
  - Update Mermaid: Rename `P14` to `Plan 014: Native C Core Reader (libverba)`, add node `P14b["Plan 014b: Rust Runtime Crate"]`, with edges `P11 --> P14b` and `P14b --> P15`.
  - Update Table: Align row 015 dependency to `011-014b`.
  - Update Dependency Note 83 to state: _"Cross-runtime isomorphism tests require all 5 runtime implementations (Go, TS/JS, Python, C, Rust) to verify bit-for-bit identical output."_
  - Plan 014 file link: Update table row 26 to link to `plans/014-c-core-reader-and-ffi.md` (or maintain the link cleanly after file rename).

---

### 🟡 Major: Correct Direct CI and SSR Prerequisites without Transitive Clutter

- **Affected Scope**: [`plans/README.md` (lines 30–31, 64–65)](plans/README.md#L30-L31).
- **YAGNI / Architectural Analysis**:
  - **Plan 017 (`verba-action`)**: The table specifies `Depends on: 005, 010` and Mermaid shows `P10 --> P17`. However, `verba-action` validates the full lifecycle (`verba check` and `verba compile`). It directly requires the AOT compiler ([Plan 009](plans/009-cldr-bytecode-and-smo-compiler.md)) and static checker ([Plan 010](plans/010-static-contract-checker-cli.md)). Adding upstream transitive dependencies like 005, 007, 008 to the Mermaid chart would introduce visual clutter.
  - **Plan 018 (`End-to-End SSR Samples`)**: The table specifies `Depends on: 011, 016`, but full-stack SSR hydration explicitly requires the TS/JS runtime ([Plan 012](plans/012-typescript-javascript-runtime.md)), Go runtime ([Plan 011](plans/011-go-runtime-zero-alloc.md)), and web framework bindings ([Plan 016](plans/016-web-framework-integrations.md)). Mermaid currently shows only `P16 --> P18`.
- **Simplicity Rationale & Recommended Remedy**:
  - Keep the DAG clean and minimal by specifying immediate direct dependencies:
    - For Plan 017: Set table dependencies to `009, 010` and add Mermaid edge `P09 --> P17` alongside `P10 --> P17`.
    - For Plan 018: Set table dependencies to `011, 012, 016` and add Mermaid edges `P11 --> P18` and `P12 --> P18` (or route through `P16` if `P16` strictly encapsulates `P11` and `P12`).

---

### 🟡 Major: Re-Align Critical Path Priorities (Differentiate Core from Ecosystem)

- **Affected Scope**: [`plans/README.md` (lines 13–32)](plans/README.md#L13-L32).
- **YAGNI / Architectural Analysis**:
  - Currently, 17 out of 20 plans are labeled `P1`. Downstream ecosystem integrations ([Plan 016 Web Frameworks](plans/016-web-framework-integrations.md), [Plan 017 CI Action](plans/017-github-actions-ci-action.md), and [Plan 018 SSR Samples](plans/018-integration-samples-and-guides.md)) share the exact same `P1` priority as the core compiler, golden binary generator, and runtime readers.
  - Priority flattening obscures the MVP critical path: the core engine must achieve bit-for-bit isomorphism and zero-allocation performance before web framework wrappers are prioritized.
- **Simplicity Rationale & Recommended Remedy**:
  - Reserve `P1` strictly for Phase 1 (Toolchain/Compiler) and Phase 2 (Zero-Parser Runtimes & Isomorphism).
  - Demote Phase 3 ecosystem tasks (Plans 016, 017, 018) to `P2`.

---

### 🟡 Major: Correct Binary Alignment Technical Description in Dependency Note 004

- **Affected Scope**: [`plans/README.md` (line 74)](plans/README.md#L74).
- **YAGNI / Architectural Analysis**:
  - Dependency note 74 states: _"- 004 requires 002: The golden binary generator must adhere to the 32-byte alignment and Little-Endian invariants codified in AGENTS.md."_
  - This is technically inaccurate. As defined in [`AGENTS.md` Rule 2](AGENTS.md#L11-L20) and [`docs/specs/data_model_and_format.md`](docs/specs/data_model_and_format.md), the **primary header is strictly 32 bytes**, while all sub-tables, hash index arrays, and 64-bit integer values align to **8-byte boundaries** (`offset % 8 === 0`). Asserting "32-byte alignment" for internal structures risks incorrect padding calculations.
- **Simplicity Rationale & Recommended Remedy**:
  - Update note 74 to:
    _- **004 requires 002:** The golden binary generator must adhere to the 32-byte primary header, 8-byte sub-table alignment (`offset % 8 === 0`), and Little-Endian invariants codified in AGENTS.md._

---

### 🟢 Nit: Provide High-Level Context and Metadata Legend without Glossary Bloat

- **Affected Scope**: [`plans/README.md` (lines 1–12)](plans/README.md#L1-L12).
- **YAGNI / Architectural Analysis**:
  - Stage 6 highlighted that `plans/README.md` dives immediately into a table without defining Verba or defining the priority/effort metadata.
  - However, embedding an exhaustive glossary defining CLDR, MF2, Gettext, AST, and SSR in the master plan index would introduce unnecessary noise and duplicate existing specifications.
- **Simplicity Rationale & Recommended Remedy**:
  - Add a concise 2-sentence executive summary under the main heading defining Verba as an Ahead-of-Time compiled, zero-parser localization engine, with links to [`docs/intent/verba_intent.md`](docs/intent/verba_intent.md) and [`AGENTS.md`](AGENTS.md).
  - Add a 2-line metadata legend explaining `Priority` (P1 = Critical Path, P2 = Ecosystem/Tooling) and `Effort` (S = Small, M = Medium, L = Large).

---

### 🟢 Nit: Hyperlink Architecture Decision Records and Reconcile Plan 018 Mermaid Label

- **Affected Scope**: [`plans/README.md` (lines 65, 89–91)](plans/README.md#L65).
- **YAGNI / Architectural Analysis**:
  - Plain text references in `Findings Considered and Rejected` (`ADR-001`, `ADR-002`, `ADR-004`, `verba.md`) should be clickable relative links per project documentation guidelines.
  - Mermaid node `P18` label (`Full-Stack SSR Samples`) should match the table title (`End-to-End Integration Samples & Zero-Flicker SSR`).
- **Simplicity Rationale & Recommended Remedy**:
  - Convert ADR mentions into relative markdown links to [`docs/decisions/`](docs/decisions).
  - Align Mermaid label `P18` with table row 018.

---

### Conclusion

The remedies identified across Stages 5, 6, and 7 successfully restore architectural integrity to `plans/README.md` provided they are implemented with strict minimalism:

- **Do not build a speculative dynamic plugin framework** to accommodate Plan 019; mark AI drafting as Post-MVP/deferred.
- **Synchronize Plan 014 (C) and Plan 014b (Rust)** across the table, graph, and Plan 015 notes to accurately reflect the working codebase.
- **Fix direct dependency gaps** for Plan 017 and 018 without introducing redundant transitive edges.
- **Add concise orientation** without inflating the document into an redundant glossary.
