# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Changed

- sMO binary format version 2 ([ADR-007](docs/decisions/0007-smo-v2-named-variables-and-plural-bytecode.md)). Recompile existing `.smo` files.
- Plural rules come from the CLDR 49 plural data (all 225 CLDR locales) and are evaluated by one generic interpreter in every runtime. Compiling a locale without CLDR rules is an error.
- `msgstr[N]` plural forms are mapped to CLDR categories through the PO `Plural-Forms` header.
- `.match` messages with several selectors, unknown keys, or no `*` variant now fail to compile.

### Fixed

- Catalogs larger than 64 KiB returned wrong or garbage text.
- Messages with several named variables could swap their values.
- C and Rust picked wrong plural forms for Russian, Polish, and Arabic.
- MF2 numeric keys such as `0` now match exactly instead of mapping to plural categories.
- Locale IDs longer than 8 bytes were truncated.
- A corrupted catalog with a cyclic fallback chain hung Go, JavaScript, and Python lookups.
- Fuzzy translations were compiled into catalogs.
- `verba merge` wrote `Language: en` into new locale files.
- Every merge garbled `#|` previous-msgid lines.
- An invalid `verba.config.json` was silently ignored.
- The extractor recorded wrong message IDs for concatenated strings and JS template literals.
- A hash collision produced a catalog that no runtime could read.

### Added

- `verba` CLI with `extract`, `init`, `merge`, `check`, and `compile` commands.
- Ahead-of-Time `sMO` binary compiler with embedded CLDR plural-rule bytecode.
- AST extraction for Go, JavaScript/TypeScript, and Python.
- Dual-mode PO envelope (gettext plurals and MessageFormat 2).
- Zero-parser runtimes for Go, C99, JavaScript/TypeScript, Python, and Rust.
- Go template and HTTP middleware, React and Web Components bindings.
- `verba-action` GitHub Action for localization checks in CI.
- Cross-runtime isomorphism test suite.
