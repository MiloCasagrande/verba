# System Architecture & Technical Design Documents

This directory contains formal, comprehensive technical design documents produced through the EGM design drafting process (`/egm:egm-draft`).

---

## Catalog of Design Documents

| Document                                                                                                                           | Author          | Date       | Status       | Scope                                                                                                                                                                                                   |
| :--------------------------------------------------------------------------------------------------------------------------------- | :-------------- | :--------- | :----------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------------ |
| [Website Ecosystem, Gettext Migration Ports, and Declarative UI / Android Integration](website_ecosystem_and_gettext_migration.md) | @MiloCasagrande | 2026-11-02 | **Approved** | Unified Astro 7.4+ & Svelte 5 documentation site (`website/`), Open Props design tokens, reference examples, C99 GTK4/CLI Gettext migration, declarative XML extractors, and native Kotlin/JVM runtime. |

---

## Relationship to Architecture Decision Records (ADRs) and Plans

- **[ADRs](../decisions/README.md)** record granular, non-negotiable architectural invariant decisions (e.g. `sMO` binary layout, CLDR modulo bytecode, zero-parser runtime constraints).
- **Design Documents** define end-to-end subsystem architectures, developer ergonomics, toolchain additions, and cross-cutting capabilities.
- **[Implementation Plans](../plans/README.md)** sequence execution into verifiable, tactical delivery phases.
