# Technical Specifications (`docs/specs`)

## Overview

This directory houses technical specifications detailing the binary layout, extraction algorithms, runtime performance benchmarks, and OTA distribution protocols.

## Specifications

- [Core Architecture](./core_architecture.md) - Universal Translation Protocol (UTP), API boundaries, and isomorphism guarantees.
- [Data Model & Format](./data_model_and_format.md) - Technical byte specification of the `sMO` binary format.
- [Discovery & Boundaries](./discovery_and_boundaries.md) - AST discovery rules, marker annotations, comments, and project scoping.
- [Extraction Engine](./extraction_engine.md) - CLI pipeline and unrolling mechanics for natural language extraction.
- [Architecture Comparison](./architecture_comparison.md) - Comparative analysis against legacy PEL and MF2 models.
- [Runtime Benchmarks](./runtime_benchmarks.md) - Empirical benchmarks across Go, Rust, C, Python, and JavaScript/TypeScript.
- [Over-The-Air Distribution & Worker Runtime](./ota_distribution_and_worker_runtime.md) - Specification for manifest signing, CDN sync, and Worker caching.
- [Plan 025 Spec: Repository Hygiene & Toolchain Alignment](./025-repo-hygiene-and-toolchain-alignment.md) - Specification for `.gitignore` scoping, golden fixture generation, and Go/CI alignment.
