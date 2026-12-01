# AGENTS.md — Verba Engineering & Agent Guidelines

Welcome to **Verba** (_Words, everywhere_). This document defines the engineering standards, architectural invariants, and verification gates that every AI agent and contributor must follow.

---

## 1. Architectural Invariants (Non-Negotiable)

1. **Zero-Parser Runtimes**: Runtimes (Go, Python, JS, Rust) must NEVER embed an MF2 parser or full Unicode CLDR database. All selection logic, decision trees, and plural modulo rules are pre-compiled into `sMO` binaries Ahead-of-Time by `verba compile`.
2. **Binary Layout Rules (`sMO`)**:
   - Primary header is strictly **32 bytes** with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
   - All multi-byte integers (`uint16`, `uint32`, `uint64`) are **Standard Little-Endian (LE)**.
   - All sub-tables, hash index arrays, and 64-bit integer values MUST align to **8-byte boundaries** (`offset % 8 === 0`). Never construct `BigUint64Array` on unaligned offsets.
3. **CLDR Plural Bytecode**: Plural evaluation must run the per-locale plural bytecode (16-byte `[Op, Arg, Modulus, Min, Max]` instructions compiled from CLDR rules) through the generic evaluator. Runtimes contain no per-language rules and never rely on host `Intl.PluralRules`.
4. **Dual-Mode Envelope**:
   - Mode A (Standard Gettext Plurals): Simple 1D count strings use `msgid_plural` and `msgstr[N]`.
   - Mode B (Multidimensional MF2): Complex rules use official Unicode LDML 45+ MF2 syntax (`.match $var`, `{{...}}`, `*`) inside `msgstr` flagged with `#, mf2-format`. Never emit `msgstr[0]` without `msgid_plural`.
5. **Zero-Allocation Hot Path**: In Go, hash lookups MUST use streaming hashing (`xxhash.Digest` or stack buffers) without heap allocations from string concatenation.

---

## 2. Directory Structure

```text
├── cmd/verba/           # CLI entry point (GPL-3.0-or-later)
├── internal/            # Compiler, extractor, PO model, checker, config, CLDR bytecode (GPL)
├── runtime/             # Zero-parser runtimes: core (C99), go, js, python, rust (MPL-2.0)
├── examples/            # Runnable reference apps, e.g. full-stack SSR (MPL-2.0)
├── scripts/             # CI, benchmark, and fixture generation scripts
├── tests/               # Cross-runtime isomorphism and action tests
├── testdata/            # Golden fixtures (.smo, .json)
├── docs/
│   ├── decisions/       # Architecture Decision Records (ADR-001 to ADR-007)
│   ├── egm/             # EGM reviews, reports, and drift detection
│   ├── guides/          # User guides (getting_started.md, verification_and_testing.md)
│   ├── ideas/           # Refined product concepts (verba.md)
│   ├── intent/          # Confirmed Statement of Intent (verba_intent.md)
│   ├── plans/           # Phased roadmap and tactical implementation plans
│   └── specs/           # Technical specifications (sMO binary format, extraction)
├── action.yml           # verba-action composite GitHub Action
├── package.json         # Docs linting, commitlint, and husky hooks
└── AGENTS.md            # This agent rules file (CLAUDE.md is a symlink to it)
```

---

## 3. Verification Commands

Before concluding any task or PR, run the following verification gates:

- **Lint Markdown Docs**: `npm run lint:md` (Must exit 0 with 0 errors)
- **Format Markdown Docs**: `npm run format:md` (Must exit 0)
- **Go Tests**: `go test -race ./...`
- **Go Zero-Allocation Benchmarks**: `go test -bench=. -benchmem ./...`
- **C Core Tests**: `make -C runtime/core test`
- **JS/TS Tests**: `npm test --prefix runtime/js`
- **Python Tests**: `python3 -m unittest discover -s runtime/python/tests`
- **Rust Tests**: `cargo test --manifest-path runtime/rust/Cargo.toml`
- **Cross-Runtime Isomorphism**: `python3 tests/verify_isomorphism.py`

---

## 4. Commits and Licensing

- **Conventional Commits**: Every commit message must pass commitlint (`@commitlint/config-conventional`); the husky `commit-msg` hook enforces it. Keep history linear: rebase, never create merge commits.
- **No Attribution Trailers**: Never add `Co-Authored-By` lines or AI "generated with" notices to commits or pull requests, even if your tool does so by default. The human contributor owns the code (see [CONTRIBUTING.md](CONTRIBUTING.md#ai-assisted-contributions)).
- **SPDX Headers**: Every new source file starts with `SPDX-FileCopyrightText` and `SPDX-License-Identifier` lines. Use `MPL-2.0` under `runtime/` and `examples/`, and `GPL-3.0-or-later` everywhere else.
- **License Boundary**: Code under `runtime/` must never import from `internal/` or `cmd/`, so the MPL-2.0 runtimes stay free of GPL code.

---

## 5. Key References

- **ADRs**: Read [`docs/decisions/`](docs/decisions/) before modifying binary formats, PO envelopes, or extraction rules.
- **Binary Format**: Read [`docs/specs/data_model_and_format.md`](docs/specs/data_model_and_format.md) for exact byte structures.
- **Extraction Rules**: Read [`docs/specs/discovery_and_boundaries.md`](docs/specs/discovery_and_boundaries.md).

---

## 6. EGM (Elephant-and-Goldfish Model) Guidelines

All EGM review reports, resolution documents, drift reports, design drafts, and concept briefs MUST strictly be stored under the `docs/` hierarchy (e.g. `docs/egm/`, `docs/plans/`, `docs/decisions/`). Never emit EGM reports or design documents into the repository root.
