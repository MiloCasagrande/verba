# Verba

> **A language layer for your software. Words, everywhere.**

_Verba_ (from Latin _verba_, plural of _verbum_ — words) is a cross-runtime, semantic-intelligence linguistic engine designed as the modern successor to GNU Gettext.

## Overview

Verba ensures absolute, bit-for-bit isomorphism between server (Go/Python) and client (JS/Browser) environments. By combining the developer ergonomics of **GNU Gettext** (inline natural strings, standard `.po` files, translator comments, and context) with the linguistic expressiveness of **Unicode MessageFormat 2.0 (MF2)** and **Unicode CLDR**, Verba enables developers to handle complex gender-specific forms and plural rules with mathematical precision and zero hydration flicker.

The problem statement and concept direction are outlined in [verba.md](docs/ideas/verba.md), and the project foundation is established in the [Confirmed Statement of Intent](docs/intent/verba_intent.md).

## Quick Start

```bash
# 1. Build the CLI from source
go build -o bin/verba ./cmd/verba

# 2. Extract translatable strings from source code into locales/messages.pot
./bin/verba extract

# 3. Initialize a new target locale catalog (e.g. Italian)
./bin/verba init it

# 4. Statically validate that all variables in PO files match source code call-sites
./bin/verba check

# 5. Compile PO catalogs into 8-byte aligned, zero-parser sMO binary bundles
./bin/verba compile
```

### Consuming Translations

Once compiled, load and resolve translations using any of the zero-parser runtimes:

```go
// Go (0 allocs/op on hot path)
cat, _ := verba.LoadFile("locales/it.smo")
msg := cat.T("items_count", verba.Args{"count": 5}, verba.Context("cart"))
```

```javascript
// Pure JavaScript (Node.js ESM or Browser)
import { VerbaRuntime } from "@verba/runtime";
const verba = new VerbaRuntime(buffer, "it");
const msg = verba.t("items_count", { count: 5 }, { context: "cart" });
```

```javascript
// Pure JavaScript (CommonJS)
const { VerbaRuntime } = require("@verba/runtime");
const verba = new VerbaRuntime(buffer, "it");
const msg = verba.t("items_count", { count: 5 }, { context: "cart" });
```

```typescript
// TypeScript (typed)
import {
  VerbaRuntime,
  type VerbaArgs,
  type VerbaOptions,
} from "@verba/runtime";
const verba = new VerbaRuntime(buffer, "it");
const msg = verba.t("items_count", { count: 5 }, { context: "cart" });
```

```python
# Python (zero-copy memoryview)
from verba import Verba
v = Verba.from_file("locales/it.smo", default_locale="it")
msg = v.t("items_count", {"count": 5}, context="cart")
```

```c
// Native C (libverba)
verba_catalog_t* cat = verba_load_file("locales/it.smo");
const char* msg = verba_resolve(cat, "items_count", "cart", "count=5");
verba_free(cat);
```

```rust
// Rust (zero-copy borrowed slice)
let owned = OwnedCatalog::from_file("locales/it.smo")?;
let cat = owned.catalog();
let msg = cat.resolve_str("items_count", Some("cart"), Some("count=5"));
```

See the [Getting Started Guide](docs/guides/getting_started.md) for full configuration, marker annotation, and runtime examples.

## Project Documentation Index

### Guides

- **[Getting Started Guide](docs/guides/getting_started.md)**: Installing `verba`, configuring `verba.config.json`, in-code annotations, complete CLI workflow, web framework integrations (React, Web Components, Go templates), and CI automation.
- **[Framework Integrations Guide](docs/guides/framework_integrations.md)**: Integration guides for Next.js, React SPA, Go `html/template`, Python (FastAPI/Flask), and Vanilla Web Components with zero-flicker SSR.
- **[Verification and Testing Guide](docs/guides/verification_and_testing.md)**: Running test suites, cross-runtime isomorphism tests, performance benchmarks, and verifying binary 8-byte alignment invariants.

### Architectural Decisions (ADRs)

Key architectural decisions are recorded in `docs/decisions/` under the [ADR convention](docs/decisions/):

- **[ADR-001: Adopt GNU Gettext PO Envelope with Unicode MessageFormat 2 (MF2) Syntax](docs/decisions/0001-po-envelope-with-mf2-syntax.md)**
- **[ADR-002: sMO Binary Format with Pre-compiled Decision Trees](docs/decisions/0002-smo-binary-format-decision-trees.md)**
- **[ADR-003: Multi-Language Extraction Engine with Tree-sitter & Configurable Markers](docs/decisions/0003-tree-sitter-extraction-configurable-markers.md)**
- **[ADR-004: Isomorphic Zero-Parser Runtime and Canonical CLDR Rule Tables](docs/decisions/0004-isomorphic-runtime-canonical-cldr.md)**
- **[ADR-005: Multi-Runtime Architecture and Zero-Copy API Boundaries](docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md)**
- **[ADR-006: Over-The-Air (OTA) CDN Distribution via Off-Main-Thread Worker Loader](docs/decisions/0006-ota-cdn-distribution-worker-loader.md)**

### Specifications

1. **[Core Architecture](docs/specs/core_architecture.md)**: Defines the Universal Translation Protocol (UTP), runtime APIs, and isomorphism guarantees.
2. **[Data Model and Format](docs/specs/data_model_and_format.md)**: Technical specification of the **sMO** (Semantic MO) packed binary format and pre-compiled selector tables.
3. **[Discovery and Boundaries](docs/specs/discovery_and_boundaries.md)**: Defines configurable markers (`_`, `_p`), AST boundaries, translator comments, and source-language profiling.
4. **[Extraction Engine](docs/specs/extraction_engine.md)**: Specifies the `verba` CLI lifecycle (`extract`, `init`, `merge`, `compile`, `check`) and two-stage unrolling pipeline.
5. **[Architecture Comparison](docs/specs/architecture_comparison.md)**: Comparative evaluation between custom PEL and adopted MF2 + PO models.
6. **[Runtime Benchmarks](docs/specs/runtime_benchmarks.md)**: Empirical latency, throughput, and memory allocation metrics across Go, C, Rust, JS/TS, and Python.
7. **[Over-The-Air Distribution & Worker Runtime](docs/specs/ota_distribution_and_worker_runtime.md)**: Specifies the `verba manifest` pipeline, cryptographic signing, Web Worker caching, and reactive framework bindings.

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
