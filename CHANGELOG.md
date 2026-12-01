# Changelog

All notable changes to this project are documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- `verba` CLI with `extract`, `init`, `merge`, `check`, and `compile` commands.
- Ahead-of-Time `sMO` binary compiler with embedded CLDR plural-rule bytecode.
- AST extraction for Go, JavaScript/TypeScript, and Python.
- Dual-mode PO envelope (gettext plurals and MessageFormat 2).
- Zero-parser runtimes for Go, C99, JavaScript/TypeScript, Python, and Rust.
- Go template and HTTP middleware, React and Web Components bindings.
- `verba-action` GitHub Action for localization checks in CI.
- Cross-runtime isomorphism test suite.
