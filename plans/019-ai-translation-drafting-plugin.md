# Plan 019: AI Translation Drafting Tool (`verba translate --draft`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement the `verba translate` CLI subcommand for automated AI-assisted translation drafting of untranslated PO entries, featuring token masking that strictly preserves MessageFormat 2.0 (MF2) syntax and static contract safety.

**Architecture:** A pluggable translation drafting pipeline integrated into the Go CLI. Uses variable token masking (`{name}` -> `__VERBA_VAR_0__`) to protect syntax during LLM translation, validates drafted entries with `internal/checker` to ensure no variables were dropped, and marks generated entries with `#, fuzzy` and `#, mf2-format` for human review.

**Tech Stack:** Go (`internal/translate`, `internal/cli`), REST API / Gemini API, Mock provider for testing.

**Spec:** [`docs/specs/extraction_engine.md`](../docs/specs/extraction_engine.md), [`docs/decisions/0001-po-envelope-with-mf2-syntax.md`](../docs/decisions/0001-po-envelope-with-mf2-syntax.md), and [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md).

---

## Global Constraints

- **Syntax Protection**: The translation pipeline MUST never corrupt MF2 selectors (`.match`), branch patterns (`one`, `other`, `*`), or variable delimiters (`{0}`, `{$var}`).
- **Static Contract Verification**: Every drafted translation MUST pass `internal/checker` before being written to disk; any drafted entry failing validation must be rejected or reported.
- **Human Review Safeguard**: All AI-generated entries MUST be flagged with `#, fuzzy` so human translators can easily audit them in standard PO editors (Poedit, Weblate, Lokalize).
- **Offline / Deterministic Testing**: Unit and integration tests must run with an internal mock provider with zero network or external API key dependencies.

---

## Status

- **Priority**: P2 (Roadmap Task 3.4)
- **Effort**: M (1 day)
- **Risk**: LOW
- **Depends on**: plans/008-dual-mode-po-envelope-sync.md, plans/010-static-contract-checker-cli.md
- **Category**: cli-tooling
- **Planned at**: commit `d6ac6c8`, 2026-10-30

## Commands you will need

| Purpose             | Command                               | Expected on success    |
| :------------------ | :------------------------------------ | :--------------------- |
| Run translate tests | `go test -v ./internal/translate/...` | all tests pass, exit 0 |
| Run CLI tests       | `go test -v ./internal/cli/...`       | all tests pass, exit 0 |
| Lint markdown       | `npm run lint:md`                     | exit 0, 0 issues       |

## Scope

**In scope**:

- `internal/translate/masker.go`: Variable and MF2 bracket masking / unmasking engine.
- `internal/translate/provider.go`: Pluggable translation provider interface (`Provider`) and built-in `MockProvider`.
- `internal/translate/gemini.go`: Gemini API translation provider (invoked when `GEMINI_API_KEY` is provided).
- `internal/translate/drafter.go`: Core drafting coordinator scanning `.po` catalogs, identifying untranslated entries, calling provider, and updating entries with `#, fuzzy`.
- `internal/translate/translate_test.go`: Tests for masking, unmasking, and contract validation.
- `internal/cli/translate.go`: Registering `verba translate [--target <lang>] [--draft] [--provider <name>]`.

**Out of scope**:

- Fully autonomous unsupervised deployment to production without human review (strictly draft-assisted).

## Git workflow

- Branch: `advisor/019-ai-translation-drafting`
- Commit message: `feat(cli): implement verba translate --draft with syntax-safe token masking`

## Implementation Steps

### Step 1: RED — Write Masker and Drafter Tests

Create `internal/translate/translate_test.go`:

1. `TestMaskAndUnmaskVariables`: Asserts that `{name}` and `{$count}` are masked to opaque tokens and restored accurately.
2. `TestDraftPreservesMF2Syntax`: Tests drafting `.match $count\none {{...}}\n* {{...}}` ensuring patterns and bodies remain syntactically valid.
3. `TestDraftFlagsFuzzy`: Asserts that generated entries include `#, fuzzy` and `#, mf2-format`.
4. `TestDraftPassesContractChecker`: Asserts that drafted catalog passes `checker.ValidateCatalog`.

Run test:

```bash
go test -v ./internal/translate/...
```

**Verify**: Fails because package does not exist yet.

### Step 2: GREEN — Implement Token Masker & Provider Engine

Create `internal/translate/masker.go`, `internal/translate/provider.go`, and `internal/translate/drafter.go`:

- Token masking using regex replacement and token map.
- `MockProvider` generating predictable translations for testing (`[DRAFT <lang>] <text>`).
- Integrating with `internal/po.Catalog` and updating entries.

Run tests:

```bash
go test -v ./internal/translate/...
```

**Verify**: Tests PASS with exit code 0.

### Step 3: GREEN — Wire CLI Subcommand `verba translate`

Create `internal/cli/translate.go`:

- Define flags: `--target`, `--draft`, `--provider`.
- Wire into root CLI in `internal/cli/root.go`.
- Add test in `internal/cli/cli_test.go`.

Run tests:

```bash
go test -v ./internal/cli/...
```

**Verify**: All CLI tests PASS.

### Step 4: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [ ] `verba translate` command implemented and tested.
- [ ] Token masking guarantees MF2 syntax and variable preservation.
- [ ] Generated drafts flagged with `#, fuzzy`.
- [ ] `plans/README.md` status row updated to DONE.
