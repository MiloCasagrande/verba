# Plan 006: Configuration and Discovery Engine (`verba.config.json`)

> **Executor instructions**: Follow this plan step by step using Test-Driven Development (TDD). Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `plans/README.md`.
>
> **Drift check (run first)**: Verify that `go.mod` exists, working tree is clean on `main`, and `go test ./...` passes.

## Status

- **Priority**: P1 (Roadmap Task 1.3 Foundation)
- **Effort**: M (half-day)
- **Risk**: LOW
- **Depends on**: plans/005-go-cli-scaffolding-cross-compile.md
- **Category**: feature
- **Planned at**: commit `09e709b`, 2026-10-29

## Why this matters

Before the Tree-sitter extractor can scan a repository, `verba` must understand project boundaries, file include/exclude patterns, source languages, and extraction markers. As specified in [`docs/specs/discovery_and_boundaries.md`](../docs/specs/discovery_and_boundaries.md), `verba` supports zero-config operation with sensible defaults, while allowing fine-grained customization through `verba.config.json` (such as non-English source locales, monorepo boundaries, custom markers like `t()`, and ignore lists).

## Official Sources & Documentation Citations

- **Go Standard Library `encoding/json`**: Official docs for strict unmarshaling and struct field tags (`https://pkg.go.dev/encoding/json`).
- **Go Standard Library `path/filepath`**: Official docs for path matching and cross-platform path normalization (`https://pkg.go.dev/path/filepath`).
- **Verba Boundary Specification**: [`docs/specs/discovery_and_boundaries.md`](../docs/specs/discovery_and_boundaries.md) (anchors root discovery to `.git` or `verba.config.json`).
- **ADR-003**: Configurable extraction markers and non-English source locales ([`docs/decisions/0003-tree-sitter-extraction-configurable-markers.md`](../docs/decisions/0003-tree-sitter-extraction-configurable-markers.md)).

## Current state

- `internal/cli/root.go` contains placeholders for `extract`, `init`, `merge`, `check`, `compile`.
- No configuration parser or project boundary discovery logic exists in Go.
- `verba.config.json` format is specified in `docs/specs/discovery_and_boundaries.md` but has no corresponding Go type definitions.

## Commands you will need

| Purpose         | Command                            | Expected on success    |
| :-------------- | :--------------------------------- | :--------------------- |
| Run tests (TDD) | `go test -v ./internal/config/...` | all tests pass, exit 0 |
| Verify format   | `gofmt -l internal/config`         | empty output           |
| Lint markdown   | `npm run lint:md`                  | exit 0, 0 issues       |

## Scope

**In scope**:

- `internal/config/config.go`: Go struct definitions for `verba.config.json` with standard defaults (SourceLocale="en", LocalesDir="locales", Mode="dual", default ignore rules).
- `internal/config/discover.go`: Repository root discovery algorithm (walks up directories until `verba.config.json` or `.git` is found).
- `internal/config/config_test.go`: Comprehensive unit tests covering default config, custom config loading, invalid JSON handling, and boundary discovery.

**Out of scope**:

- Tree-sitter grammar loading or AST query evaluation (belongs to Plan 007).
- Generating PO files (belongs to Plan 008).

## Git workflow

- Branch: `advisor/006-config-discovery`
- Commit message: `feat(config): implement verba.config.json loader and project boundary discovery`

## TDD Implementation Steps

### Step 1: RED — Write Failing Tests for Config and Discovery

Create `internal/config/config_test.go`:

```go
package config_test

import (
  "os"
  "path/filepath"
  "testing"

  "github.com/MiloCasagrande/verba/internal/config"
)

func TestDefaultConfig(t *testing.T) {
  cfg := config.DefaultConfig()

  if cfg.SourceLocale != "en" {
    t.Errorf("expected default SourceLocale 'en', got %q", cfg.SourceLocale)
  }
  if cfg.LocalesDir != "locales" {
    t.Errorf("expected default LocalesDir 'locales', got %q", cfg.LocalesDir)
  }
  if cfg.Mode != config.ModeDual {
    t.Errorf("expected default Mode 'dual', got %q", cfg.Mode)
  }
  if len(cfg.Markers) == 0 {
    t.Errorf("expected default markers to not be empty")
  }
}

func TestLoadConfigFile(t *testing.T) {
  tmpDir := t.TempDir()
  configPath := filepath.Join(tmpDir, "verba.config.json")
  content := `{
    "sourceLocale": "de_DE",
    "targetLocales": ["en_US", "fr_FR"],
    "localesDir": "i18n",
    "markers": ["tr", "localize"],
    "ignore": ["vendor/**", "build/**"]
  }`

  if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
    t.Fatalf("failed to write test config: %v", err)
  }

  cfg, err := config.LoadFile(configPath)
  if err != nil {
    t.Fatalf("LoadFile failed: %v", err)
  }

  if cfg.SourceLocale != "de_DE" {
    t.Errorf("expected SourceLocale 'de_DE', got %q", cfg.SourceLocale)
  }
  if len(cfg.TargetLocales) != 2 || cfg.TargetLocales[0] != "en_US" {
    t.Errorf("unexpected TargetLocales: %v", cfg.TargetLocales)
  }
  if cfg.LocalesDir != "i18n" {
    t.Errorf("expected LocalesDir 'i18n', got %q", cfg.LocalesDir)
  }
}

func TestDiscoverRoot(t *testing.T) {
  tmpDir := t.TempDir()
  subDir := filepath.Join(tmpDir, "nested", "subpkg")
  if err := os.MkdirAll(subDir, 0755); err != nil {
    t.Fatalf("failed to create nested dirs: %v", err)
  }

  // Create verba.config.json at root
  configPath := filepath.Join(tmpDir, "verba.config.json")
  if err := os.WriteFile(configPath, []byte("{}"), 0644); err != nil {
    t.Fatalf("failed to write config: %v", err)
  }

  root, err := config.DiscoverRoot(subDir)
  if err != nil {
    t.Fatalf("DiscoverRoot failed: %v", err)
  }

  if root != tmpDir {
    t.Errorf("expected root %q, got %q", tmpDir, root)
  }
}
```

Run test to confirm RED state:

```bash
go test -v ./internal/config/...
```

**Verify**: Fails to compile because `internal/config` package does not exist.

### Step 2: GREEN — Implement `internal/config/config.go`

Create `internal/config/config.go`:

```go
package config

import (
  "encoding/json"
  "fmt"
  "os"
)

type Mode string

const (
  ModeDual Mode = "dual"
  ModeMF2  Mode = "mf2"
)

// Config defines the configuration schema for verba.config.json.
type Config struct {
  SourceLocale  string   `json:"sourceLocale"`
  TargetLocales []string `json:"targetLocales"`
  LocalesDir    string   `json:"localesDir"`
  Mode          Mode     `json:"mode"`
  Markers       []string `json:"markers"`
  Ignore        []string `json:"ignore"`
  Include       []string `json:"include"`
}

// DefaultConfig returns standard defaults as specified in discovery_and_boundaries.md.
func DefaultConfig() *Config {
  return &Config{
    SourceLocale:  "en",
    TargetLocales: []string{},
    LocalesDir:    "locales",
    Mode:          ModeDual,
    Markers:       []string{"t", "translate", "msg", "verba.T"},
    Ignore: []string{
      "node_modules/**",
      "vendor/**",
      "target/**",
      ".git/**",
      "dist/**",
      "build/**",
      "**/*_test.go",
      "**/*.test.ts",
      "**/*.test.js",
      "**/test_*.py",
    },
    Include: []string{
      "**/*.go",
      "**/*.ts",
      "**/*.tsx",
      "**/*.js",
      "**/*.jsx",
      "**/*.py",
    },
  }
}

// LoadFile reads and unmarshals a verba.config.json file, applying defaults to unset fields.
func LoadFile(path string) (*Config, error) {
  data, err := os.ReadFile(path)
  if err != nil {
    return nil, fmt.Errorf("reading config file %s: %w", path, err)
  }

  cfg := DefaultConfig()
  if err := json.Unmarshal(data, cfg); err != nil {
    return nil, fmt.Errorf("parsing config file %s: %w", path, err)
  }

  return cfg, nil
}
```

### Step 3: GREEN — Implement `internal/config/discover.go`

Create `internal/config/discover.go`:

```go
package config

import (
  "errors"
  "os"
  "path/filepath"
)

const ConfigFileName = "verba.config.json"

// DiscoverRoot walks up from startDir until it finds verba.config.json or .git.
func DiscoverRoot(startDir string) (string, error) {
  current, err := filepath.Abs(startDir)
  if err != nil {
    return "", err
  }

  for {
    configFile := filepath.Join(current, ConfigFileName)
    if _, err := os.Stat(configFile); err == nil {
      return current, nil
    }

    gitDir := filepath.Join(current, ".git")
    if _, err := os.Stat(gitDir); err == nil {
      return current, nil
    }

    parent := filepath.Dir(current)
    if parent == current {
      break
    }
    current = parent
  }

  return "", errors.New("verba project root not found (no verba.config.json or .git directory found)")
}
```

Run tests to confirm GREEN state:

```bash
go test -v ./internal/config/...
```

**Verify**: All tests in `internal/config` PASS with exit code 0.

### Step 4: REFACTOR & Clean Formatting

```bash
gofmt -w internal/config/
npm run prettify:md
npm run lint:md
```

## Test plan

- Run `go test -v ./internal/config/...`
- Verify default values align with `docs/specs/discovery_and_boundaries.md`
- Run `go vet ./...`

## Done criteria

- [x] `internal/config/config.go` exists with `Config`, `DefaultConfig`, and `LoadFile`.
- [x] `internal/config/discover.go` exists with `DiscoverRoot`.
- [x] `internal/config/config_test.go` achieves 100% test pass rate.
- [x] `gofmt -l internal/config` returns clean.
- [x] `plans/README.md` status row updated to DONE.

## STOP conditions

- If `os.Stat` fails due to filesystem permissions, report immediately.
- Do not introduce external dependencies for JSON parsing; standard library `encoding/json` must be used.
