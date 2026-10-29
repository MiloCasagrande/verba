# Plan 005: Scaffolding Go CLI Project and Cross-Compilation Harness

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify that Go is installed (`go version >= 1.22`) and that no `go.mod` exists yet at repository root.

## Status

- **Priority**: P1 (Roadmap Task 1.2)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/001-git-init-and-gitignore.md, plans/002-agents-rules-contract.md
- **Category**: tech-debt
- **Planned at**: commit `uncommitted`, 2026-10-29

## Why this matters

Roadmap Task 1.2 requires the `verba` CLI to be implemented in Go and cross-compiled across macOS, Linux, and Windows. Without an initialized Go workspace (`go.mod`), standard package layout (`cmd/verba`, `internal/`), and command scaffolding, development of the Tree-sitter extractor (Task 1.3) and compiler (Task 1.5) cannot commence. Setting up the module and CLI skeleton unblocks Phase 1 development.

## Current state

- No Go workspace or `go.mod` exists.
- Specification in [`docs/specs/extraction_engine.md`](docs/specs/extraction_engine.md) defines 5 core commands:
  - `verba extract`
  - `verba init <locale>`
  - `verba merge [locale]`
  - `verba check`
  - `verba compile`
- Go compiler is available on system.

## Commands you will need

| Purpose           | Command                             | Expected on success               |
| :---------------- | :---------------------------------- | :-------------------------------- |
| Build CLI         | `go build -o bin/verba ./cmd/verba` | exit 0, outputs `bin/verba`       |
| Test CLI version  | `./bin/verba --version`             | outputs `verba version 0.1.0-dev` |
| Run Go tests      | `go test -v ./...`                  | all tests pass, exit 0            |
| Verify formatting | `gofmt -l .`                        | no unformatted files              |

## Scope

**In scope**:

- `go.mod` & `go.sum` (create Go module `github.com/MiloCasagrande/verba`)
- `cmd/verba/main.go` (CLI entrypoint with subcommands: `extract`, `init`, `merge`, `check`, `compile`)
- `internal/version/version.go` (version info package)
- `.goreleaser.yaml` (GoReleaser configuration for cross-compilation)
- Updating `.github/workflows/ci.yml` to include Go build & test steps

**Out of scope**:

- Writing full Tree-sitter AST queries or extraction algorithms (belongs to Task 1.3)
- Writing the full MF2 compiler (belongs to Task 1.5)

## Git workflow

- Branch: `advisor/005-go-cli-scaffolding`
- Commit message: `feat(cli): scaffold Go module and verba CLI command structure`

## Steps

### Step 1: Initialize Go Module

Initialize the Go module at the repository root:

```bash
go mod init github.com/MiloCasagrande/verba
```

**Verify**: `test -f go.mod` $\rightarrow$ exit 0.

### Step 2: Create CLI Directory Layout

```bash
mkdir -p cmd/verba internal/version internal/cli
```

**Verify**: `test -d cmd/verba && test -d internal/cli` $\rightarrow$ exit 0.

### Step 3: Implement Version Package (`internal/version/version.go`)

Create `internal/version/version.go`:

```go
package version

var (
  // Version is the current semantic version of Verba.
  Version = "0.1.0-dev"
  // Commit is the git commit SHA at build time.
  Commit = "none"
  // Date is the ISO8601 build timestamp.
  Date = "unknown"
)
```

**Verify**: `go build ./internal/version` $\rightarrow$ exit 0.

### Step 4: Implement CLI Subcommands Skeleton (`internal/cli/root.go`)

Using standard library `flag` or `github.com/spf13/cobra`, scaffold the root and subcommands:

```go
package cli

import (
  "fmt"
  "os"

  "github.com/MiloCasagrande/verba/internal/version"
  "github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
  Use:     "verba",
  Short:   "Verba: A language layer for your software. Words, everywhere.",
  Version: version.Version,
}

func Execute() {
  if err := rootCmd.Execute(); err != nil {
    fmt.Fprintln(os.Stderr, err)
    os.Exit(1)
  }
}

func init() {
  rootCmd.AddCommand(extractCmd)
  rootCmd.AddCommand(initCmd)
  rootCmd.AddCommand(mergeCmd)
  rootCmd.AddCommand(checkCmd)
  rootCmd.AddCommand(compileCmd)
}

var extractCmd = &cobra.Command{
  Use:   "extract",
  Short: "Extract translatable strings from source code into a master POT template",
  RunE: func(cmd *cobra.Command, args []string) error {
    fmt.Println("verba: extract command placeholder")
    return nil
  },
}

var initCmd = &cobra.Command{
  Use:   "init <locale>",
  Short: "Initialize a new target locale PO file from the master POT template",
  Args:  cobra.ExactArgs(1),
  RunE: func(cmd *cobra.Command, args []string) error {
    fmt.Printf("verba: init locale %s\n", args[0])
    return nil
  },
}

var mergeCmd = &cobra.Command{
  Use:   "merge [locale]",
  Short: "Synchronize locale PO files with latest POT template",
  RunE: func(cmd *cobra.Command, args []string) error {
    fmt.Println("verba: merge command placeholder")
    return nil
  },
}

var checkCmd = &cobra.Command{
  Use:   "check",
  Short: "Statically validate that all variables in PO files match source code call-sites",
  RunE: func(cmd *cobra.Command, args []string) error {
    fmt.Println("verba: check command placeholder")
    return nil
  },
}

var compileCmd = &cobra.Command{
  Use:   "compile",
  Short: "Compile PO files into optimized sMO binary bundles",
  RunE: func(cmd *cobra.Command, args []string) error {
    fmt.Println("verba: compile command placeholder")
    return nil
  },
}
```

Add dependencies and tidy:

```bash
go get -u github.com/spf13/cobra
go mod tidy
```

**Verify**: `go build ./internal/cli` $\rightarrow$ exit 0.

### Step 5: Implement `cmd/verba/main.go`

```go
package main

import "github.com/MiloCasagrande/verba/internal/cli"

func main() {
  cli.Execute()
}
```

**Verify**: Run `go build -o bin/verba ./cmd/verba && ./bin/verba --help` $\rightarrow$ shows all 5 subcommands.

### Step 6: Create Basic CLI Unit Test

Create `internal/cli/root_test.go` testing that all subcommands are registered:

```go
package cli

import "testing"

func TestSubcommandsRegistered(t *testing.T) {
  commands := []string{"extract", "init", "merge", "check", "compile"}
  for _, name := range commands {
    cmd, _, err := rootCmd.Find([]string{name})
    if err != nil || cmd == nil || cmd.Name() != name {
      t.Errorf("expected subcommand %q to be registered", name)
    }
  }
}
```

**Verify**: `go test -v ./internal/cli` $\rightarrow$ passes with exit 0.

### Step 7: Update CI Workflow (`.github/workflows/ci.yml`)

Add the Go test job to `.github/workflows/ci.yml`:

```yaml
test-go:
  name: Build & Test Go CLI
  runs-on: ubuntu-latest
  steps:
    - name: Checkout Code
      uses: actions/checkout@v4

    - name: Setup Go
      uses: actions/setup-go@v5
      with:
        go-version: "1.22"
        cache: true

    - name: Verify Dependencies
      run: go mod verify

    - name: Build CLI
      run: go build -v ./cmd/verba

    - name: Run Tests
      run: go test -v -race ./...
```

**Verify**: `npx prettier --write .github/workflows/ci.yml` $\rightarrow$ formatting valid.

## Test plan

- Run `go build -o bin/verba ./cmd/verba`
- Run `./bin/verba --version`
- Run `./bin/verba check` $\rightarrow$ prints placeholder output
- Run `go test -v ./...` $\rightarrow$ all tests pass

## Done criteria

- [ ] `go.mod` exists with module path `github.com/MiloCasagrande/verba`.
- [ ] `bin/verba` builds successfully without errors.
- [ ] `./bin/verba --help` displays `extract`, `init`, `merge`, `check`, and `compile`.
- [ ] Unit tests pass via `go test -v ./...`.
- [ ] `.github/workflows/ci.yml` includes Go test job.
- [ ] `plans/README.md` status row updated to DONE.

## STOP conditions

- If `go mod init` or `go get` fails due to network/proxy boundaries, stop and report.
- If Go version on runner is older than 1.22, stop and report.

## Maintenance notes

- Tree-sitter Cgo bindings will be added to `internal/extractor` in Task 1.3. When added, cross-compilation will require Zig (`zig cc`).
