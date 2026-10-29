# Plan 008: Dual-Mode PO/POT Envelope & Catalog Synchronization (`verba init`, `verba merge`)

> **Executor instructions**: Follow this plan step by step using Test-Driven Development (TDD). Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify Plan 007 is landed, `go test ./...` passes, and `internal/extractor` is operational.

## Status

- **Priority**: P1 (Roadmap Task 1.4)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/007-treesitter-ast-extractor.md
- **Category**: feature
- **Planned at**: commit `09e709b`, 2026-10-29

## Why this matters

GNU Gettext `.po` files remain the universal lingua franca for human translators and TMS platforms (Crowdin, Transifex, Weblate). As established in [ADR-001](../docs/decisions/0001-po-envelope-with-mf2-syntax.md), Verba uses a Dual-Mode PO Envelope:

1. **Mode A (Standard Gettext Plurals)**: Emits `msgid`, `msgid_plural`, and `msgstr[N]` for simple 1D plurals, preserving 100% backward compatibility with legacy tooling.
2. **Mode B (Multidimensional MF2 Envelopes)**: Emits official Unicode LDML 45+ MF2 syntax inside `msgstr` flagged with `#, mf2-format`. Never emit `msgstr[0]` without `msgid_plural`.

This plan implements the POT serializer, `verba init <locale>`, and `verba merge [locale]` synchronization while strictly respecting ADR-001.

## Official Sources & Documentation Citations

- **GNU gettext PO Format Specification**: Official grammar for headers, flags, contexts, and plural strings (`https://www.gnu.org/software/gettext/manual/html_node/PO-Files.html`).
- **Unicode MessageFormat 2.0 (LDML 45+)**: Syntax rules for pattern elements and match blocks (`https://unicode.org/reports/tr45/tr45-1.html`).
- **ADR-001**: Dual-Mode PO Envelope with MF2 Syntax ([`docs/decisions/0001-po-envelope-with-mf2-syntax.md`](../docs/decisions/0001-po-envelope-with-mf2-syntax.md)).

## Current state

- Plan 007 extracts messages into memory.
- `verba init` and `verba merge` are placeholders in `internal/cli/root.go`.
- No PO generator, serializer, or catalog merger exists.

## Commands you will need

| Purpose         | Command                        | Expected on success    |
| :-------------- | :----------------------------- | :--------------------- |
| Run tests (TDD) | `go test -v ./internal/po/...` | all tests pass, exit 0 |
| Format Go code  | `gofmt -l internal/po`         | empty output           |
| Lint markdown   | `npm run lint:md`              | exit 0, 0 issues       |

## Scope

**In scope**:

- `internal/po/model.go`: PO catalog, entry, comment, and header data models.
- `internal/po/serializer.go`: Deterministic POT/PO formatter supporting Mode A and Mode B envelopes.
- `internal/po/merger.go`: Catalog synchronization algorithm (`msgmerge` behavior) preserving existing translations, flags, and comments.
- `internal/po/po_test.go`: TDD test suite verifying POT generation, Mode B `#, mf2-format` envelopes, and merge behavior.
- Wire `verba init <locale>` and `verba merge [locale]` in `internal/cli/root.go`.

**Out of scope**:

- Compiling PO files to binary `.smo` (belongs to Plan 009).

## Git workflow

- Branch: `advisor/008-po-envelope-sync`
- Commit message: `feat(po): implement Dual-Mode PO serializer and catalog merge sync`

## TDD Implementation Steps

### Step 1: RED — Write Tests for PO Serializer & Merger

Create `internal/po/po_test.go`:

```go
package po_test

import (
  "strings"
  "testing"

  "github.com/MiloCasagrande/verba/internal/extractor"
  "github.com/MiloCasagrande/verba/internal/po"
)

func TestSerializePOTModeB(t *testing.T) {
  messages := []extractor.Message{
    {
      ID:         "items_count",
      Context:    "cart",
      SourceFile: "app.go",
      Line:       42,
      Comment:    "Cart item count",
      LatentVars: []string{"count"},
    },
  }

  potContent, err := po.GeneratePOT(messages, "en")
  if err != nil {
    t.Fatalf("GeneratePOT failed: %v", err)
  }

  // Invariant checks from ADR-001
  if !strings.Contains(potContent, "msgctxt \"cart\"") {
    t.Errorf("missing msgctxt in output: %s", potContent)
  }
  if !strings.Contains(potContent, "#, mf2-format") {
    t.Errorf("missing #, mf2-format flag in output: %s", potContent)
  }
  if strings.Contains(potContent, "msgstr[0]") {
    t.Errorf("violates invariant: msgstr[0] emitted without msgid_plural: %s", potContent)
  }
  if !strings.Contains(potContent, "#. Cart item count") {
    t.Errorf("missing translator comment: %s", potContent)
  }
}

func TestMergeCatalogPreservesTranslations(t *testing.T) {
  existingPO := `
msgid ""
msgstr "Content-Type: text/plain; charset=UTF-8\n"

msgid "Hello, world!"
msgstr "Ciao, mondo!"
`
  newTemplate := []extractor.Message{
    {ID: "Hello, world!", SourceFile: "main.go", Line: 10},
    {ID: "New message", SourceFile: "main.go", Line: 15},
  }

  merged, err := po.MergeCatalog(existingPO, newTemplate)
  if err != nil {
    t.Fatalf("MergeCatalog failed: %v", err)
  }

  if !strings.Contains(merged, "msgstr \"Ciao, mondo!\"") {
    t.Errorf("translation was lost during merge: %s", merged)
  }
  if !strings.Contains(merged, "msgid \"New message\"") {
    t.Errorf("new string was not added during merge: %s", merged)
  }
}
```

Run test to confirm RED state:

```bash
go test -v ./internal/po/...
```

**Verify**: Fails to compile because `internal/po` does not exist yet.

### Step 2: GREEN — Implement `internal/po` Models & Serializer

Implement `internal/po/model.go` and `internal/po/serializer.go`:

- Construct POT headers (`Project-Id-Version`, `Report-Msgid-Bugs-To`, `POT-Creation-Date`, `Content-Type: text/plain; charset=UTF-8`).
- Format entries with `#:` (source locations), `"#."` (translator comments), `#, mf2-format` (when latent variables exist or MF2 syntax is detected), `msgctxt`, `msgid`, and `msgstr`.
- Strictly enforce ADR-001 invariant: **Never emit `msgstr[0]` without `msgid_plural`**.

### Step 3: GREEN — Implement `internal/po/merger.go`

Implement `MergeCatalog` that parses existing PO content, indexes existing translations by composite key `(msgctxt, msgid)`, preserves header and existing translations, and appends newly extracted entries.

Run tests to confirm GREEN state:

```bash
go test -v ./internal/po/...
```

**Verify**: All tests in `internal/po` PASS with exit code 0.

### Step 4: Wire CLI Commands

In `internal/cli/root.go`:

- Wire `verba init <locale>`: Reads POT template, writes initialized `<localesDir>/<locale>.po` with correct language headers.
- Wire `verba merge [locale]`: Scans source code, updates POT, and merges into `<localesDir>/*.po`.

Run CLI verification:

```bash
go build -o bin/verba ./cmd/verba
./bin/verba init fr
```

### Step 5: REFACTOR & Verify Formatting

```bash
gofmt -w internal/po/ internal/cli/
npm run prettify:md
npm run lint:md
```

## Test plan

- Run `go test -v ./internal/po/...`
- Verify ADR-001 compliance (no `msgstr[0]` without `msgid_plural`, `#, mf2-format` present)
- Run `go test -v ./...` to verify all packages pass

## Done criteria

- [x] `internal/po/serializer.go` generates valid POT/PO files adhering to GNU gettext and ADR-001.
- [x] `internal/po/merger.go` synchronizes catalogs without losing existing translations.
- [x] `po_test.go` achieves 100% test pass rate.
- [x] `verba init` and `verba merge` CLI subcommands function as expected.
- [x] `plans/README.md` status row updated to DONE.

## STOP conditions

- If serialized PO output produces `msgstr[0]` without `msgid_plural`, stop and fix serializer logic.
- Do not lose existing translations or fuzzy flags during `verba merge`.
