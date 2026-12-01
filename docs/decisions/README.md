# Architecture Decision Records (`docs/decisions`)

## Overview

This directory records architectural decision records (ADRs) that establish permanent technical standards and invariants for the Verba project.

## Records

- [ADR-001: Adopt GNU Gettext PO Envelope with Unicode MessageFormat 2 (MF2) Syntax](./0001-po-envelope-with-mf2-syntax.md) - Rationale for dual-mode PO envelope.
- [ADR-002: sMO Binary Format with Pre-compiled Decision Trees](./0002-smo-binary-format-decision-trees.md) - Specification of 8-byte aligned packed binary format.
- [ADR-003: Multi-Language Extraction Engine with Tree-sitter & Configurable Markers](./0003-tree-sitter-extraction-configurable-markers.md) - AST extraction architecture across Go, JS/TS, Python.
- [ADR-004: Isomorphic Zero-Parser Runtime and Canonical CLDR Rule Tables](./0004-isomorphic-runtime-canonical-cldr.md) - Embedded CLDR modulo bytecode model.
- [ADR-005: Multi-Runtime Architecture and Zero-Copy API Boundaries](./0005-multi-runtime-architecture-and-zero-copy-apis.md) - Zero-copy memory boundaries across Go, JS, Python, Rust, and C.
- [ADR-006: Over-The-Air (OTA) CDN Distribution via Off-Main-Thread Worker Loader](./0006-ota-cdn-distribution-worker-loader.md) - Worker runtime and cryptographic distribution.
- [ADR-007: sMO v2 with 32-Bit Offsets, Named Variables, and Generic Plural Bytecode](./0007-smo-v2-named-variables-and-plural-bytecode.md) - Binary format version 2.
