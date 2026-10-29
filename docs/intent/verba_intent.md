# Confirmed Statement of Intent: Verba

> **A language layer for your software. Words, everywhere.**

## Date

2026-10-29

## Statement of Intent

- **Outcome:** A source-language-agnostic i18n ecosystem where developers write natural strings in any source language (e.g., French, German, Japanese) with overridable/configurable markers, context (`msgctxt`), and translator comments (`#.`) in code; translators edit standard `.po` files containing Unicode MessageFormat 2 (MF2) syntax; and a compiler (`verba`) bakes them into a lightweight binary (`sMO`) that guarantees bit-for-bit isomorphic rendering across Go, Python, and JS/Browser.
- **User:** Multilingual and global engineering teams building SSR/hydrated applications across Go, Python, and JavaScript, collaborating with professional translators via standard PO/POT-compatible Translation Management Systems (TMS).
- **Why now:** Existing tools assume English-only source code and hardcode English plural semantics into extraction, while GNU Gettext cannot handle modern linguistic nuances (gender, multidimensional rules) and heavy modern ICU engines cause SSR hydration mismatches across different language runtimes.
- **Success:** A developer can write source strings in French using configurable markers adhering to French plural rules (e.g., `0` and `1` as singular), extract them to a French-base POT/PO template with comments and contexts, author/translate via MF2, and compile to an `sMO` binary that resolves identically across Go, Python, and browser environments.
- **Constraint:** Runtimes must remain lightweight and zero-parser (evaluating pre-compiled decision trees from `sMO` rather than embedding full MF2 parsers or heavy ICU libraries in the client/server), while source extraction must support configurable markers and non-English source linguistic profiles.
- **Out of scope:** Autonomous NLP lemmatization/dictionary-based morphological generation (the author or translator provides the actual worded variants; Verba provides the structure and rule validation), machine translation, and styling/CSS layout management.
