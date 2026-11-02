# Comprehension Test Report: `plans/README.md`

## What This Document Proposes

[plans/README.md](plans/README.md#L1-L92) serves as the master orchestration index and execution roadmap for building the "Verba" localization system. It organizes implementation work into a topologically ordered sequence of 20 discrete plans (001 through 019, including 014b) intended for execution by autonomous subagents. The document outlines each plan's title, priority, estimated effort, dependencies, and execution status, complemented by an ASCII/Mermaid dependency DAG and architectural alternatives evaluated and rejected.

## How It Works

According to this document, autonomous executor subagents are dispatched to implement plans in strict adherence to a directed dependency graph. Each subagent reads its target plan, adheres to explicit stop criteria, executes required verification gates, and updates the shared status table upon completion. The build progression initiates with baseline repository and CI setup, proceeds through source-code parsing and catalog synchronization, builds an Ahead-of-Time compiler for binary translation artifacts, constructs multi-language zero-parser runtime readers, verifies cross-runtime output isomorphism, and concludes with web framework integrations and CI automation.

---

## 🔴 Blocker Findings

1. **Missing System Definition and Contextual Overview**
   - **Location**: [plans/README.md:1-6](plans/README.md#L1-L6)
   - **Comprehension Gap**: The document explicitly states it is written for "autonomous executor subagents with zero prior context," yet it opens immediately into an execution status table without a single sentence defining what **Verba** actually is, what problem it solves, or what architectural goal is being achieved. A newcomer has no mental model of the product (e.g., that it is an Ahead-of-Time compiled, zero-parser internationalization / localization system).
   - **Recommendation**: Add a 2–3 sentence introductory executive summary right under the title defining Verba, its target runtime architecture, and linking to the primary architecture specs ([`docs/intent/verba_intent.md`](docs/intent/verba_intent.md) and [`AGENTS.md`](AGENTS.md)).

2. **Severe Plan 014 / 014b Identity Crisis and Graph Discrepancy**
   - **Location**: [plans/README.md:26-28](plans/README.md#L26-L28), [lines 57-61](plans/README.md#L57-L61), [lines 82-83](plans/README.md#L82-L83)
   - **Comprehension Gap**: There is an unresolved naming, numbering, and dependency contradiction across the table, the Mermaid diagram, and the text:
     - Table line 26 links `014-rust-core-and-wasm-reader.md` but titles it `Native C Core Reader (libverba & C-FFI)`.
     - Table line 27 introduces `014b` (`014b-rust-runtime-crate.md`) as `Rust Zero-Copy Runtime Crate`.
     - The Mermaid DAG ([lines 40-68](plans/README.md#L40-L68)) labels node `P14` as `Plan 014: Rust Core & Wasm Reader` and **completely omits Plan 014b**.
     - Dependency Note line 82 refers to `014` as "Rust runtimes" while line 83 claims "all 4 runtime implementations" are tested in Plan 015, even though the table lists 5 runtimes (Go 011, TS/JS 012, Python 013, C-FFI 014, and Rust 014b).
   - **Recommendation**: Reconcile Plan 014 vs 014b. Ensure the plan title in the table matches the markdown file, include `P14b` in the Mermaid chart, and clarify whether there are 4 or 5 target runtimes in the notes and in Plan 015.

---

## 🟡 Major Findings

1. **Undefined Domain-Specific Acronyms and Technical Terms**
   - **Location**: [plans/README.md:16-25](plans/README.md#L16-L25), [lines 89-91](plans/README.md#L89-L91)
   - **Comprehension Gap**: Key domain acronyms are introduced without expansion, definition, or reference:
     - `sMO` ([line 16](plans/README.md#L16), [line 21](plans/README.md#L21)): The format name is never spelled out (e.g., _Serialized Message Object_ or _Verba binary format_).
     - `CLDR` ([line 21](plans/README.md#L21)): _Unicode Common Locale Data Repository_ is unexplained; "CLDR Modulo Bytecode" sounds like arbitrary jargon.
     - `MF2` / `ICU` ([lines 90-91](plans/README.md#L90-L91)): _MessageFormat 2.0_ and _International Components for Unicode_ are unexplained.
     - `PEL` ([line 91](plans/README.md#L91)): "Custom PEL" is completely unexplained (presumably _Plural Expression Language_ or _Presentation Expression Language_).
     - `PO` / `POT` ([line 20](plans/README.md#L20)): GNU gettext _Portable Object_ / _Portable Object Template_ formats are not identified.
     - `AST` ([line 19](plans/README.md#L19)): _Abstract Syntax Tree_.
     - `SSR` ([line 31](plans/README.md#L31), [line 65](plans/README.md#L65)): _Server-Side Rendering_.
   - **Recommendation**: Provide a brief inline glossary or expand acronyms upon first usage (e.g. `sMO (Verba Serialized Message Object binary format)`, `CLDR (Unicode Common Locale Data Repository)`, `MF2 (Unicode MessageFormat 2.0)`).

2. **Undefined Table Metadata Conventions and Agent Concepts**
   - **Location**: [plans/README.md:3-5](plans/README.md#L3-L5), [lines 11-12](plans/README.md#L11-L12)
   - **Comprehension Gap**:
     - Line 3 cites "Generated by the `improve` skill" — an external tooling concept meaningless to an independent human reader or standard agent.
     - Line 5 directs executors to "honor its STOP conditions", but does not define what a STOP condition is or how it is structured.
     - The table columns `Priority` (`P1`, `P2`) and `Effort` (`S`, `M`, `L`) have no legend defining what the priority tiers imply or what effort sizes correspond to.
   - **Recommendation**: Add a brief metadata legend under the table defining `Priority` (P1 = Core critical path, P2 = Enhancements/tooling) and `Effort` (S = <100 LOC/simple, M = moderate, L = multi-component/complex), and specify what a plan's "STOP condition" section represents.

---

## 🟢 Nit Findings

1. **Unlinked Architectural Decision References**
   - **Location**: [plans/README.md:89-91](plans/README.md#L89-L91)
   - **Comprehension Gap**: Mentions `ADR-001`, `ADR-002`, `ADR-004`, and `verba.md` as plain unlinked text. A reader wanting to inspect why runtime expression strings or client MF2 bundles were rejected cannot navigate directly to them.
   - **Recommendation**: Convert text mentions to markdown links: e.g. [`ADR-001`](docs/decisions/0001-po-envelope-with-mf2-syntax.md), [`ADR-002`](docs/decisions/0002-smo-binary-format-decision-trees.md), [`ADR-004`](docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`verba.md`](docs/ideas/verba.md).

2. **Title Discrepancy for Plan 018**
   - **Location**: [plans/README.md:31](plans/README.md#L31) vs [line 65](plans/README.md#L65)
   - **Comprehension Gap**: Table line 31 names Plan 018 `End-to-End Integration Samples & Zero-Flicker SSR`, while Mermaid node `P18` names it `Full-Stack SSR Samples`.
   - **Recommendation**: Align the node label in the Mermaid diagram with the table title for consistency.
