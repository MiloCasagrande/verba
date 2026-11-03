# AGENTS.md — Verba Engineering & Agent Guidelines

Welcome to **Verba** (_Words, everywhere_). This document defines the engineering standards, architectural invariants, and verification gates that every AI agent and contributor must follow.

---

## 1. Architectural Invariants (Non-Negotiable)

1. **Zero-Parser Runtimes**: Runtimes (Go, Python, JS, Rust) must NEVER embed an MF2 parser or full Unicode CLDR database. All selection logic, decision trees, and plural modulo rules are pre-compiled into `sMO` binaries Ahead-of-Time by `verba compile`.
2. **Binary Layout Rules (`sMO`)**:
   - Primary header is strictly **32 bytes** with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
   - All multi-byte integers (`uint16`, `uint32`, `uint64`) are **Standard Little-Endian (LE)**.
   - All sub-tables, hash index arrays, and 64-bit integer values MUST align to **8-byte boundaries** (`offset % 8 === 0`). Never construct `BigUint64Array` on unaligned offsets.
3. **CLDR Modulo Bytecode**: Plural evaluation must use the compact 8-byte modulo bytecode (`[Type, Operand, Modulus, Min, Max]`) embedded in the `sMO` header. Never rely on host `Intl.PluralRules` directly for selection.
4. **Dual-Mode Envelope**:
   - Mode A (Standard Gettext Plurals): Simple 1D count strings use `msgid_plural` and `msgstr[N]`.
   - Mode B (Multidimensional MF2): Complex rules use official Unicode LDML 45+ MF2 syntax (`.match $var`, `{{...}}`, `*`) inside `msgstr` flagged with `#, mf2-format`. Never emit `msgstr[0]` without `msgid_plural`.
5. **Zero-Allocation Hot Path**: In Go, hash lookups MUST use streaming hashing (`xxhash.Digest` or stack buffers) without heap allocations from string concatenation.

---

## 2. Directory Structure

```text
├── docs/
│   ├── decisions/       # Architecture Decision Records (ADR-001 to ADR-006)
│   ├── egm/             # EGM reviews, reports, and drift detection
│   ├── guides/          # User guides (getting_started.md, verification_and_testing.md)
│   ├── ideas/           # Refined product concepts (verba.md)
│   ├── intent/          # Confirmed Statement of Intent (verba_intent.md)
│   ├── plans/           # Phased roadmap and tactical implementation plans (001-019)
│   └── specs/           # Technical specifications (sMO binary format, extraction)
├── package.json         # Node.js documentation & linting toolchain
└── AGENTS.md            # This agent rules file
```

---

## 3. Verification Commands

Before concluding any task or PR, run the following verification gates:

- **Lint Markdown Docs**: `npm run lint:md` (Must exit 0 with 0 errors)
- **Format Markdown Docs**: `npm run format:md` (Must exit 0)
- **Go Tests (when available)**: `go test -v ./...`
- **Go Zero-Allocation Benchmarks**: `go test -bench=. -benchmem ./...`

---

## 4. Key References

- **ADRs**: Read [`docs/decisions/`](docs/decisions/) before modifying binary formats, PO envelopes, or extraction rules.
- **Binary Format**: Read [`docs/specs/data_model_and_format.md`](docs/specs/data_model_and_format.md) for exact byte structures.
- **Extraction Rules**: Read [`docs/specs/discovery_and_boundaries.md`](docs/specs/discovery_and_boundaries.md).

---

## 5. EGM (Elephant-and-Goldfish Model) Guidelines

All EGM review reports, resolution documents, drift reports, design drafts, and concept briefs MUST strictly be stored under the `docs/` hierarchy (e.g. `docs/egm/`, `docs/plans/`, `docs/decisions/`). Never emit EGM reports or design documents into the repository root.
