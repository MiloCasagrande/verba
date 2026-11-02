# Consolidated Review Report: `plans/README.md`

**Target Document**: [`plans/README.md`](plans/README.md#L1-L91) (lines 1..91)  
**Context Reference**: [`docs/ideas/verba.md`](docs/ideas/verba.md), [`AGENTS.md`](AGENTS.md)  
**Review Rubrics Executed**: Stage 5 (Initial Zoom Out), Stage 6 (Comprehension Test), Stage 7 (Critic Review), Stage 8 (Intermediate Zoom Out)

---

## Executive Summary

A multi-stage adversarial review was conducted across [`plans/README.md`](plans/README.md#L1-L91) using autonomous reviewer subagents evaluating architectural minimalism, comprehensibility, structural layout, and copy accuracy.

The review confirmed that the core progression from toolchain extraction to zero-parser runtimes is conceptually sound. However, the master execution index suffers from:

1. **Scope Creep & Invariant Breach**: Plan 019 places AI translation inside the core CLI, contradicting the zero-external-dependency, offline-first rule established in [`docs/ideas/verba.md`](docs/ideas/verba.md#L83).
2. **Graph & Inventory Desynchronization**: Plan 014 (C Core) and Plan 014b (Rust) are inconsistent across the table, Mermaid DAG, and Plan 015 verification scope.
3. **Context Gaps**: New executor agents and readers lack an opening definition of what Verba is and what the table metadata signifies.
4. **Prerequisite Omissions**: Direct dependencies for wrapper actions (Plan 017) and full-stack SSR samples (Plan 018) are incomplete in the Mermaid chart and notes.

---

## Consolidated Action Items by Priority

### 🔴 Blockers

#### 1. Decouple Plan 019 (AI Translation) from Core CLI and Mark as Deferred / Post-MVP

- **Affected Sections**: Line 32 (Table row 019), Lines 66–67 (Mermaid edges `P08 --> P19`, `P10 --> P19`).
- **Issue**: Plan 019 schedules `verba translate --draft` directly into the core Go CLI with internal REST/Gemini API dependencies (`internal/translate`, `internal/cli`). [`docs/ideas/verba.md` line 83](docs/ideas/verba.md#L83) explicitly designates AI translation as **"Not Doing (and Why)"** for the core toolchain to maintain deterministic, offline-first execution, and lines 69–74 classify it as **Post-MVP**.
- **Action**:
  - Update Plan 019 in `plans/README.md` to status `POST-MVP / DEFERRED`.
  - Reframe its scope to an external standalone sample script or CI action (e.g., `examples/ai-translation-drafting/`), not a core CLI subcommand.
  - Disconnect Plan 019 from the core CLI MVP dependency graph without introducing an over-engineered dynamic plugin subsystem.

#### 2. Reconcile Systems Runtimes (Plan 014 vs. 014b) Across Graph, Table, and Plan 015 Verification

- **Affected Sections**: Lines 26–28 (Table rows 014, 014b, 015), Lines 57–61 (Mermaid lines for P14/P15), Lines 82–83 (Dependency note 015).
- **Issue**:
  - Table line 26 links `014-rust-core-and-wasm-reader.md` but titles it `Native C Core Reader (libverba & C-FFI)`.
  - Table line 27 lists `014b-rust-runtime-crate.md`, but Plan 014b is completely missing from the Mermaid diagram.
  - Mermaid line 57 mislabels `P14` as `Plan 014: Rust Core & Wasm Reader`.
  - Dependency note 83 claims Plan 015 validates "all 4 runtime implementations", whereas there are 5 runtimes in the codebase (Go, TS/JS, Python, C Core, Rust).
- **Action**:
  - In Mermaid: label `P14["Plan 014: Native C Core Reader (libverba)"]`, add `P14b["Plan 014b: Rust Runtime Crate"]`, with edges `P11 --> P14b` and `P14b --> P15`.
  - In Table: update Plan 015 dependency to `011-014b`.
  - In Dependency Notes: update line 83 to specify that Plan 015 validates all 5 target runtimes (Go, TS/JS, Python, C, Rust).

#### 3. Add Contextual Overview and Intent Definition to `plans/README.md`

- **Affected Sections**: Lines 1–6 (Introduction).
- **Issue**: The document states it is written for "autonomous executor subagents with zero prior context," but immediately opens with an execution table without defining what Verba is or linking to the system specifications.
- **Action**:
  - Insert a 2–3 sentence executive overview under the title defining Verba as an Ahead-of-Time compiled, zero-parser internationalization engine combining GNU Gettext and Unicode MessageFormat 2.0 (MF2).
  - Add explicit links to [`docs/intent/verba_intent.md`](docs/intent/verba_intent.md) and [`AGENTS.md`](AGENTS.md).

---

### 🟡 Major Issues

#### 4. Correct Direct Prerequisites for Plan 017 (`verba-action`) and Plan 018 (SSR Samples)

- **Affected Sections**: Lines 30–31 (Table rows 017, 018), Lines 64–65 (Mermaid edges).
- **Issue**:
  - Table row 017 states `Depends on: 005, 010`, but Mermaid shows only `P10 --> P17`. Because `verba-action` compiles `.smo` binaries and verifies full catalog sync, it directly requires the compiler (Plan 009) and contract checker (Plan 010).
  - Table row 018 lists `Depends on: 011, 016`, but Plan 018's specification requires `011, 012, 016` (full-stack SSR requires the TypeScript/JavaScript runtime as well as Go). Mermaid shows only `P16 --> P18`.
- **Action**:
  - For Plan 017: set table dependencies to `009, 010` and add Mermaid edge `P09 --> P17` alongside `P10 --> P17`.
  - For Plan 018: update table dependencies to `011, 012, 016` and ensure edges accurately reflect direct dependencies.

#### 5. Document Missing Dependency Rationale Notes (Plans 014b, 016, 017, 018)

- **Affected Sections**: Lines 70–84 (`### Dependency Notes`).
- **Issue**: Section cuts off after Plan 015, leaving downstream plans without documented dependency rationale.
- **Action**:
  - Add rationale items for:
    - `014b requires 004 & 011`: Rust crate mirrors validated Go runtime semantics and golden binary vectors.
    - `016 requires 011 & 012`: Web framework adapters require Go and TS/JS runtime baselines.
    - `017 requires 009 & 010`: GitHub Action wraps CLI compilation and contract verification.
    - `018 requires 011, 012, 016`: Full-stack SSR samples demonstrate isomorphic hydration between Go backend and JS/TS frontend.

#### 6. Re-Align Critical Path Priorities (Demote Phase 3 Ecosystem Tasks to P2)

- **Affected Sections**: Lines 13–32 (Priority column in Table).
- **Issue**: 17 out of 20 plans are currently marked `P1`. Treating downstream web framework wrappers (016), GitHub Action (017), and sample apps (018) as `P1` obscures the MVP critical path (compiler, golden fixture, and zero-parser runtimes).
- **Action**:
  - Reserve `P1` strictly for foundational Phase 1 (Toolchain/Compiler) and Phase 2 (Core Zero-Parser Runtimes).
  - Demote Phase 3 ecosystem integration items (Plans 016, 017, 018) to `P2`.

#### 7. Correct Binary Alignment Invariant in Dependency Note 004

- **Affected Sections**: Line 74 (`- **004 requires 002:** The golden binary generator must adhere to the 32-byte alignment and Little-Endian invariants codified in AGENTS.md.`).
- **Issue**: The binary layout requires a strictly **32-byte primary header** and **8-byte sub-table alignment** (`offset % 8 === 0`), not "32-byte alignment" for sub-tables.
- **Action**:
  - Amend line 74 to: `- **004 requires 002:** The golden binary generator must adhere to the 32-byte primary header, 8-byte sub-table alignment (offset % 8 === 0), and Little-Endian invariants codified in AGENTS.md.`

#### 8. Add Metadata Legend for Table Columns (`Priority` and `Effort`)

- **Affected Sections**: Lines 11–12 (Table header and notes).
- **Issue**: Readers and executor subagents lack explicit definitions for `Priority` tiers (`P1`, `P2`) and `Effort` sizing (`S`, `M`, `L`).
- **Action**:
  - Add a concise legend beneath the status table:
    - `Priority`: `P1` = Critical path / core runtime; `P2` = Ecosystem / tooling integrations.
    - `Effort`: `S` = Small (<1 day); `M` = Medium (1–3 days); `L` = Large (multi-component).

---

### 🟢 Nits

#### 9. Convert Plain-Text ADR Mentions into Relative Markdown Hyperlinks

- **Affected Sections**: Lines 89–91 (`## Findings Considered and Rejected`).
- **Issue**: Cites bare strings `(ADR-002, verba.md)`, `(ADR-004)`, and `(ADR-001, ADR-002)` without clickable links.
- **Action**:
  - Convert text citations into clickable relative links to `../docs/decisions/` and `../docs/ideas/verba.md`.

#### 10. Reconcile Plan 018 Mermaid Node Label with Table Title

- **Affected Sections**: Line 65 (`P16 --> P18["Plan 018: Full-Stack SSR Samples"]`).
- **Issue**: Label differs from Table row 018 title (`End-to-End Integration Samples & Zero-Flicker SSR`).
- **Action**:
  - Align Mermaid label to `P18["Plan 018: End-to-End SSR Samples"]`.

#### 11. Remove Column-Wide Bolding in Execution Table

- **Affected Sections**: Lines 13–32 (Table rows).
- **Issue**: Redundant double-bolding across both the `Plan` and `Title` columns impairs scanability.
- **Action**:
  - Keep bolding on plan numbers/links, but remove bolding from the descriptive title text.

---

## Traceability Matrix

| Raw Finding                                       | Stage      | Reviewer Lens                    | Consolidated Item | Action                                            |
| :------------------------------------------------ | :--------- | :------------------------------- | :---------------- | :------------------------------------------------ |
| Core CLI Scope Creep in Plan 019                  | Stage 5    | `egm-zoom-out`                   | 🔴 Item 1         | Move Plan 019 to Post-MVP / deferred              |
| Built-in AI Translation Invariant Breach          | Stage 7    | `egm-design`                     | 🔴 Item 1         | Decouple from core Go CLI binary                  |
| Enforce Invariant without Plugin Bloat            | Stage 8    | `egm-zoom-out`                   | 🔴 Item 1         | Mark Deferred; do not build dynamic plugin engine |
| Plan 014 vs. 014b Naming and Graph Omission       | Stage 5    | `egm-zoom-out`                   | 🔴 Item 2         | Reconcile C core and Rust crate                   |
| Plan 014 / 014b Identity Crisis & Node Confusions | Stage 6    | `egm-comprehension`              | 🔴 Item 2         | Sync table, graph, and Plan 015 notes             |
| Graph Desynchronization for 014b                  | Stage 7    | `egm-design`, `egm-structural`   | 🔴 Item 2         | Add node P14b and update 5-runtime count          |
| Systems Runtime Inventory Reconciled              | Stage 8    | `egm-zoom-out`                   | 🔴 Item 2         | Add P14b to graph and link accurately             |
| Missing Context Overview                          | Stage 6    | `egm-comprehension`              | 🔴 Item 3         | Add 2–3 sentence executive summary                |
| Context without Glossary Bloat                    | Stage 8    | `egm-zoom-out`                   | 🔴 Item 3         | Keep orientation concise; link specs              |
| Incomplete Prerequisites for Plan 017             | Stage 5    | `egm-zoom-out`                   | 🟡 Item 4         | Depend on 009 and 010                             |
| Missing Graph Predecessor Edges (017 & 018)       | Stage 7    | `egm-structural`                 | 🟡 Item 4         | Add missing edges to Mermaid chart                |
| Direct Dependencies without Transitive Clutter    | Stage 8    | `egm-zoom-out`                   | 🟡 Item 4         | Add immediate direct edges only                   |
| Incomplete Dependency Notes                       | Stage 7    | `egm-style`, `egm-structural`    | 🟡 Item 5         | Append missing notes for 014b, 016–019            |
| Priority Flattening across Phases                 | Stage 5    | `egm-zoom-out`                   | 🟡 Item 6         | Demote Phase 3 tasks to P2                        |
| Re-Align Critical Path Priorities                 | Stage 8    | `egm-zoom-out`                   | 🟡 Item 6         | Reserve P1 for core compiler & runtimes           |
| Binary Alignment Invariant Misstatement           | Stage 7    | `egm-design`                     | 🟡 Item 7         | Fix 32-byte header vs 8-byte sub-table alignment  |
| Correct Note 004 Alignment Description            | Stage 8    | `egm-zoom-out`                   | 🟡 Item 7         | Clarify 8-byte alignment rule                     |
| Undefined Table Metadata Conventions              | Stage 6    | `egm-comprehension`              | 🟡 Item 8         | Add Priority and Effort legend                    |
| Unlinked Architectural Decision Records           | Stage 6, 7 | `egm-comprehension`, `egm-style` | 🟢 Item 9         | Convert bare strings into Markdown links          |
| Plan 018 Title Drifts in Mermaid                  | Stage 6, 7 | `egm-comprehension`, `egm-style` | 🟢 Item 10        | Align Mermaid node text with table                |
| Heavy Typographic Bolding in Table                | Stage 7    | `egm-structural`                 | 🟢 Item 11        | Un-bold title column cells                        |
