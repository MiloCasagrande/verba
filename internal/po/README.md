# PO Catalog Parser & Serializer (`internal/po`)

## Overview

`internal/po` implements GNU Gettext PO/POT catalog serialization, parsing, and merging with dual-mode envelope support. It bridges traditional Gettext PO tooling with modern Unicode MessageFormat 2 (MF2) syntax.

## Interface

- `type Entry struct`: Single translation unit containing message context, ID, plural ID, translated strings, comments, flags, and references.
- `type Header struct`: Standardized PO header fields (language, plural forms, project metadata).
- `type Catalog struct`: In-memory representation of a localized translation catalog.
- `func NewCatalog(locale string) *Catalog`: Creates an empty catalog initialized with default header metadata.
- `func Parse(content string) (*Catalog, error)`: Parses a raw `.po` or `.pot` formatted string into a structured catalog.
- `func MergeCatalog(existingPO string, newTemplate []extractor.Message) (string, error)`: Updates an existing `.po` translation against newly extracted template messages while preserving completed translations.
- `func GeneratePOT(messages []extractor.Message, sourceLocale string) (string, error)`: Serializes extracted messages into a canonical `.pot` template.

## Invariants

- Strictly enforces the Dual-Mode Envelope standard:
  - Mode A (Standard Gettext Plurals): Plural strings use `msgid_plural` with indexed `msgstr[N]`. Never emits `msgstr[0]` without `msgid_plural`.
  - Mode B (Multidimensional MF2): Complex selections use `.match` syntax in `msgstr` flagged with `#, mf2-format`.
- Catalog merging is non-destructive: preserved translations retain existing comments; unreferenced entries are marked obsolete (`#~`).
- Serialization output is deterministic and formatted according to GNU Gettext line-wrapping standards.

## Side Effects

- None (pure string transformation and parsing).

## Verification

- Run: `go test -v ./internal/po/...`
