# Critic Review: `plans/README.md` (lines 1..91)

**Target:** [`plans/README.md`](plans/README.md#L1-L91) (`lines 1-91`)  
**Context Reference:** [`docs/ideas/verba.md`](docs/ideas/verba.md), [`AGENTS.md`](AGENTS.md)

---

## Reviewer Status

| Reviewer                                       | Status    |
| ---------------------------------------------- | --------- |
| `egm-design` (Design Critic)                   | completed |
| `egm-structural` (Structural Layout Validator) | completed |
| `egm-style` (Technical Copy Editor)            | completed |

---

## Prioritized Findings Summary

- 🔴 **Blockers**: 2
- 🟡 **Major**: 3
- 🟢 **Nits**: 3

---

## Prioritized Findings

### 1. Architectural Invariant Breach: Built-in CLI AI Translation Scheduled in Plan 019 - Severity: 🔴 Blocker

- **Reviewer Lens:** `egm-design`
- **Affected Scope:** Line 32 (`| **[019](019-ai-translation-drafting-plugin.md)** | **AI Translation Drafting Tool (verba translate --draft)** | P2 | M | 008, 010 | TODO |`), Lines 66–67 (`P08 --> P19`, `P10 --> P19`)
- **Discrepancy Description**: Plan 019 schedules AI translation directly into the core CLI as a native command (`verba translate --draft`). In [`docs/ideas/verba.md`](docs/ideas/verba.md#L69-L84), built-in AI translation is explicitly placed under **"Not Doing (and Why)"** (_"Built-in AI Translation in Core CLI — Why: Kept strictly as an optional plugin for later to keep the core toolchain deterministic, fast, offline-capable, and free from external API dependencies and vendor lock-in"_) and under **"What's Out (Post-MVP)"** (_"AI translation agent plugin (planned as an optional CI add-on)"_). Elevating this to a primary CLI roadmap item violates the offline-first, zero-external-dependency invariant of the core toolchain.
- **Rationale & Recommendation**: Reframe Plan 019 from a core CLI subcommand (`verba translate --draft`) into an optional external plugin or CI Action (`verba-plugin-ai` / `verba-draft-action`), or mark it as an explicit Post-MVP item detached from the primary toolchain execution graph.

---

### 2. Graph & Inventory Desynchronization: Omission of Plan 014b and Misidentification of Plan 014 - Severity: 🔴 Blocker

- **Reviewer Lens:** `egm-design`, `egm-structural`
- **Affected Scope:** Lines 26–28, Lines 57–61, Lines 82–83
- **Discrepancy Description**: The implementation plan split systems runtimes into two deliverables: Plan 014 is the C99 reader ([`plans/014-rust-core-and-wasm-reader.md`](plans/014-rust-core-and-wasm-reader.md), titled `# Plan 014: Native C Core Reader (libverba & C-FFI)`), while Plan 014b is the Rust crate ([`plans/014b-rust-runtime-crate.md`](plans/014b-rust-runtime-crate.md), `# Plan 014b: Rust Zero-Copy Runtime Crate`). In `plans/README.md`:
  1. Plan 014b is completely missing from the Mermaid flowchart (lines 40–68).
  2. Mermaid node `P14` is mislabeled `Plan 014: Rust Core & Wasm Reader` (line 57), directly conflicting with Table line 26 (`Native C Core Reader (libverba & C-FFI)`).
  3. Table row 015 lists dependencies as `011-014`, excluding `014b`.
  4. Dependency note line 83 asserts that Plan 015 tests _"all 4 runtime implementations"_, when there are 5 runtimes (Go, TS/JS, Python, C Core, Rust). Autonomous agents scheduling execution from the Mermaid diagram or table will omit Plan 014b from the isomorphism test matrix.
- **Rationale & Recommendation**:
  1. Add node `P14b["Plan 014b: Rust Runtime Crate"]` to the Mermaid diagram with edges `P11 --> P14b` and `P14b --> P15`.
  2. Rename Mermaid node `P14` to `P14["Plan 014: Native C Core Reader"]`.
  3. Update Table row 015 dependency to `011-014b`.
  4. Update Dependency Note line 83 to state: _"Cross-runtime isomorphism tests require all 5 runtime implementations (Go, TS/JS, Python, C, Rust) to verify identical output."_

---

### 3. Graph Dependency Omissions: Missing Predecessor Edges for Plans 017 & 018 - Severity: 🟡 Major

- **Reviewer Lens:** `egm-structural`, `egm-design`
- **Affected Scope:** Lines 30–31, Lines 64–65
- **Discrepancy Description**: The Mermaid flowchart drops critical predecessor edges declared in the canonical status table:
  - Table line 30 states Plan 017 depends on `005, 010`, but Mermaid line 64 only defines `P10 --> P17` (missing `P05 --> P17`).
  - Table line 31 states Plan 018 depends on `011, 016`, but Mermaid line 65 only defines `P16 --> P18` (missing `P11 --> P18`).
  - Node title `P18` in Mermaid is shortened to `Full-Stack SSR Samples`, drifting from the table title `End-to-End Integration Samples & Zero-Flicker SSR`.
- **Rationale & Recommendation**: Add the missing edges `P05 --> P17` and `P11 --> P18` to the Mermaid flowchart, and align `P18` label to `Plan 018: End-to-End SSR Samples` to ensure graph-driven agent schedulers enforce full dependency satisfaction.

---

### 4. Incomplete Dependency Notes: Plans 014b, 016, 017, 018, and 019 Omitted - Severity: 🟡 Major

- **Reviewer Lens:** `egm-style`, `egm-structural`
- **Affected Scope:** Lines 70–84 (`### Dependency Notes`)
- **Discrepancy Description**: Section `### Dependency Notes` abruptly cuts off after Plan 015 (line 83). Plans 014b, 016, 017, 018, and 019 lack documented dependency rationale. Autonomous subagents lack explicit operational context explaining why web framework bindings (016), GitHub Actions CI (017), or SSR samples (018) require specific preceding runtime and CLI components.
- **Rationale & Recommendation**: Append the missing dependency rationale notes:
  - `- **014b requires 004 & 011:** Rust runtime crate mirrors the validated Go zero-allocation runtime semantics and parses sMO binaries against the Plan 004 golden fixture.`
  - `- **016 requires 011 & 012:** Framework bindings require stable Go and TypeScript runtimes for SSR hydration adapters.`
  - `- **017 requires 005 & 010:** GitHub Action wraps the Go CLI binary distribution and static contract checker.`
  - `- **018 requires 011 & 016:** End-to-end integration samples demonstrate full-stack SSR across Go backend and client framework bindings.`
  - `- **019 requires 008 & 010:** Drafting tools read PO catalogs and validate generated variables against static contracts.`

---

### 5. Binary Alignment Invariant Misstatement in Plan 004 Dependency Note - Severity: 🟡 Major

- **Reviewer Lens:** `egm-design`, `egm-style`
- **Affected Scope:** Line 74 (`- **004 requires 002:** The golden binary generator must adhere to the 32-byte alignment and Little-Endian invariants codified in AGENTS.md.`)
- **Discrepancy Description**: Line 74 asserts that the binary format requires _"32-byte alignment"_. This contradicts [`AGENTS.md`](AGENTS.md#L11-L20) Rule 2, which specifies that the **primary header is strictly 32 bytes** in size, while sub-tables, hash index arrays, and 64-bit integer values must align to **8-byte boundaries** (`offset % 8 === 0`). Describing internal structures as requiring "32-byte alignment" risks incorrect padding implementation in the test vector generator.
- **Rationale & Recommendation**: Update line 74 to:
  `- **004 requires 002:** The golden binary generator must adhere to the 32-byte primary header, 8-byte sub-table alignment (offset % 8 === 0), and Little-Endian invariants codified in AGENTS.md.`

---

### 6. Unlinked Architectural Decision Records (ADRs) - Severity: 🟢 Nit

- **Reviewer Lens:** `egm-style`
- **Affected Scope:** Lines 89–91
- **Discrepancy Description**: Section `## Findings Considered and Rejected` cites bare strings `(ADR-002, verba.md)`, `(ADR-004)`, and `(ADR-001, ADR-002)` without clickable Markdown hyperlinks. This violates the project rule requiring clickable links for references.
- **Rationale & Recommendation**: Convert all plain text citations into relative markdown links:
  - `[ADR-001](../docs/decisions/0001-mf2-po-dual-mode-envelope.md)`
  - `[ADR-002](../docs/decisions/0002-smo-binary-format-decision-trees.md)`
  - `[ADR-004](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md)`
  - `[verba.md](../docs/ideas/verba.md)`

---

### 7. File Path Drift for Plan 014 - Severity: 🟢 Nit

- **Reviewer Lens:** `egm-style`, `egm-structural`
- **Affected Scope:** Line 26 (`[014](014-rust-core-and-wasm-reader.md)`)
- **Discrepancy Description**: The file path is `plans/014-rust-core-and-wasm-reader.md`, but the document title and content were converted to `# Plan 014: Native C Core Reader (libverba & C-FFI)`. Retaining `rust-core-and-wasm-reader` in the filename for a C library creates confusion alongside `plans/014b-rust-runtime-crate.md`.
- **Rationale & Recommendation**: Rename `plans/014-rust-core-and-wasm-reader.md` to `plans/014-c-core-reader-and-ffi.md` in a follow-up hygiene commit and update the link in `plans/README.md`.

---

### 8. Heavy Typographic Formatting Overuse in Execution Table - Severity: 🟢 Nit

- **Reviewer Lens:** `egm-structural`
- **Affected Scope:** Lines 13–32
- **Discrepancy Description**: Every single cell in both the `Plan` column (`**[001](...)**`) and `Title` column (`**Scaffolding Go CLI...**`) is redundantly bolded across all 20 rows. Uniform bolding eliminates typographic hierarchy and reduces scanability.
- **Rationale & Recommendation**: Remove column-wide bolding from the `Title` column to restore clean Markdown table presentation.
