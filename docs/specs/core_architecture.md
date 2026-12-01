# Verba: Core Architecture Specification

> **A language layer for your software. Words, everywhere.**

## 1. The Universal Translation Protocol (UTP)

Verba does not treat translations as static, brittle key-value lookups. It treats them as **Predicate-driven, Isomorphic Selections**.

### 1.1 The Semantic Data Model

A translation entry combines:

1. **Identifier**: A natural language string key (`msgid`) paired with an optional context (`msgctxt`).
2. **Metadata**: Translator comments (`#.`), source code references (`#:`), and format flags (`#, mf2-format`).
3. **Variants**: Message variants authored via **Unicode MessageFormat 2.0 (MF2)** syntax or standard Gettext plurals.

### 1.2 Dual-Mode Envelope Strategy

To ensure seamless compatibility with Translation Management Systems (Crowdin, Lokalise, Smartling) while supporting complex modern linguistic rules, Verba adopts a **Dual-Mode Envelope**:

#### Mode A: Standard GNU Gettext Plurals (1D Integer Counts)

For simple count-based pluralization in languages where standard plural tabs are desired in CAT/TMS tools:

```po
#. Notification counter in navigation bar
#: src/components/NavBar.tsx:42
msgid "{ $count } notification"
msgid_plural "{ $count } notifications"
msgstr[0] "{ $count } notification"
msgstr[1] "{ $count } notifications"
```

#### Mode B: Multidimensional Unicode MF2 Envelope (Gender, Selectors, Nuance)

When rules require multidimensional selection (e.g. `$gender` + `$count`, or grammatical case), the entry is authored in official **Unicode LDML 45+ MF2 syntax** within standard `msgstr` and marked with `#, mf2-format`:

```po
#. Notification banner when someone updates a task
#: src/views/TaskBoard.tsx:88
#, mf2-format
msgctxt "task_notification"
msgid "{ $actor } updated { $count } tasks."
msgstr ""
".match $actorGender $count\n"
"female one {{Elle a mis à jour 1 tâche.}}\n"
"female * {{Elle a mis à jour {$count} tâches.}}\n"
"male one {{Il a mis à jour 1 tâche.}}\n"
"male * {{Il a mis à jour {$count} tâches.}}\n"
"* * {{Mise à jour de {$count} tâches.}}"
```

Notice:

- Official MF2 syntax uses `.match` declaration.
- Pattern variants are enclosed in double curly braces `{{...}}`.
- Selectors require a mandatory catch-all wildcard `*`.

---

## 2. The Semantic MO (sMO) File Format

The `sMO` format replaces legacy MO files with an aligned, zero-copy binary structure designed for direct memory-mapping (`mmap`) in Go/Python and `ArrayBuffer` TypedArray views in JavaScript.

### 2.1 Core Architectural Guarantees

1. **32-Byte Aligned Header (`VERB` Magic Bytes)**: All sub-tables, hash indices, and 64-bit values are strictly 8-byte aligned, preventing JavaScript `RangeError` on `BigUint64Array` and hardware traps on ARM64/Wasm.
2. **Canonical Number Symbols**: Locale descriptors carry the exact grouping and decimal separator characters to eliminate SSR hydration mismatches across browsers and servers.
3. **Canonical CLDR Plural Bytecode**: Compact 16-byte instructions, compiled from CLDR rules, execute modulo arithmetic (`i % 10 = 2..4`) through one generic evaluator in every runtime.
4. **BiDi Isolation**: RTL locales (Arabic, Hebrew) automatically isolate dynamic parameters using Unicode `\u2068` (FSI) and `\u2069` (PDI).

See **[data_model_and_format.md](data_model_and_format.md)** and **[ADR-002](../decisions/0002-smo-binary-format-decision-trees.md)** for binary layouts.

---

## 3. Runtime API Design

The runtime API is idiomatic across Go, Python, and JavaScript/TypeScript while maintaining 100% bit-identical output.

### 3.1 Go (Server-Side)

The Go runtime emphasizes zero-allocation execution in the hot path:

```go
type Verba struct {
    locale string
    // internal mmap handle and pre-aligned binary tables
}

// T translates and formats the message
func (v *Verba) T(msg string, args map[string]any, opts ...Option) string

// Example:
// greeting := v.T("Welcome, { $name }!", map[string]any{"name": "Alice"}, verba.WithContext("header"))
```

#### Zero-Allocation Streaming Hashing

To prevent heap allocations from string concatenation (`msgctxt + "\x00" + msgid"`), the Go runtime hashes keys using a stack-allocated buffer or direct slice streaming with `xxhash.Digest`.

### 3.2 JavaScript / TypeScript (Browser & Node.js)

```typescript
class Verba {
  constructor(smoBuffer: ArrayBuffer, locale: string);

  t(
    msg: string,
    args?: Record<string, any>,
    options?: { context?: string },
  ): string;
}

// Example:
// const greeting = verba.t("Welcome, { $name }!", { name: "Alice" }, { context: "header" });
```

The JS runtime operates with zero external dependencies and bundle footprint under 5KB minified/gzipped.

### 3.3 Python (Server-Side)

```python
class Verba:

  def __init__(self, smo_path: str, locale: str):
    ...

  def t(
      self,
      msg: str,
      args: dict[str, any] | None = None,
      context: str | None = None,
  ) -> str:
    ...
```

---

## 4. Safe Runtime Fallback Pipeline

If a translation entry or locale is missing at runtime, Verba executes a deterministic 3-tier fallback pipeline:

```text
[Active Locale sMO] ──(Miss)──► [Parent Locale / Fallback sMO] ──(Miss)──► [In-Code Raw String + Parameter Replacer]
```

1. **Active Locale Lookup**: Direct $O(1)$ hash check in the primary locale table.
2. **Parent Locale Fallback**: Traverses the locale inheritance chain (e.g., `fr-CA` $\rightarrow$ `fr`).
3. **Terminal In-Code Fallback**: If the key is entirely absent from binary bundles, the runtime interpolates arguments directly into the in-code string (`_("Hello, { $name }")` $\rightarrow$ `"Hello, Alice"`) using a fast zero-parser substitution, preventing un-interpolated template tokens from breaking UIs.

---

## 5. Isomorphism Guarantee

1. **Embedded Canonical CLDR Bytecode**: Runtimes evaluate numbers against the exact same compiled CLDR plural bytecode embedded in `sMO`, bypassing host `Intl` version differences.
2. **Embedded Number Formatting Symbols**: Grouping and decimal separators are read from `sMO`, guaranteeing that `1 234,56` renders identically in Go SSR and React client hydration.
3. **Cross-Runtime Test Suite**: The CI test runner asserts bit-for-bit UTF-8 string equality across Go, Python, and JavaScript for every test case.
