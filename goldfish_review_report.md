# Goldfish Annotated Review Report

**Status:** resolved  
**Target:** [`plans/README.md`](plans/README.md) (`lines 1..91`)

## Prioritized Findings & AI Suggestions

### 1. Architectural Invariant Breach: Built-in CLI AI Translation Scheduled in Plan 019 [`egm-design`, `egm-zoom-out`] - Severity: 🔴 Blocker

- **Affected Scope:** [Lines 32, 66–67](plans/README.md#L32) (`Execution Order & Status`, `Dependency Graph`)
- **Discrepancy Description:** Plan 019 schedules AI translation directly into the core CLI as a native command (`verba translate --draft`). In [`docs/ideas/verba.md` line 83](docs/ideas/verba.md#L83), built-in AI translation is explicitly placed under **"Not Doing (and Why)"** to maintain an offline-first, zero-external-dependency, deterministic toolchain, and lines 69–74 classify it as **"What's Out (Post-MVP)"**.
- **Rationale:** Elevating AI translation to a primary CLI roadmap item violates core toolchain invariants and introduces premature external API dependencies.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Plan 019 should be marked as `POST-MVP / DEFERRED` in `plans/README.md`, disconnected from the core CLI MVP dependency graph, and framed as an optional standalone external sample or CI action rather than a core binary subcommand.
- _**Proposed Edit:**_
  - Location: Line 32 and Lines 66–67
  - Change:
    Update table row 019:

    ```markdown
    | **[019](019-ai-translation-drafting-plugin.md)** | AI Translation Drafting Sample / Plugin | P2 | M | 008, 010 | POST-MVP / DEFERRED |
    ```

    Remove edges `P08 --> P19` and `P10 --> P19` from the MVP Mermaid dependency graph.

---

### 2. Graph & Inventory Desynchronization: Systems Runtimes (Plan 014 vs. 014b) [`egm-design`, `egm-structural`, `egm-comprehension`, `egm-zoom-out`] - Severity: 🔴 Blocker

- **Affected Scope:** [Lines 26–28, 57–61, 82–83](plans/README.md#L26-L28) (`Execution Order & Status`, `Dependency Graph`, `Dependency Notes`)
- **Discrepancy Description:** Plan 014b (`014b-rust-runtime-crate.md`) is listed in the status table, but missing entirely from the Mermaid flowchart. Mermaid node `P14` is mislabeled `Plan 014: Rust Core & Wasm Reader` while Table row 014 is titled `Native C Core Reader (libverba & C-FFI)`. Row 015 specifies dependencies as `011-014` (omitting 014b), and dependency note 83 claims Plan 015 tests "all 4 runtime implementations" when 5 runtimes exist.
- **Rationale:** Contradictory names, missing nodes, and incorrect target counts prevent autonomous agents and human developers from tracking actual system runtime deliverables.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Both C99 (`libverba`) and Rust (`verba` crate) are implemented and verified. The documentation should accurately represent all 5 runtimes.
- _**Proposed Edit:**_
  - Location: Lines 28, 57–61, and Line 83
  - Change:
    1. Table row 015 dependency updated to `011-014b`.
    2. Mermaid node `P14` relabeled: `P14["Plan 014: Native C Core Reader (libverba)"]`.
    3. Add Mermaid node `P14b["Plan 014b: Rust Runtime Crate"]` with edges `P11 --> P14b` and `P14b --> P15`.
    4. Dependency note 83 updated to:
       `- **015 requires 011-014b:** Cross-runtime isomorphism tests require all 5 runtime implementations (Go, TS/JS, Python, C, Rust) to verify bit-for-bit identical output.`

---

### 3. Missing Contextual Overview and Intent Definition [`egm-comprehension`, `egm-zoom-out`] - Severity: 🔴 Blocker

- **Affected Scope:** [Lines 1–6](plans/README.md#L1-L6) (Header & Intro)
- **Discrepancy Description:** The document states it is written for "autonomous executor subagents with zero prior context," yet immediately presents a plan table without defining what Verba is or linking to the system specifications.
- **Rationale:** A reader or executor agent has no initial architectural framing to understand the system being constructed.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Adding a concise 2-sentence executive summary under the title bridges this gap without adding glossary bloat.
- _**Proposed Edit:**_
  - Location: Lines 3–6
  - Change: Insert summary:

    ```markdown
    > **A language layer for your software. Words, everywhere.**
    >
    > Verba is a cross-runtime, zero-parser localization engine combining GNU Gettext developer ergonomics (`.po` catalogs) with Ahead-of-Time compiled Unicode MessageFormat 2.0 (MF2) and CLDR rules in an 8-byte aligned binary format (`sMO`). See [`docs/intent/verba_intent.md`](../docs/intent/verba_intent.md) and [`AGENTS.md`](../AGENTS.md).
    ```

---

### 4. Graph Dependency Omissions: Missing Predecessor Edges for Plans 017 & 018 [`egm-structural`, `egm-design`, `egm-zoom-out`] - Severity: 🟡 Major

- **Affected Scope:** [Lines 30–31, 64–65](plans/README.md#L30-L31) (`Execution Order & Status`, `Dependency Graph`)
- **Discrepancy Description:** The Mermaid diagram omits direct predecessor edges: `P05` (CLI scaffolding) or `P09` (compiler) are omitted for Plan 017, and Plan 018 only shows `P16 --> P18` while omitting direct dependencies on the underlying runtimes `011` and `012`.
- **Rationale:** Incomplete edges cause topological schedulers to run wrapper actions before all required compiler tools exist.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Align direct dependencies without adding unnecessary transitive edges.
- _**Proposed Edit:**_
  - Location: Lines 30–31 and 64–65
  - Change:
    Table row 017 dependencies: `009, 010`. Add Mermaid edge `P09 --> P17` alongside `P10 --> P17`.
    Table row 018 dependencies: `011, 012, 016`. Add Mermaid edges `P11 --> P18`, `P12 --> P18`, and `P16 --> P18`.

---

### 5. Incomplete Dependency Notes for Downstream Plans [`egm-style`, `egm-structural`] - Severity: 🟡 Major

- **Affected Scope:** [Lines 70–84](plans/README.md#L70-L84) (`### Dependency Notes`)
- **Discrepancy Description:** Section `### Dependency Notes` cuts off after Plan 015, leaving Plans 014b, 016, 017, and 018 without documented rationale.
- **Rationale:** Subagents lack documented architectural justification for downstream dependencies.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Append concise rationale bullets for the remaining plans.
- _**Proposed Edit:**_
  - Location: Line 84
  - Change: Add:

    ```markdown
    - **014b requires 004 & 011:** Rust runtime crate mirrors the validated Go zero-allocation runtime semantics and parses sMO binaries against the Plan 004 golden fixture.
    - **016 requires 011 & 012:** Web framework bindings require stable Go and TypeScript runtimes for SSR hydration adapters.
    - **017 requires 009 & 010:** GitHub Action wraps the Go CLI binary distribution, compilation, and static contract checker.
    - **018 requires 011, 012, 016:** End-to-end integration samples demonstrate full-stack SSR across Go backend and client framework bindings.
    ```

---

### 6. Critical Path Priority Flattening [`egm-zoom-out`, `egm-design`] - Severity: 🟡 Major

- **Affected Scope:** [Lines 13–32](plans/README.md#L13-L32) (`Priority` column)
- **Discrepancy Description:** Downstream framework wrappers (016), GitHub Action (017), and sample apps (018) are marked `P1`, identical to the core compiler and zero-parser runtimes.
- **Rationale:** Flattened priorities obscure the MVP critical path.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Reserve `P1` for foundational Phase 1 and Phase 2 items; demote Phase 3 ecosystem tasks to `P2`.
- _**Proposed Edit:**_
  - Location: Lines 29–31
  - Change: Change `Priority` of Plans 016, 017, and 018 to `P2`.

---

### 7. Binary Alignment Invariant Misstatement in Note 004 [`egm-design`, `egm-zoom-out`] - Severity: 🟡 Major

- **Affected Scope:** [Line 74](plans/README.md#L74) (`Dependency Notes`)
- **Discrepancy Description:** Note 74 asserts that the binary format requires "32-byte alignment". This contradicts `AGENTS.md` Rule 2, which specifies a 32-byte primary header and **8-byte sub-table alignment** (`offset % 8 === 0`).
- **Rationale:** Misstating the alignment rule risks invalid padding implementation in test vector generators.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Correct the text to accurately specify the 32-byte primary header and 8-byte sub-table alignment.
- _**Proposed Edit:**_
  - Location: Line 74
  - Change:
    `- **004 requires 002:** The golden binary generator must adhere to the 32-byte primary header, 8-byte sub-table alignment (offset % 8 === 0), and Little-Endian invariants codified in AGENTS.md.`

---

### 8. Undefined Table Metadata Conventions [`egm-comprehension`, `egm-zoom-out`] - Severity: 🟡 Major

- **Affected Scope:** [Lines 11–12, 34](plans/README.md#L11-L12)
- **Discrepancy Description:** Columns `Priority` (`P1`, `P2`) and `Effort` (`S`, `M`, `L`) have no legend defining their meaning.
- **Rationale:** Ambiguity for new readers and automated executors.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Add a 2-line legend beneath the status table.
- _**Proposed Edit:**_
  - Location: Line 34
  - Change: Append legend:

    ```markdown
    _Priority: `P1` = Critical path (toolchain & core runtimes) | `P2` = Ecosystem, CI & tooling_  
    _Effort: `S` = Small (<1 day) | `M` = Medium (1–3 days) | `L` = Large (>3 days / multi-component)_
    ```

---

### 9. Unlinked Architectural Decision Records (ADRs) [`egm-comprehension`, `egm-style`] - Severity: 🟢 Nit

- **Affected Scope:** [Lines 89–91](plans/README.md#L89-L91) (`## Findings Considered and Rejected`)
- **Discrepancy Description:** Citations `(ADR-002, verba.md)`, `(ADR-004)`, and `(ADR-001, ADR-002)` are unlinked text strings.
- **Rationale:** Violates project linking conventions and hinders document navigation.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Convert text citations into relative markdown hyperlinks.
- _**Proposed Edit:**_
  - Location: Lines 89–91
  - Change:
    - `[ADR-002](../docs/decisions/0002-smo-binary-format-decision-trees.md)`
    - `[verba.md](../docs/ideas/verba.md)`
    - `[ADR-004](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md)`
    - `[ADR-001](../docs/decisions/0001-po-envelope-with-mf2-syntax.md)`

---

### 10. Mermaid Node Label Discrepancy for Plan 018 [`egm-comprehension`, `egm-style`] - Severity: 🟢 Nit

- **Affected Scope:** [Line 65](plans/README.md#L65) (`Dependency Graph`)
- **Discrepancy Description:** Node label `Plan 018: Full-Stack SSR Samples` drifts from the table title `End-to-End Integration Samples & Zero-Flicker SSR`.
- **Rationale:** Minor inconsistency.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Align Mermaid label with the canonical table title.
- _**Proposed Edit:**_
  - Location: Line 65
  - Change: Change `Full-Stack SSR Samples` to `End-to-End SSR Samples`.

---

### 11. Column-Wide Bolding in Execution Table [`egm-structural`] - Severity: 🟢 Nit

- **Affected Scope:** [Lines 13–32](plans/README.md#L13-L32) (`Title` column)
- **Discrepancy Description:** Both plan number and title are bolded across all 20 rows, flattening typographic contrast.
- **Rationale:** Unbolding the title column restores clean Markdown table hierarchy.
- _**AI Suggestion:**_ PROPOSE FIX
- _**Justification:**_ Remove bold delimiters from the `Title` column while keeping bold links on `Plan`.
- _**Proposed Edit:**_
  - Location: Lines 13–32
  - Change: Strip `**` wrapping from the title text in each row.
