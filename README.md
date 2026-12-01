# Verba Blueprint

> **A language layer for your software. Words, everywhere.**

_Verba_ (from Latin _verba_, plural of _verbum_ — words) is a cross-runtime, semantic-intelligence linguistic engine designed as the modern successor to GNU Gettext.

## System Overview

Verba ensures absolute, bit-for-bit isomorphism between server (Go/Python) and client (JS/Browser) environments. By combining the developer ergonomics of **GNU Gettext** (inline natural strings, standard `.po` files, translator comments, and context) with the linguistic expressiveness of **Unicode MessageFormat 2.0 (MF2)** and **Unicode CLDR**, Verba enables developers to handle complex gender-specific forms and plural rules with mathematical precision and zero hydration flicker.

The problem statement and concept direction are outlined in [verba.md](docs/ideas/verba.md), and the project foundation is established in the [Confirmed Statement of Intent](docs/intent/verba_intent.md).

## Subdirectories & System Boundaries

- [cmd](./cmd/README.md) - Command-line executables and entry points for the `verba` toolchain.
- [internal](./internal/README.md) - Private compiler toolchain, AST extractor, PO parser/merger, and static contract checker.
- [runtime](./runtime/README.md) - High-performance, zero-parser runtime readers across Go, C99 (`libverba`), JavaScript/TypeScript, Python, and Rust.
- [examples](./examples/README.md) - Runnable reference applications demonstrating full-stack SSR and client hydration parity.
- [docs](./docs/README.md) - Architecture decision records (ADRs), developer guides, specifications, project intent charters, and execution plans.

## Global Invariants

- **Zero-Parser Runtimes**: Runtimes (Go, Python, JS, Rust, C) must NEVER embed an MF2 parser or full Unicode CLDR database. All selection logic, decision trees, and plural modulo rules are pre-compiled into `sMO` binaries Ahead-of-Time by `verba compile`.
- **Binary Layout Rules (`sMO`)**:
  - Primary header is strictly **32 bytes** with magic signature `VERB` (`0x56 0x45 0x52 0x42`).
  - All multi-byte integers (`uint16`, `uint32`, `uint64`) are **Standard Little-Endian (LE)**.
  - All sub-tables, hash index arrays, and 64-bit integer values MUST align to **8-byte boundaries** (`offset % 8 === 0`).
- **CLDR Plural Bytecode**: Plural evaluation must run the per-locale plural bytecode (16-byte `[Op, Arg, Modulus, Min, Max]` instructions compiled from CLDR rules) through the generic evaluator. Runtimes contain no per-language rules and never rely on host `Intl.PluralRules`.
- **Dual-Mode Envelope**:
  - Mode A (Standard Gettext Plurals): Simple 1D count strings use `msgid_plural` and `msgstr[N]`. Never emit `msgstr[0]` without `msgid_plural`.
  - Mode B (Multidimensional MF2): Complex rules use official Unicode LDML 45+ MF2 syntax (`.match $var`, `{{...}}`, `*`) inside `msgstr` flagged with `#, mf2-format`.
- **Zero-Allocation Hot Path**: Static string lookups in runtime readers must avoid heap allocations on the hot path using streaming hashing and pre-allocated buffers.

## Global Side Effects

- **Filesystem Artifacts**: CLI and compilation pipelines write compiled binary `.smo` files, template `.pot` files, and merged `.po` files to local disk.
- **Pure Memory Runtimes**: Runtime readers operate directly on mapped memory or byte buffers with zero external network or database side effects.

## System Verification

- Lint Markdown Docs: `npm run lint:md`
- Format Markdown Docs: `npm run format:md`
- Run Go Tests: `go test -v ./...`
- Go Zero-Allocation Benchmarks: `go test -bench=. -benchmem ./...`
- Run C Core Tests: `make -C runtime/core test`
- Run JavaScript Tests: `npm test --prefix runtime/js`
- Run Python Tests: `python3 -m unittest discover -s runtime/python/tests`
- Run Rust Tests: `cargo test --manifest-path runtime/rust/Cargo.toml`
- Run SSR Hydration Parity Test: `go test -v ./examples/fullstack-ssr/... && node ./examples/fullstack-ssr/test.mjs`

---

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
from verba import Catalog
cat = Catalog.from_file("locales/it.smo")
msg = cat.t("items_count", {"count": 5}, context="cart")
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
- **[ADR-007: sMO v2 with 32-Bit Offsets, Named Variables, and Generic Plural Bytecode](docs/decisions/0007-smo-v2-named-variables-and-plural-bytecode.md)**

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
- **[Implementation Plans](docs/plans/README.md)**: Master index, dependency DAG, and execution status for all tactical implementation plans (`001` through `041`).

---

## Design Inspiration & Standards

Verba is inspired by and aligned with the following industry standards:

- **[Unicode CLDR](https://cldr.unicode.org/)**: Canonical locale rules for plurality, categories, and formatting.
- **[Unicode MessageFormat 2.0 (MF2)](https://messageformat.unicode.org/)**: Modern semantic message syntax.
- **[Project Fluent](https://projectfluent.org/)**: Property-driven localization and ergonomic message modeling.
- **[GNU Gettext](https://www.gnu.org/software/gettext/manual/gettext.html)**: High-performance CLI lifecycle, natural source string extraction, and PO file interchange.
- **[W3C Internationalization](https://www.w3.org/International/)**: Standards for multilingual web experiences.

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md) for setup, checks, and commit conventions, and [SECURITY.md](SECURITY.md) to report vulnerabilities.

## License

- The runtimes in [`runtime/`](runtime/) and the [`examples/`](examples/) are licensed under the [Mozilla Public License 2.0](runtime/LICENSE). You can use them in proprietary applications; changes to Verba's own files must be shared.
- The `verba` CLI, compiler, extractor, and other tooling are licensed under the [GNU General Public License v3.0 or later](LICENSE).
- The output of the tooling, such as compiled `.smo` catalogs and generated `.po` files, is not covered by the GPL. See the [output exception](LICENSE-EXCEPTION).
- The compiler embeds the Unicode CLDR plural rules from [`unicode-org/cldr-json`](https://github.com/unicode-org/cldr-json) (`internal/cldr/data/`), Copyright © 2015-2024 Unicode, Inc., under the [Unicode License v3](internal/cldr/data/LICENSE). The plural tables in compiled `.smo` files are derived from this data, and binary distributions of the `verba` CLI must include that license.
