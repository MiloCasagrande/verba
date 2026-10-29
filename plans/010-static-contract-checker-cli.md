# Plan 010: Static Contract Checker (`verba check`)

> **Executor instructions**: Follow this plan step by step using Test-Driven Development (TDD). Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify that Plans 007 and 008 have landed and `go test ./...` passes.

## Status

- **Priority**: P2 (Roadmap Task 1.6)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/007-treesitter-ast-extractor.md, plans/008-dual-mode-po-envelope-sync.md
- **Category**: quality
- **Planned at**: commit `15af752`, 2026-10-29

## Why this matters

A common defect in localization occurs when a translator references a variable (e.g. `{$username}`) that does not exist or was renamed in source code, or conversely when code passes arguments that are ignored or corrupted in translations. As outlined in Roadmap Task 1.6, `verba check` performs static contract validation across the repository, ensuring that every variable in every `.po` translation matches call-site parameters and latent variable declarations (`vars: [...]`) before deployment.

## Official Sources & Documentation Citations

- **Unicode MessageFormat 2.0 (LDML 45+)**: Variable references (`$var`) and expression syntax (`https://unicode.org/reports/tr45/tr45-1.html`).
- **Verba Boundary & Discovery Specification**: [`docs/specs/discovery_and_boundaries.md`](../docs/specs/discovery_and_boundaries.md).
- **Roadmap Task 1.6**: Static Contract Validation ([`docs/plans/development_roadmap.md`](../docs/plans/development_roadmap.md)).

## Current state

- Extraction engine (Plan 007) discovers source call-sites and latent variables.
- PO parser (Plan 008) parses translation entries and MF2 expressions.
- `verba check` in `internal/cli/root.go` is currently a placeholder.

## Commands you will need

| Purpose         | Command                             | Expected on success    |
| :-------------- | :---------------------------------- | :--------------------- |
| Run tests (TDD) | `go test -v ./internal/checker/...` | all tests pass, exit 0 |
| Format Go code  | `gofmt -l internal/checker`         | empty output           |
| Lint markdown   | `npm run lint:md`                   | exit 0, 0 issues       |

## Scope

**In scope**:

- `internal/checker/checker.go`: Contract verification logic cross-referencing extracted AST call-sites with PO entries.
- `internal/checker/checker_test.go`: TDD unit test suite verifying detection of missing variables, phantom variables, and syntax mismatches.
- Wire `verba check` in `internal/cli/root.go` to report issues and exit non-zero on contract violations.

**Out of scope**:

- Binary generation (handled in Plan 009).

## Git workflow

- Branch: `advisor/010-contract-checker`
- Commit message: `feat(checker): implement static contract validation for call-site parameters`

## TDD Implementation Steps

### Step 1: RED — Write Tests for Contract Checker

Create `internal/checker/checker_test.go`:

```go
package checker_test

import (
  "testing"

  "github.com/MiloCasagrande/verba/internal/checker"
  "github.com/MiloCasagrande/verba/internal/extractor"
  "github.com/MiloCasagrande/verba/internal/po"
)

func TestCheckerDetectsMissingVariable(t *testing.T) {
  callSites := []extractor.Message{
    {
      ID:         "welcome_msg",
      LatentVars: []string{"name"},
    },
  }

  entries := []po.Entry{
    {
      MsgID:  "welcome_msg",
      Flags:  []string{"mf2-format"},
      MsgStr: "Welcome back, {$nonexistent}!",
    },
  }

  issues := checker.ValidateContract(callSites, entries)
  if len(issues) == 0 {
    t.Fatalf("expected contract violation for undefined variable, got 0 issues")
  }

  if issues[0].Severity != checker.SeverityError {
    t.Errorf("expected error severity, got %v", issues[0].Severity)
  }
}

func TestCheckerPassesValidContract(t *testing.T) {
  callSites := []extractor.Message{
    {
      ID:         "items_count",
      LatentVars: []string{"count"},
    },
  }

  entries := []po.Entry{
    {
      MsgID:  "items_count",
      Flags:  []string{"mf2-format"},
      MsgStr: ".match $count\none {{1 item}}\n* {{{$count} items}}",
    },
  }

  issues := checker.ValidateContract(callSites, entries)
  if len(issues) != 0 {
    t.Fatalf("expected 0 issues for valid contract, got %d: %v", len(issues), issues)
  }
}
```

Run test to confirm RED state:

```bash
go test -v ./internal/checker/...
```

**Verify**: Fails to compile because `internal/checker` does not exist yet.

### Step 2: GREEN — Implement `internal/checker/checker.go`

Implement `ValidateContract`:

1. Index call-sites by `(context, id)` and collect allowed variable names (from `LatentVars` or inline parameters).
2. Scan PO entries: extract all variable references `$var` using regex or MF2 tokenizer.
3. Compare references against declared variables:
   - If a translation references `$var` not present in source call-site, report `SeverityError`.
   - If a source call-site defines variables never referenced in any variant, report `SeverityWarning`.
4. Return list of structured `Issue` items (`File`, `Line`, `MsgID`, `Message`, `Severity`).

Run tests to confirm GREEN state:

```bash
go test -v ./internal/checker/...
```

**Verify**: All tests in `internal/checker` PASS with exit code 0.

### Step 3: Wire CLI `verba check`

In `internal/cli/root.go`:

- Wire `checkCmd` to:
  1. Discover project root and config.
  2. Extract all source messages across the codebase.
  3. Load all PO files in `localesDir`.
  4. Run `checker.ValidateContract`.
  5. Print colored/formatted report. If any `SeverityError` is found, return exit code 1.

Run CLI verification:

```bash
go build -o bin/verba ./cmd/verba
./bin/verba check
```

### Step 4: REFACTOR & Verify Formatting

```bash
gofmt -w internal/checker/ internal/cli/
npm run prettify:md
npm run lint:md
```

## Test plan

- Run `go test -v ./internal/checker/...`
- Test with missing variables, extra variables, and matching variables
- Run `go test -v ./...` to verify all packages pass

## Done criteria

- [ ] `internal/checker/checker.go` implements static contract validation.
- [ ] `checker_test.go` achieves 100% test pass rate.
- [ ] `verba check` CLI subcommand reports errors and returns non-zero code on violations.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If valid MF2 variables (e.g. within `.match` conditions) are falsely flagged, adjust tokenizer.
- Do not modify existing `.po` files during check; this is a read-only validation tool.
