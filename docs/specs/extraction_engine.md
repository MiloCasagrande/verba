# Specification: Extraction Engine

## Overview

This specification defines the **Verba Extraction and Compilation Engine**, implemented via the `verba` CLI tool. The engine is responsible for high-precision string discovery, POT template generation, PO synchronization, compile-time contract checking, and compilation into the binary `sMO` format.

The engine is packaged as a single native binary (written in Go with cross-compilation support) utilizing **Tree-sitter** for fast, multi-language AST parsing without requiring host language runtimes (Node.js/Python) to be pre-installed.

---

## 1. The `verba` CLI Lifecycle

The engine operates through a lifecycle aligned with standard GNU Gettext conventions while enhancing `msgid` and `msgstr` payloads with Unicode MessageFormat 2 (MF2) syntax.

### 1.1 Core Commands

| Command                | Purpose                 | Description                                                                                                                                                    |
| :--------------------- | :---------------------- | :------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| `verba extract`        | **Discovery**           | Scans source files using Tree-sitter AST queries to extract markers, comments, contexts, and latent variables into a master POT template.                      |
| `verba init <locale>`  | **Initialization**      | Initializes a new target locale PO file (e.g. `locales/fr/LC_MESSAGES/messages.po`) from the master POT template.                                              |
| `verba merge [locale]` | **Synchronization**     | Reconciles existing locale PO files with the latest master POT, preserving completed translations and flagging fuzzy/obsolete entries.                         |
| `verba check`          | **Contract Validation** | Statically asserts that all variables required by MF2 templates in PO files match call-sites in source code.                                                   |
| `verba compile`        | **Compilation**         | Validates PO files, verifies zero hash collisions, unrolls MF2 templates into decision trees, and emits the optimized `sMO` binary for production runtime use. |

---

## 2. Extraction Logic (`verba extract`)

### 2.1 Tree-sitter AST Parsing

Instead of fragile regex heuristics, `verba` uses Tree-sitter grammar parsers for supported languages (Go, JavaScript, TypeScript, Python, HTML/templates):

- **Syntactic Precision**: Captures only genuine function invocations matching configured marker identifiers.
- **Comment Association**: AST tree walking captures docstrings or comments preceding the call-site (e.g. `// i18n:` or `///`) and maps them to `"#."` translator comments.
- **Latent Variable Support**: Captures declared variables (e.g. `vars: ["$actorGender"]`) and automatically adds `#, mf2-format` header flags.
- **Literal Safety**: Safely extracts concatenated string literals while ignoring non-literal expressions or commented-out code.

### 2.2 Source Language Agnosticism

The source codebase does not need to be written in English. The configuration defines the primary authoring language (`source_locale`):

```json
{
  "source_locale": "fr_FR",
  "include_patterns": ["src/**/*.ts", "cmd/**/*.go"],
  "exclude_patterns": ["**/node_modules/**", "**/dist/**", "**/vendor/**"],
  "markers": [
    { "name": "_", "args": ["message", "options?"] },
    { "name": "_p", "args": ["context", "message"] },
    { "name": "_n", "args": ["msgid", "msgid_plural", "count"] }
  ]
}
```

> **Implementation status**: `args` signatures in marker objects are rejected until Plan 034 lands; marker objects accept only `name`.

When a French developer authors `_("Bienvenue { $name }")`, this string becomes the base `msgid` in the generated POT file.

---

## 3. Configuration Hierarchy

Configuration settings are resolved in the following priority order:

**CLI Arguments** $\rightarrow$ **Environment Variables** $\rightarrow$ **`verba.config.json`** $\rightarrow$ **Defaults**

---

## 4. Compilation Strategy: Two-Stage Unrolling & Zero-Collision Invariant

To combine the authoring expressiveness of Unicode MF2 with the runtime performance of the zero-parser `sMO` format, the compiler employs a **Two-Stage Unrolling** pipeline:

1. **Stage 1 (Authoring & Translation)**:
   - Simple 1D count strings use standard Gettext `msgid_plural` / `msgstr[N]` envelopes.
   - Multidimensional messages use official Unicode LDML 45+ MF2 syntax within standard `msgstr` flagged with `#, mf2-format`:

     ```text
     .match $count
     one {{1 élément}}
     * {{$count éléments}}
     ```

2. **Stage 2 (Compilation to `sMO`)**:
   - **Zero-Collision Invariant**: `verba compile` computes `xxhash64(msgctxt + "\x00" + msgid)` across all entries. If a hash collision is detected, compilation immediately fails or rotates a 32-bit compilation seed embedded in the header.
   - **CLDR Bytecode Generation**: Plural rules for each active locale are compiled into compact modulo evaluation instructions (<128 bytes).
   - **Jump Matrix Flattening**: Selectors are flattened into pre-indexed 1D jump tables with string deduplication to eliminate Cartesian product bloat.
   - **Pre-slicing**: Text segments are split into literal byte spans and parameter markers.
   - The compiled result is written to `messages.smo`.
