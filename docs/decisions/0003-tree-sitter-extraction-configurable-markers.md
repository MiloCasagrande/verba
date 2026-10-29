# ADR-003: Multi-Language Extraction Engine with Tree-sitter & Configurable Markers

## Status

Accepted

## Date

2026-10-29

## Context

The extraction engine must discover localizable strings across heterogeneous codebases (Go, JavaScript/TypeScript, Python, and templating languages).
Previous drafts proposed either a regex-based extractor or orchestrating separate language-specific parsers (`babel-parser`, `go-ast`, Python `ast`). Furthermore, existing extraction systems assume English as the hardcoded source language and force rigid marker function names (e.g. `_`).

Key requirements:

- Source language independence: Teams must be able to author base strings in French, German, Italian, etc., without the extractor assuming English pluralization semantics.
- Configurable marker signatures: Teams must be able to configure marker functions (e.g. `_`, `_p`, `t`, `i18n`, `_fr`) and customize how arguments (message, context, comments) are mapped.
- High precision: AST-level accuracy to extract string literals, associated options objects, context arguments, and preceding/inline translator comments without capturing unrelated functions or false positives from regexes.
- Unified CLI architecture: The CLI should be a single, fast binary (written in Go with batched Cgo bindings) without requiring a multi-runtime toolchain (Node.js + Python) just to extract strings.

## Decision

We implement the `verba` CLI extraction engine using **Tree-sitter** grammars with a **Declarative Marker and Source Locale Configuration**:

1. **Tree-sitter Parsing:** Leverage Tree-sitter's incremental, syntax-accurate parsing across Go, JavaScript, TypeScript, Python, and HTML/template syntaxes within a single native CLI binary.
2. **Configurable Markers:** Allow `verba.config.json` to define arbitrary marker signatures, mapping argument positions to message ID, context (`msgctxt`), and plural/selector variables.
3. **Translator Comments Extraction:** Extract preceding code comments marked with standard prefixes (e.g. `///` or `// i18n:`) and attach them to the extracted entry as `"#."` translator comments in the POT file.
4. **Source Locale Profiling:** The configuration specifies `source_locale` (e.g. `fr_FR`). The generated POT file designates the source locale, and plural/selector rules for the base language are calibrated to that locale's CLDR rules rather than English defaults.

## Alternatives Considered

### Regex-Based Discovery

- **Pros:** Trivial to implement quickly.
- **Cons:** Extremely fragile; false positives on commented-out code; cannot reliably extract multi-line options objects, nested function calls, or accurately associate comments with calls.
- **Rejected:** Fails the reliability and AST precision requirement.

### Language-Specific Parser Orchestration (Babel + Go AST + Python AST)

- **Pros:** Uses each language's canonical compiler tool.
- **Cons:** Requires the developer or CI to have Node.js, Go, and Python environments all installed just to run the extraction CLI; coordination and IPC overhead.
- **Rejected:** Creates heavy, brittle developer setup requirements.

## Consequences

- The `verba` CLI can be distributed as a single static binary with no external runtime dependencies.
- Non-English development teams can author native strings in their primary language and configure markers matching their idioms.
- Context and comments flow automatically into generated POT files for translators.
- Updating AST queries for new language boundaries (e.g. Rust or Svelte) is achieved via declarative Tree-sitter query files (`.scm`).
