# Specification: Discovery and Boundaries

## Overview

This specification defines how the Verba extraction engine identifies translatable strings within codebases across different host languages (Go, Python, JavaScript/TypeScript, and templating languages).

It establishes the **Markers** used to flag translatable strings, support for **Configurable Marker Signatures**, **Context Disambiguation**, **Translator Comments**, and **Latent Variable Annotations**.

---

## 1. String Markers and Signatures

To distinguish translatable strings from ordinary literals, Verba recognizes dedicated function markers.

### 1.1 Default Marker Set

| Marker | Name             | Purpose                                   | Example In-Code Usage                              | PO Output Mapping                               |
| :----- | :--------------- | :---------------------------------------- | :------------------------------------------------- | :---------------------------------------------- |
| `_`    | **Simple**       | 1-to-1 string with optional parameters.   | `_("Welcome, { $name }!")`                         | `msgid "Welcome, { $name }!"`                   |
| `_p`   | **Contextual**   | Disambiguation via explicit context.      | `_p("menu_file", "Open")`                          | `msgctxt "menu_file"`<br>`msgid "Open"`         |
| `_n`   | **Count-Plural** | Dual-mode count-based pluralization.      | `_n("{ $count } item", "{ $count } items", count)` | `msgid ...`<br>`msgid_plural ...`               |
| `_c`   | **Commented**    | String with explicit translator guidance. | `_c("Label on login button", "Sign In")`           | `#. Label on login button`<br>`msgid "Sign In"` |

> **Implementation status**: the default marker set currently is `t`, `translate`, `msg` and `verba.T`, all read as `(msgid, context)`. The markers in the table above, and the `args` signatures in §1.2, are accepted only after Plan 034 lands. Until then a marker object with `args` is a configuration error.

### 1.2 Configurable & Overridable Markers

To accommodate non-English development teams or project conventions, marker identifiers and argument mappings are configurable in `verba.config.json`:

```json
{
  "source_locale": "fr_FR",
  "markers": [
    {
      "name": "_",
      "args": ["message", "options?"]
    },
    {
      "name": "i18n",
      "args": ["message", "context?"]
    },
    {
      "name": "p_",
      "args": ["context", "message"]
    }
  ]
}
```

A French developer can author base strings naturally in French (e.g., `_("Enregistrer sous...")`), which become the master entries in the source POT file.

### 1.3 Latent Variable Annotations

In English source text, phrases often lack grammatical gender:

```typescript
_("{ $actor } added a photo to { $album }");
```

However, in target languages like Russian, Hebrew, or Arabic, verbs and adjectives must conjugate according to the gender of `{ $actor }`.

Verba allows developers to declare **Latent Variables** at the call-site:

```typescript
_("{ $actor } added a photo to { $album }", {
  vars: ["$actorGender"],
});
```

The `verba extract` toolchain detects declared latent variables, marks the entry with `#, mf2-format`, and exposes `$actorGender` in the POT template so target translators can author gender variants.

### 1.4 Translator Comments Discovery

The extractor automatically detects preceding comments associated with marker call-sites and extracts them into GNU Gettext `"#."` translator comments:

```typescript
// i18n: Displayed when the file save operation succeeds
_("File saved successfully.");
```

Generated POT output:

```po
#. Displayed when the file save operation succeeds
#: src/components/Editor.ts:42
msgid "File saved successfully."
msgstr ""
```

---

## 2. Extraction Boundaries

Verba parses code using AST grammars across three primary boundaries:

### 2.1 Call-Site Boundary (Imperative)

- **Target**: Explicit function calls in Go, Python, and JavaScript/TypeScript files.
- **Mechanism**: Tree-sitter AST queries match configured function names, capturing string arguments, context strings, declared latent variables, and preceding comment nodes.

### 2.2 Template-Site Boundary (Declarative)

- **Target**: Web templating markup (e.g. Go `html/template`, Jinja2, JSX/TSX).
- **Mechanism**: Template tags (such as `{{ _ "Hello" }}` or `<Translate message="Hello" />`) are parsed at the AST level.

### 2.3 Static Data Boundary (Structural)

- **Target**: Constant tables, navigation menus, or configuration objects containing localizable fields marked with signature metadata.

---

## 3. Linguistic Profiling and Source Locales

1. **Source Locale Definition**: The project config specifies the primary language of the codebase (`source_locale`, e.g. `fr_FR` or `en_US`).
2. **Grammatical Calibration**: The `verba` CLI calibrates its validation to the source language's CLDR profile. If the source locale is French, the validator knows that count `0` and `1` map to the `one` category in French.
3. **Template Preservation**: Developers provide the base text and any embedded MF2 selector expressions. The toolchain validates and unrolls these rules during compilation without attempting unguided natural language morphological modifications.
