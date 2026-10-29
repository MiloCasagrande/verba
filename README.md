# Verba

> **A language layer for your software. Words, everywhere.**

_Verba_ (from Latin _verba_, plural of _verbum_ — words) is a cross-runtime, semantic-intelligence linguistic engine designed as the modern successor to GNU Gettext.

## Overview

Verba ensures absolute, bit-for-bit isomorphism between server (Go/Python) and client (JS/Browser) environments. By combining the developer ergonomics of **GNU Gettext** (inline natural strings, standard `.po` files, translator comments, and context) with the linguistic expressiveness of **Unicode MessageFormat 2.0 (MF2)** and **Unicode CLDR**, Verba enables developers to handle complex gender-specific forms and plural rules with mathematical precision and zero hydration flicker.

The problem statement and concept direction are outlined in [verba.md](docs/ideas/verba.md), and the project foundation is established in the [Confirmed Statement of Intent](docs/intent/verba_intent.md).

## Project Documentation Index

### Architectural Decisions (ADRs)

Key architectural decisions are recorded in `docs/decisions/` under the [ADR convention](docs/decisions/):

- **[ADR-001: Adopt GNU Gettext PO Envelope with Unicode MessageFormat 2 (MF2) Syntax](docs/decisions/0001-po-envelope-with-mf2-syntax.md)**
- **[ADR-002: sMO Binary Format with Pre-compiled Decision Trees](docs/decisions/0002-smo-binary-format-decision-trees.md)**
- **[ADR-003: Multi-Language Extraction Engine with Tree-sitter & Configurable Markers](docs/decisions/0003-tree-sitter-extraction-configurable-markers.md)**
- **[ADR-004: Isomorphic Zero-Parser Runtime and Canonical CLDR Rule Tables](docs/decisions/0004-isomorphic-runtime-canonical-cldr.md)**

### Specifications

1. **[Core Architecture](docs/specs/core_architecture.md)**: Defines the Universal Translation Protocol (UTP), runtime APIs, and isomorphism guarantees.
2. **[Data Model and Format](docs/specs/data_model_and_format.md)**: Technical specification of the **sMO** (Semantic MO) packed binary format and pre-compiled selector tables.
3. **[Discovery and Boundaries](docs/specs/discovery_and_boundaries.md)**: Defines configurable markers (`_`, `_p`), AST boundaries, translator comments, and source-language profiling.
4. **[Extraction Engine](docs/specs/extraction_engine.md)**: Specifies the `verba` CLI lifecycle (`extract`, `init`, `merge`, `compile`, `check`) and two-stage unrolling pipeline.
5. **[Architecture Comparison](docs/specs/architecture_comparison.md)**: Comparative evaluation between custom PEL and adopted MF2 + PO models.

### Plans & Roadmap

- **[Development Roadmap](docs/plans/development_roadmap.md)**: Phased implementation plan across toolchain, runtimes, and ecosystem verification.

---

## Design Inspiration & Standards

Verba is inspired by and aligned with the following industry standards:

- **[Unicode CLDR](https://cldr.unicode.org/)**: Canonical locale rules for plurality, categories, and formatting.
- **[Unicode MessageFormat 2.0 (MF2)](https://messageformat.unicode.org/)**: Modern semantic message syntax.
- **[Project Fluent](https://projectfluent.org/)**: Property-driven localization and ergonomic message modeling.
- **[GNU Gettext](https://www.gnu.org/software/gettext/manual/gettext.html)**: High-performance CLI lifecycle, natural source string extraction, and PO file interchange.
- **[W3C Internationalization](https://www.w3.org/International/)**: Standards for multilingual web experiences.
