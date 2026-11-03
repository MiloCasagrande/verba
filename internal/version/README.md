# Version Information (`internal/version`)

## Overview

`internal/version` defines build and release version metadata for the Verba toolchain. Values are embedded during compilation and reported by the CLI `version` and help outputs.

## Interface

- `var Version`: Semantic version string of the toolchain (e.g. `0.1.0-dev`).
- `var Commit`: Git commit hash at build time.
- `var Date`: ISO 8601 timestamp of build creation.

## Invariants

- Exposes read-only string variables initialized with safe development fallback values.
- Can be overwritten at build time using Go linker flags (`-ldflags`).

## Side Effects

- None.

## Verification

- Run: `go test -v ./...`
