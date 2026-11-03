# Project Configuration (`internal/config`)

## Overview

`internal/config` manages configuration loading and project root auto-discovery for the Verba toolchain. It parses `verba.config.json` files and supplies fallback defaults for project organization, source and target locales, marker function names, and file patterns.

## Interface

- `type Config struct`: Schema definition for project configuration (source locale, target locales, locales directory, extraction markers, file patterns, mode).
- `type Mode string`: Project catalog mode (`ModeMonolith`, `ModePerPackage`).
- `const ConfigFileName = "verba.config.json"`: Canonical configuration filename.
- `func DefaultConfig() *Config`: Returns a default configuration struct.
- `func LoadFile(path string) (*Config, error)`: Loads and parses a JSON configuration file from disk.
- `func DiscoverRoot(startDir string) (string, error)`: Traverses parent directories to locate the project root containing `verba.config.json` or a `.git` boundary.

## Invariants

- Upward directory traversal terminates safely at root (`/`) or repository boundary (`.git`).
- Returns validated default configuration when no explicit configuration file exists.
- Maintains schema backwards compatibility for all configuration properties.

## Side Effects

- Reads configuration files from disk.
- Queries filesystem directory structures during root discovery.

## Verification

- Run: `go test -v ./internal/config/...`
