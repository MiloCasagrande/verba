# ADR-001: Adopt GNU Gettext PO Envelope with Unicode MessageFormat 2 (MF2) Syntax

## Status

Accepted

## Date

2026-10-29

## Context

Verba requires an authoring and translation exchange format that bridges developer ergonomics with industry-standard translation tools and modern linguistic expressivity.
We faced a tension between three distinct paths:

1. Traditional GNU Gettext (`PO`/`POT` files with `msgid`, `msgstr`, and `msgid_plural`).
2. A proprietary intermediate format and custom Predicate Expression Language (PEL) (`STT` files with manual conditional expressions like `count > 1`).
3. Unicode MessageFormat 2.0 (MF2) and Project Fluent syntax.

Key requirements:

- Developers should author natural language strings directly in code without invented synthetic keys (preserving Gettext ergonomics).
- Translation files must remain compatible with commercial Translation Management Systems (TMS) such as Crowdin, Transifex, and Lokalise, and support standard translator tools like Poedit.
- The format must natively handle complex, multidimensional linguistic variations (grammatical gender, plural categories, grammatical case, and semantic disambiguation) without ad-hoc extensions.

## Decision

We adopt **standard GNU Gettext PO/POT files as the envelope** utilizing a **Dual-Mode Strategy**:

1. **Mode A (Standard Gettext Plurals):** For simple 1D count-based pluralization, emit standard `msgid` and `msgid_plural` with indexed `msgstr[N]`. This ensures traditional TMS tools and CAT editors render their native plural tabs.
2. **Mode B (Multidimensional MF2 Syntax):** For complex rules (such as `$gender` + `$count`), author official **Unicode LDML 45+ MF2 syntax** within standard `msgstr` and flag the entry with `#, mf2-format`:
   - Natural strings in source code can contain MF2 variables and selectors (`.match $count`).
   - Patterns use double curly braces `{{...}}` and require a mandatory catch-all wildcard `*`.
   - In-code markers support translator comments (extracted into standard PO `"#."` comments) and context keys (extracted into standard `msgctxt`).
   - The `verba` toolchain handles extraction to standard POT files and compiles PO files into the `sMO` binary.

## Alternatives Considered

### Proprietary STT Format with Custom PEL (Predicate Expression Language)

- **Pros:** Full control over file structure; easy to design custom syntax.
- **Cons:** Incompatible with every existing TMS, editor, and translation agency; requires writing bespoke translators, parsers, and plugins; high maintenance overhead.
- **Rejected:** Inventing a custom localization format isolates Verba from the global translation ecosystem.

### Pure GNU Gettext Plural System (`Plural-Forms` C-expressions)

- **Pros:** Supported natively by all legacy PO tools.
- **Cons:** Strictly limited to single-dimensional integer plurals; cannot express grammatical gender, combined gender + plural variants, or semantic selector categories.
- **Rejected:** Fails the primary linguistic mission of Verba.

### Raw MF2 Files (.mf2) or Project Fluent Files (.ftl)

- **Pros:** Native syntax designed specifically for modern linguistic logic.
- **Cons:** Loses Gettext's natural-string inline extraction workflow; typically relies on synthetic key identifiers (e.g., `user-welcome = ...`); lower compatibility with traditional PO-first agency pipelines.
- **Rejected:** Does not fulfill the developer desire for Gettext-style inline string authoring with PO file interchange.

## Consequences

- Developers write natural strings directly in code, using MF2 placeholders when formatting or selectors are needed.
- Translators receive standard `.po` files that modern TMS platforms ingest without custom format plugins.
- Context is mapped directly to standard `msgctxt`, and developer comments map to `"#."` comments.
- The `verba compile` step parses MF2 syntax during compilation to unroll and validate messages ahead of runtime.
