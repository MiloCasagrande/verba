# Verba CLI Commands (`internal/cli`)

## Overview

`internal/cli` implements the command-line interface for the Verba toolchain using Cobra. It provides subcommands for string extraction, catalog initialization, PO merge synchronizations, static contract validation, and Ahead-of-Time binary compilation.

## Interface

- `func Execute()`: Main CLI execution entry point invoked by `cmd/verba/main.go`.
- Subcommands:
  - `extract`: Extracts natural language strings and latent variables from source code into template `.pot` files.
  - `init`: Scaffolds a new locale catalog `.po` from an existing `.pot` template with appropriate CLDR headers.
  - `merge`: Synchronizes target `.po` catalogs against updated `.pot` templates while preserving existing translations.
  - `check`: Statically verifies variable placeholders in `.po` files against source code call-sites.
  - `compile`: Compiles `.po` catalogs into 8-byte aligned, zero-parser `sMO` binary bundles.

## Invariants

- Exits cleanly (status 0) on success and terminates with non-zero exit code on syntax errors or failed validations.
- Automatically discovers project root using `internal/config.DiscoverRoot` if configuration file path is unspecified.
- Conforms strictly to the dual-mode envelope standard (Mode A Gettext plurals, Mode B MF2 translations).

## Side Effects

- Reads and writes filesystem assets (`verba.config.json`, `.pot`, `.po`, and `.smo` files).
- Formats diagnostic progress, warnings, and error reports to `os.Stdout` and `os.Stderr`.
- Terminates process execution via `os.Exit` upon fatal error.

## Verification

- Run: `go test -v ./internal/cli/...`
