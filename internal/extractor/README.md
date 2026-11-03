# Multi-Language Extraction Engine (`internal/extractor`)

## Overview

`internal/extractor` extracts translatable natural language strings, plural forms, context annotations, translator comments, and latent parameter variables from source code across multiple programming languages (Go, JavaScript, TypeScript, Python).

## Interface

- `type Engine struct`: AST extraction engine maintaining configurable markers and language parsers.
- `type Message struct`: Extracted message model (`ID`, `PluralID`, `Context`, `TranslatorComment`, `LatentVars`, `References`).
- `func NewEngine(cfg *config.Config) *Engine`: Instantiates extraction engine configured with project markers.
- `func (e *Engine) ExtractSource(filename string, src []byte) ([]Message, error)`: Parses source code buffer and extracts translatable entries.
- `func (e *Engine) ExtractProject(rootDir string) ([]Message, error)`: Traverses project tree, matching source patterns and extracting messages.

## Invariants

- Supports AST-based extraction across Go, JavaScript/TypeScript, and Python.
- Extracts standard Gettext arguments (`msgid`, `msgid_plural`, `msgctxt`), translator comments, and latent interpolation variables.
- Skips vendor directories, ignored patterns, and binary files.
- `ExtractSource` is pure in-memory parsing given a file buffer.

## Side Effects

- Reads source files from disk during `ExtractProject` execution.

## Verification

- Run: `go test -v ./internal/extractor/...`
