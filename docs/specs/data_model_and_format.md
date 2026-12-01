# Specification: Data Model and Format

## Overview

This specification defines the low-level structure of the **sMO (Semantic MO)** packed binary format and the compiled representation of translation templates derived from **Unicode MessageFormat 2.0 (MF2)** and **Unicode CLDR**.

The goal is to provide a zero-parser, $O(1)$ random-access binary format that guarantees deterministic, bit-for-bit isomorphic rendering across all target runtimes (Go, Python, JS/Browser).

---

## 1. The sMO Binary Format

The `sMO` format is an offset-based binary layout optimized for zero-copy memory-mapping (`mmap`) in Go and Python, and direct `ArrayBuffer` / `TypedArray` views in JavaScript.

### 1.1 Architectural Standards & Invariants

1. **Strict 8-Byte Alignment**: Every sub-table, index array, and 64-bit integer table begins at an offset that is an exact multiple of 8 (`offset % 8 === 0`). This satisfies strict CPU hardware alignment requirements (ARM64, WebAssembly) and prevents JavaScript `RangeError` when constructing `BigUint64Array`.
2. **Standard Little-Endian (LE)**: All multi-byte integers (`uint16`, `uint32`, `uint64`) are stored exclusively in Little-Endian byte order, matching x86-64, ARM64, and WebAssembly natively with zero byte-swapping overhead.
3. **Compile-Time Zero-Collision Guarantee**: The `verba compile` toolchain verifies that all 64-bit message hashes (`xxhash64(msgctxt + "\x00" + msgid)`, seed 0) are unique within a catalog and refuses to compile a catalog with a collision or a duplicate message. No original string keys need to be stored in production binaries for disambiguation.
4. **32-Bit Offsets**: Every offset inside the file is a `uint32` or wider, so a catalog can be up to 4 GiB. The compiler refuses larger catalogs.

### 1.2 Binary Header (32 Bytes, 8-Byte Aligned)

```text
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                  Magic: 'VERB' (0x42524556)                   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|       Version (0x0002)        |         Flags Bitmask         |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|       Locale Count (uint16)   |      Reserved / Padding       |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                     Header Size (uint32 = 32)                 |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|            Plural Table Section Offset (uint64, 8B aligned)   |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|             Locale Directory Byte Offset (uint64, 8B aligned) |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

- **Magic (4 bytes)**: `0x56 0x45 0x52 0x42` (`VERB`).
- **Version (2 bytes)**: `0x0002`. Runtimes reject any other version.
- **Flags (2 bytes)**: Bitmask:
  - Bit 0: Byte order (`0` = Little-Endian, `1` = Big-Endian).
  - Bit 1: Compression flag (`0` = uncompressed, `1` = zstd compressed payload).
  - Bit 2: BiDi isolation default (`0` = disabled, `1` = auto-isolate RTL parameters).
- **Locale Count (2 bytes)**: Number of locales contained in this binary.
- **Reserved (2 bytes)**: Set to `0x0000` to maintain 4-byte and 8-byte alignment.
- **Header Size (4 bytes)**: Total size of the header in bytes (`32`).
- **Plural Table Section Offset (8 bytes)**: Absolute file offset of the first plural bytecode table. Each locale descriptor points to its own table.
- **Locale Directory Offset (8 bytes)**: Absolute file offset to the locale descriptors.

---

## 2. Canonical CLDR Rule Tables & Number Formatting

To prevent SSR hydration mismatches across runtimes, `sMO` packages the exact evaluation rules and formatting symbols required for active locales.

### 2.1 Plural Rule Bytecode

`verba compile` translates the locale's Unicode CLDR cardinal plural rules, taken from the embedded `internal/cldr/data/plurals.json` (CLDR 49), (for example Polish `few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14`) into bytecode. Runtimes evaluate it with one generic interpreter and contain no per-language rules.

Each instruction is 16 bytes:

```text
[Op: 1B] [Arg: 1B] [Reserved: 2B] [Modulus: u32] [Range Min: u32] [Range Max: u32]
```

| Op     | Name       | Meaning                                                                                       |
| ------ | ---------- | --------------------------------------------------------------------------------------------- |
| `0x01` | `CATEGORY` | Starts the rule of category `Arg` (`0` zero, `1` one, `2` two, `3` few, `4` many, `5` other). |
| `0x02` | `OR`       | Starts another AND group of the current rule.                                                 |
| `0x03` | `IN`       | Starts a relation: operand `Arg`, taken modulo `Modulus` when non-zero, lies in `[Min, Max]`. |
| `0x04` | `NOT_IN`   | Starts a negated relation (`!=`).                                                             |
| `0x05` | `RANGE`    | Adds another `[Min, Max]` range to the preceding relation (`i % 10 = 2..4,6`).                |

Operands (`Arg` of `IN`, `NOT_IN`, `RANGE`): `0` = `n`, `1` = `i`, `2` = `v`, `3` = `f`, `4` = `t`, `5` = `w`, `6` = `e`, `7` = `c`. Runtimes treat `e` and `c` as `0`. A non-integer `n` is never inside an integer range.

A rule holds when all relations of any of its AND groups hold. The evaluator returns the category of the first rule that holds, or `other`. An empty table (Japanese, Chinese) always yields `other`. Unknown opcodes or categories make the evaluator return `other`.

### 2.2 Canonical Number & Currency Symbols

To eliminate SSR hydration mismatches (such as Safari using standard NBSP `\u00A0` while Chrome/Node uses narrow NBSP `\u202F` for French grouping separators), each locale descriptor embeds its canonical formatting symbols:

- `Decimal Separator (2 bytes UTF-8)`: e.g. `.` or `,`.
- `Grouping Separator (4 bytes UTF-8)`: e.g. `,`, `.` or `\u202F`.
- `Currency Symbol & Placement`: Embedded layout flags.

---

## 3. Locale Descriptors & Fallback Chains

Each locale descriptor is 40 bytes:

| Offset | Size | Field                                                                                      |
| ------ | ---- | ------------------------------------------------------------------------------------------ |
| 0      | 16   | Locale identifier, UTF-8, NUL-padded (e.g. `zh_Hant_TW`). The compiler rejects longer IDs. |
| 16     | 2    | Fallback locale index (`0xFFFF` for none). Runtimes bound the chain to the locale count.   |
| 18     | 2    | Reserved (`0`).                                                                            |
| 20     | 4    | Message count.                                                                             |
| 24     | 8    | Index table offset (8-byte aligned).                                                       |
| 32     | 4    | Plural table offset (8-byte aligned).                                                      |
| 36     | 4    | Plural table size in bytes (a multiple of 16).                                             |

---

## 4. Message Hash Index Table

The index table for each locale is an array of 16-byte entries sorted by hash for binary search:

```text
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                 Message ID Hash (uint64, 8 bytes)             |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|       Entry Offset (uint32)   |   Entry Type  |    Reserved   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

- **Message ID Hash (8 bytes)**: 64-bit composite hash (`xxhash64(msgctxt + "\x00" + msgid)`).
- **Entry Offset (4 bytes)**: Byte offset of the variant (static and parameterized entries) or of the jump matrix (dynamic entries).
- **Entry Type (1 byte)**:
  - `0x00`: Static string (zero parameters, instant return).
  - `0x01`: Parameterized string (simple variable interpolation, single variant).
  - `0x02`: Dynamic selector (jump matrix / decision table).

---

## 5. Selectors & Jump Matrices

A message with a single MF2 selector (`.match $count`) or gettext plural forms (`msgid_plural`, selector `count`) compiles to a jump matrix:

| Offset | Size     | Field                                                                 |
| ------ | -------- | --------------------------------------------------------------------- |
| 0      | 4        | Selector variable name: string offset.                                |
| 4      | 4        | Selector variable name: length in bytes.                              |
| 8      | 6 × 4    | Variant offset for each plural category, `zero` through `other`.      |
| 32     | 4        | Number of exact-match entries (`k`).                                  |
| 36     | 4        | Reserved (`0`).                                                       |
| 40     | `k` × 16 | Exact matches: value (`uint64`), variant offset (`uint32`), reserved. |

Runtimes read the selector argument by name. When it is a non-negative integer equal to an exact-match value (MF2 keys such as `0`), that variant wins. Otherwise the locale's plural bytecode picks the category slot. A missing or non-numeric selector uses the `other` slot. Categories without their own variant point at the `*` variant.

For `msgid_plural` messages, the compiler maps `msgstr[N]` to categories through the catalog's `Plural-Forms` header: each category's smallest integer example is run through the gettext formula. Without the header, forms follow the locale's category order.

Selectors over more than one variable are not supported yet and fail to compile.

### Structural Deduplication

Identical variants are stored once; matrix slots and index entries share their offset.

---

## 6. Variants, Segments & BiDi Isolation

A variant is a 4-byte header (`segment count: u16`, reserved `u16`) followed by 12-byte segments, padded to 8 bytes:

```text
[Type: 1B] [Reserved: 3B] [Offset: u32] [Length: u32]
```

- `0x00`: Literal UTF-8 text at `[Offset, Offset + Length)`.
- `0x01`: Variable. `[Offset, Offset + Length)` holds the variable's name, such as `name` or `0`. Runtimes look the argument up by that name; a missing argument renders as `{name}`.

Static entries have no segments or a single literal segment, which runtimes return without copying.

### BiDi Isolation

For RTL locales (Arabic, Hebrew, Persian), the runtime interpolator automatically wraps variables (`Type 0x01`) in Unicode First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`), preventing punctuation flipping and text direction corruption.

---

## 7. Runtime Resolution Summary

1. **Hash Lookup**: Compute `xxhash64` in $O(1)$ time using zero-allocation streaming.
2. **Selector Jump**: If dynamic, read the selector argument by name, try exact matches, then evaluate the locale's plural bytecode and take the variant offset from the jump matrix.
3. **Template Slicing**: Slices are assembled into the output buffer with formatted parameters.
4. **Fallback Safety**: If the hash is missing in the target locale, the runtime follows the locale fallback chain. If completely absent, it falls back to in-code raw template regex substitution.
