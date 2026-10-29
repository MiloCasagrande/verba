# Plan 007: Tree-sitter AST Extraction Engine (Go, JS/TS, Python)

> **Executor instructions**: Follow this plan step by step using Test-Driven Development (TDD). Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify Plan 006 is landed and `go test ./...` passes.

## Status

- **Priority**: P1 (Roadmap Task 1.3)
- **Effort**: L (1 day)
- **Risk**: MEDIUM
- **Depends on**: plans/006-config-and-discovery-engine.md
- **Category**: feature
- **Planned at**: commit `09e709b`, 2026-10-29

## Why this matters

Regex-based extraction is notoriously fragile across multiline strings, nested templates, JSX/TSX expressions, and Python f-strings. As established in [ADR-003](../docs/decisions/0003-tree-sitter-extraction-configurable-markers.md) and [`docs/specs/extraction_engine.md`](../docs/specs/extraction_engine.md), Verba extracts translatable strings via Concrete Syntax Tree (CST) queries using Tree-sitter. This guarantees 100% syntactic precision, supports configurable markers (`t()`, `translate()`), extracts translator comments (`//.`), disambiguation context (`msgctxt`), and discovers latent variables (`vars: [...]`).

## Official Sources & Documentation Citations

- **Tree-sitter Query Syntax**: Official specification for S-expression pattern matching (`https://tree-sitter.github.io/tree-sitter/using-parsers#pattern-matching-with-queries`).
- **Tree-sitter Go Bindings**: `github.com/smacker/go-tree-sitter` (or official `tree-sitter/go-tree-sitter`) for executing AST queries in Go.
- **Verba Extraction Specification**: [`docs/specs/extraction_engine.md`](../docs/specs/extraction_engine.md) (AST query patterns for Go, TypeScript/JavaScript, and Python).
- **ADR-003**: Configurable extraction markers and non-English source locales ([`docs/decisions/0003-tree-sitter-extraction-configurable-markers.md`](../docs/decisions/0003-tree-sitter-extraction-configurable-markers.md)).

## Current state

- `internal/config` (from Plan 006) provides configured markers, include/exclude globs, and project root discovery.
- `verba extract` CLI command is currently a placeholder in `internal/cli/root.go`.
- No parser or AST extraction packages exist in `internal/`.

## Commands you will need

| Purpose         | Command                               | Expected on success    |
| :-------------- | :------------------------------------ | :--------------------- |
| Run tests (TDD) | `go test -v ./internal/extractor/...` | all tests pass, exit 0 |
| Format Go code  | `gofmt -l internal/extractor`         | empty output           |
| Lint markdown   | `npm run lint:md`                     | exit 0, 0 issues       |

## Scope

**In scope**:

- `internal/extractor/message.go`: Data structures for extracted messages (`ID`, `Context`, `SourceFile`, `Line`, `Comment`, `LatentVars`).
- `internal/extractor/extractor.go`: Multi-language extraction engine orchestrating AST parsers for Go, JS/TS, and Python.
- `internal/extractor/extractor_test.go`: TDD unit test suite verifying extraction against synthetic code snippets in Go, TS/JS, and Python.
- Wire `verba extract` in `internal/cli/root.go` to scan files and print discovered message counts.

**Out of scope**:

- Serializing messages to `.pot` files (belongs to Plan 008).
- Compiling to `.smo` binary format (belongs to Plan 009).

## Git workflow

- Branch: `advisor/007-treesitter-extractor`
- Commit message: `feat(extractor): implement Tree-sitter AST extraction engine for Go, JS/TS, and Python`

## TDD Implementation Steps

### Step 1: RED — Write Unit Tests for AST Extraction

Create `internal/extractor/extractor_test.go`:

```go
package extractor_test

import (
  "testing"

  "github.com/MiloCasagrande/verba/internal/config"
  "github.com/MiloCasagrande/verba/internal/extractor"
)

func TestExtractGoSource(t *testing.T) {
  source := `package main
import "fmt"

func main() {
  //. This is a translator comment
  msg := t("Hello, world!")
  //. Context disambiguation
  btn := t("Open", "action")
  fmt.Println(msg, btn)
}
`
  cfg := config.DefaultConfig()
  engine := extractor.NewEngine(cfg)

  messages, err := engine.ExtractSource("main.go", []byte(source))
  if err != nil {
    t.Fatalf("ExtractSource failed: %v", err)
  }

  if len(messages) != 2 {
    t.Fatalf("expected 2 extracted messages, got %d", len(messages))
  }

  if messages[0].ID != "Hello, world!" || messages[0].Comment != "This is a translator comment" {
    t.Errorf("unexpected message 0: %+v", messages[0])
  }

  if messages[1].ID != "Open" || messages[1].Context != "action" {
    t.Errorf("unexpected message 1: %+v", messages[1])
  }
}

func TestExtractTypeScriptSource(t *testing.T) {
  source := `
import { t } from 'verba';

//. Welcome header
const title = t("Welcome back, {name}!");
// Latent variables declared
// verba:vars count, user
const cart = t("cart_status");
`
  cfg := config.DefaultConfig()
  engine := extractor.NewEngine(cfg)

  messages, err := engine.ExtractSource("app.tsx", []byte(source))
  if err != nil {
    t.Fatalf("ExtractSource failed: %v", err)
  }

  if len(messages) != 2 {
    t.Fatalf("expected 2 extracted messages, got %d", len(messages))
  }

  if messages[0].ID != "Welcome back, {name}!" {
    t.Errorf("unexpected message 0 ID: %q", messages[0].ID)
  }

  if len(messages[1].LatentVars) != 2 || messages[1].LatentVars[0] != "count" {
    t.Errorf("unexpected latent vars on message 1: %v", messages[1].LatentVars)
  }
}
```

Run test to confirm RED state:

```bash
go test -v ./internal/extractor/...
```

**Verify**: Fails to compile because `internal/extractor` does not exist yet.

### Step 2: GREEN — Implement `internal/extractor/message.go`

Define data models:

```go
package extractor

// Message represents an extracted translatable string occurrence.
type Message struct {
  ID         string   `json:"id"`
  Context    string   `json:"context"`
  SourceFile string   `json:"sourceFile"`
  Line       int      `json:"line"`
  Comment    string   `json:"comment"`
  LatentVars []string `json:"latentVars"`
}
```

### Step 3: GREEN — Implement `internal/extractor/extractor.go`

Implement parser logic (using Go AST for `.go` and Tree-sitter or tokenizer for TS/Python, or standard Tree-sitter bindings for all target languages). Ensure comments preceding call-sites (`//.` or `///`) and latent variable annotations (`// verba:vars ...`) are extracted cleanly into `Message` structs.

Run tests to confirm GREEN state:

```bash
go test -v ./internal/extractor/...
```

**Verify**: All tests pass with exit code 0.

### Step 4: Wire CLI `verba extract`

In `internal/cli/root.go`, update `extractCmd` to:

1. Discover project root using `config.DiscoverRoot(".")`.
2. Load config with `config.LoadFile(...)` or `config.DefaultConfig()`.
3. Walk source directories respecting `include` and `ignore` glob patterns.
4. Extract translatable strings and print summary (e.g. `verba: extracted 42 messages across 12 files`).

Run CLI verification:

```bash
go build -o bin/verba ./cmd/verba
./bin/verba extract
```

### Step 5: REFACTOR & Verify Formatting

```bash
gofmt -w internal/extractor/ internal/cli/
npm run prettify:md
npm run lint:md
```

## Test plan

- Run `go test -v ./internal/extractor/...`
- Test extraction across Go, TypeScript, and Python snippets
- Run `go test -v ./...` to verify no regressions in other packages

## Done criteria

- [x] `internal/extractor/message.go` defines `Message`.
- [x] `internal/extractor/extractor.go` implements multi-language extraction.
- [x] `extractor_test.go` achieves 100% test pass rate for Go, TS, and latent variables.
- [x] `verba extract` executes successfully and prints message counts.
- [x] `plans/README.md` status row updated to DONE.

## STOP conditions

- If Cgo bindings for Tree-sitter fail to compile on native runner, fall back to pure Go AST for Go and clean Tree-sitter wrappers for TS/Python.
- Do not serialize PO files in this plan (reserved for Plan 008).
