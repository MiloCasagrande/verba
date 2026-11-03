# Verba Python Runtime (`runtime/python`)

## Overview

`runtime/python` (`verba`) is a zero-copy, zero-parser runtime reader for Verba `sMO` translation binaries in Python 3. It utilizes Python `memoryview` and `struct` to read binary tables directly without intermediate heap allocations, runtime ICU installations, or MF2 AST parsing.

## Interface

- `class Verba`: Multi-catalog runtime manager with dynamic locale switching (`v.load_file(path)`, `v.load_bytes(data)`, `v.set_locale(locale)`, `v.t(...)`).
- `class Catalog`: Hardware-aligned binary reader exposing `Catalog.from_file(path)`, `Catalog.from_bytes(data)`, `lookup(context, id)`, and `t(...)`.
- `class VerbaRuntime`: Alias for the single-catalog `Catalog` reader.
- `cldr.py`: Embedded CLDR modulo evaluation (`evaluate_category`, `decode_instruction`).

## Invariants

- **Zero-Copy Memoryviews**: Direct slice indexing over binary data using Python `memoryview`.
- **Strict 8-Byte Alignment**: Validates `VERB` magic signature and enforces `offset % 8 == 0` for all internal table offsets.
- **Embedded CLDR Bytecode**: Evaluates plural rules via compact 8-byte bytecode instructions without external CLDR libraries.
- **Bit-for-Bit xxHash64**: Computes composite hashes (`msgctxt + "\0" + msgid`) matching Go, JS/TS, Rust, and C.
- **BiDi Isolation**: Injects First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`) around dynamic parameters in RTL locales.

## Side Effects

- `Catalog.from_file` and `Verba.load_file` read binary data from the filesystem.
- String resolution operations are pure in-memory operations over mapped bytes.

## Verification

- Run: `python3 -m unittest discover -s runtime/python/tests`

---

## Usage

```python
from verba import Verba

# Initialize runtime with sMO binary
with open("locales.smo", "rb") as f:
    v = Verba(f.read())

# Simple string
print(v.t("hello_world"))

# Parameter interpolation
print(v.t("welcome_user", {"name": "Alice"}))

# Dynamic plural with context
print(v.t("items_count", {"count": 1}, context="cart"))
```
