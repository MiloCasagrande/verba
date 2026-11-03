# Static Contract Checker (`internal/checker`)

## Overview

`internal/checker` provides static contract verification between extracted source code call-sites and translation catalog entries. It detects missing, mismatched, or extraneous variable references in `.po` translations before deployment, ensuring runtime interpolation safety without requiring runtime parsers.

## Interface

- `type Severity string`: Issue severity level (`SeverityError`, `SeverityWarning`).
- `type Issue struct`: Describes a contract mismatch, including file path, line number, message context, message ID, variable name, severity, and diagnostic message.
- `func ValidateContract(callSites []extractor.Message, entries []po.Entry) []Issue`: Pure analysis function comparing extracted source variables against translation placeholders.

## Invariants

- Deterministic and pure: produces identical issue lists for identical inputs with zero file system or network operations.
- Issue ordering is strictly stable: sorted by file path, line number, message ID, and variable name.
- Emits `SeverityError` when a translation references a variable not present in the source call-site's latent variables.
- Emits `SeverityWarning` when a variable defined in the source call-site is omitted in a translation entry.

## Side Effects

- None (pure computational validation; allocations are transient in-memory slices).

## Verification

- Run: `go test -v ./internal/checker/...`
