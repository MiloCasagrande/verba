# Plan 002: Establish Project Rules and Agent Contract (AGENTS.md)

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Run `git status` to ensure Plan 001 has landed and working tree is clean.

## Status

- **Priority**: P1
- **Effort**: S (30 minutes)
- **Risk**: LOW
- **Depends on**: plans/001-git-init-and-gitignore.md
- **Category**: dx
- **Planned at**: commit `uncommitted`, 2026-10-29

## Why this matters

Verba is an architecture with strict invariants (32-byte 8-byte aligned headers, standard Little-Endian, zero runtime ICU dependencies, canonical CLDR modulo bytecode, and Dual-Mode PO envelopes). Without an `AGENTS.md` rules contract, autonomous subagents and less-capable executor models risk introducing regressions—such as reintroducing unaligned offsets, wrapping host `Intl` directly, or deviating from settled Architecture Decision Records (ADRs).

## Current state

The project decisions are currently scattered across:

- `docs/intent/verba_intent.md`
- `docs/decisions/` (ADR-001 through ADR-004)
- `docs/specs/`
  There is no top-level `AGENTS.md` or `CLAUDE.md` to guide AI agents on execution commands, architectural constraints, and forbidden anti-patterns.

## Commands you will need

| Purpose          | Command               | Expected on success    |
| :--------------- | :-------------------- | :--------------------- |
| Lint Markdown    | `npm run lint:md`     | exit 0, 0 issues found |
| Format Markdown  | `npm run prettify:md` | exit 0                 |
| Check Git status | `git status`          | clean working tree     |

## Scope

**In scope**:

- `AGENTS.md` (create at repository root)
- `CLAUDE.md` (create symlink or mirror at repository root)

**Out of scope**:

- Modifying existing ADRs or specifications under `docs/`
- Authoring application source code

## Git workflow

- Branch: `advisor/002-agents-contract`
- Commit message: `docs: establish AGENTS.md project rules and execution contract`

## Steps

### Step 1: Create `AGENTS.md` at Repository Root

Create `AGENTS.md` with the following comprehensive content:

````markdown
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
│   ├── decisions/       # Architecture Decision Records (ADR-001 to ADR-004)
│   ├── ideas/           # Refined product concepts (verba.md)
│   ├── intent/          # Confirmed Statement of Intent (verba_intent.md)
│   ├── plans/           # Phased roadmap (development_roadmap.md)
│   └── specs/           # Technical specifications (sMO binary format, extraction)
├── plans/               # Handoff implementation plans for executor agents
├── package.json         # Node.js documentation & linting toolchain
└── AGENTS.md            # This agent rules file
```

---

## 3. Verification Commands

Before concluding any task or PR, run the following verification gates:

- **Lint Markdown Docs**: `npm run lint:md` (Must exit 0 with 0 errors)
- **Format Markdown Docs**: `npm run prettify:md` (Must exit 0)
- **Go Tests (when available)**: `go test -v ./...`
- **Go Zero-Allocation Benchmarks**: `go test -bench=. -benchmem ./...`

---

## 4. Key References

- **ADRs**: Read [`docs/decisions/`](docs/decisions/) before modifying binary formats, PO envelopes, or extraction rules.
- **Binary Format**: Read [`docs/specs/data_model_and_format.md`](docs/specs/data_model_and_format.md) for exact byte structures.
- **Extraction Rules**: Read [`docs/specs/discovery_and_boundaries.md`](docs/specs/discovery_and_boundaries.md).
````

**Verify**: `cat AGENTS.md | grep "Architectural Invariants"` $\rightarrow$ outputs section header.

### Step 2: Create `CLAUDE.md` as a Symlink or Mirror

Link `CLAUDE.md` to `AGENTS.md` for toolchain compatibility:

```bash
ln -s AGENTS.md CLAUDE.md
```

**Verify**: `ls -l CLAUDE.md` $\rightarrow$ shows symlink pointing to `AGENTS.md`.

### Step 3: Run Markdown Linter and Formatter

```bash
npm run prettify:md
npm run lint:md
```

**Verify**: `npm run lint:md` $\rightarrow$ exits with code 0.

## Test plan

- Run `npm run lint:md` to verify `AGENTS.md` adheres to Markdownlint.
- Read `CLAUDE.md` and verify it displays the exact content of `AGENTS.md`.

## Done criteria

- [ ] `AGENTS.md` exists at repository root with all architectural invariants and verification commands.
- [ ] `CLAUDE.md` exists and mirrors/links `AGENTS.md`.
- [ ] `npm run lint:md` passes with 0 errors.
- [ ] `git status` shows clean commit on `advisor/002-agents-contract` branch or staged for commit.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If `npm run lint:md` reports errors in `AGENTS.md`, fix formatting issues before committing.
- Do not modify files in `docs/` during this plan.

## Maintenance notes

- Whenever a new ADR is added to `docs/decisions/` or a new test suite is created, update the Invariants and Verification Commands sections in `AGENTS.md`.
