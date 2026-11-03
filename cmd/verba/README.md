# Verba CLI Entry Point (`cmd/verba`)

## Overview

`cmd/verba` is the main binary entry point for the Verba command-line toolchain. It provides the standalone executable used by developers and CI systems to extract translatable strings, initialize and merge PO catalogs, perform static contract checking, and compile binaries into zero-parser `sMO` translation bundles.

## Interface

- `main()`: Process entry point that delegates CLI invocation to `internal/cli.Execute()`.

## Invariants

- Must strictly delegate argument handling, configuration loading, and command execution to `internal/cli`.
- Exits with status code 0 on successful command execution.
- Exits with a non-zero status code when validation, extraction, or compilation fails.

## Side Effects

- Launches process execution and handles operating system signals.
- Writes command output, progress logs, and diagnostics to `os.Stdout` and `os.Stderr`.
- Terminates process execution via `os.Exit` on error conditions encountered in `internal/cli`.

## Verification

- Run: `go test -v ./...`
- Run: `go build -o bin/verba ./cmd/verba`
