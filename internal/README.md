# Internal Packages (`internal`)

## Overview

The `internal` directory contains private packages that comprise the Verba build toolchain, extraction engine, PO catalog processor, and AoT binary compiler. These packages are not part of the public Go runtime API.

## Subdirectories & Boundaries

- [checker](./checker/README.md) - Static contract verification between extracted source code call-sites and `.po` catalog entries.
- [cldr](./cldr/README.md) - Pre-compiled 8-byte CLDR modulo bytecode generator for cardinal and ordinal plural rules.
- [cli](./cli/README.md) - Cobra CLI command definitions (`extract`, `init`, `merge`, `check`, `compile`).
- [compiler](./compiler/README.md) - Ahead-of-Time binary compiler generating 8-byte aligned `sMO` translation bundles.
- [config](./config/README.md) - `verba.config.json` configuration loader and project root discovery.
- [extractor](./extractor/README.md) - Tree-sitter AST extraction engine for Go, JavaScript/TypeScript, and Python.
- [po](./po/README.md) - Dual-mode GNU Gettext PO/POT catalog parser, merger, and serializer.
- [version](./version/README.md) - Toolchain build and release version metadata definitions.
