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
3. **Compile-Time Zero-Collision Guarantee**: The `verba compile` toolchain verifies that all 64-bit message hashes (`xxhash64(msgctxt + "\x00" + msgid)`) are globally unique across the project. If a collision occurs, a 32-bit compile seed is adjusted. No original string keys need to be stored in production binaries for disambiguation.

### 1.2 Binary Header (32 Bytes, 8-Byte Aligned)

```text
 0                   1                   2                   3
 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1 2 3 4 5 6 7 8 9 0 1
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                  Magic: 'VERB' (0x42524556)                   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|       Version (0x0001)        |         Flags Bitmask         |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|       Locale Count (uint16)   |      Reserved / Padding       |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                     Header Size (uint32 = 32)                 |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|               CLDR Table Byte Offset (uint64, 8B aligned)     |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|             Locale Directory Byte Offset (uint64, 8B aligned) |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

- **Magic (4 bytes)**: `0x56 0x45 0x52 0x42` (`VERB`).
- **Version (2 bytes)**: `0x0001`.
- **Flags (2 bytes)**: Bitmask:
  - Bit 0: Byte order (`0` = Little-Endian, `1` = Big-Endian).
  - Bit 1: Compression flag (`0` = uncompressed, `1` = zstd compressed payload).
  - Bit 2: BiDi isolation default (`0` = disabled, `1` = auto-isolate RTL parameters).
- **Locale Count (2 bytes)**: Number of locales contained in this binary.
- **Reserved (2 bytes)**: Set to `0x0000` to maintain 4-byte and 8-byte alignment.
- **Header Size (4 bytes)**: Total size of the header in bytes (`32`).
- **CLDR Table Offset (8 bytes)**: Absolute file offset to the canonical CLDR bytecode tables.
- **Locale Directory Offset (8 bytes)**: Absolute file offset to the locale descriptors.

---

## 2. Canonical CLDR Rule Tables & Number Formatting

To prevent SSR hydration mismatches across runtimes, `sMO` packages the exact evaluation rules and formatting symbols required for active locales.

### 2.1 Plural Modulo Condition Bytecode

Unicode CLDR plural rules (for both **cardinal** and **ordinal** numbers) rely on operand fractions and modulo arithmetic (e.g. Polish `few`: `v = 0 and i % 10 in 2..4 and i % 100 not in 12..14`).

Each rule is encoded as a compact sequence of 8-byte instructions:

```text
[Rule Type: 1B] [Operand: 1B] [Modulus: 2B] [Range Min: 2B] [Range Max: 2B]
```

- **Rule Type (1 byte)**: `0x01` = Cardinal, `0x02` = Ordinal.
- **Target Category (1 byte)**: `0: zero`, `1: one`, `2: two`, `3: few`, `4: many`, `5: other`.
- **Operand (1 byte)**: `0` = `n` (absolute value), `1` = `i` (integer digits), `2` = `v` (fraction digits count), `3` = `f` (visible fractional digits).
- **Modulus (2 bytes)**: Divisor for modulo evaluation (`0` if no modulo applied).
- **Range Min / Max (2 bytes each)**: Target value range (`value >= Min && value <= Max`).

The runtime plural evaluator iterates these compact instructions without any external dependencies. Complete rules for any language require **less than 128 bytes**.

### 2.2 Canonical Number & Currency Symbols

To eliminate SSR hydration mismatches (such as Safari using standard NBSP `\u00A0` while Chrome/Node uses narrow NBSP `\u202F` for French grouping separators), each locale descriptor embeds its canonical formatting symbols:

- `Decimal Separator (2 bytes UTF-8)`: e.g. `.` or `,`.
- `Grouping Separator (4 bytes UTF-8)`: e.g. `,`, `.` or `\u202F`.
- `Currency Symbol & Placement`: Embedded layout flags.

---

## 3. Locale Descriptors & Fallback Chains

Each locale block contains:

1. **Locale Identifier (8 bytes)**: Null-padded BCP 47 string (e.g. `en_US\0\0\0`, `fr_FR\0\0\0`).
2. **Fallback Locale Index (2 bytes)**: Index of parent locale in directory (e.g. `fr_CA` $\rightarrow$ `fr` $\rightarrow$ `0xFFFF` for root).
3. **Message Count (4 bytes)**: Number of translation entries.
4. **Index Table Offset (8 bytes, 8-byte aligned)**: Pointer to the hash index table.

---

## 4. Message Hash Index Table

The index table for each locale is an open-addressed hash table with linear probing or a sorted 16-byte array for binary search:

```text
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|                 Message ID Hash (uint64, 8 bytes)             |
|                                                               |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
|       Entry Offset (uint32)   |   Entry Type  |    Reserved   |
+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+-+
```

- **Message ID Hash (8 bytes)**: 64-bit composite hash (`xxhash64(msgctxt + "\x00" + msgid)`).
- **Entry Offset (4 bytes)**: Byte offset to the variant descriptor or decision matrix.
- **Entry Type (1 byte)**:
  - `0x00`: Static string (zero parameters, instant return).
  - `0x01`: Parameterized string (simple variable interpolation, single variant).
  - `0x02`: Dynamic selector (jump matrix / decision table).

---

## 5. Selectors & Jump Matrices (Cartesian Deduplication)

Messages with MF2 selectors (`.match $count $gender`) are compiled into flattened **1D Jump Matrices**:

- **1D Plural Matrix**: A fixed 6-element `uint16` array mapped to CLDR categories (`0: zero` through `5: other`):

  ```text
  variant_offset = Matrix[cldr_category]
  ```

- **Multidimensional Matrix (e.g. Plural × Gender)**: Flattened using fixed strides:

  ```text
  stride = 3 // 3 genders
  variant_offset = Matrix[cldr_category * stride + gender_index]
  ```

### Structural Deduplication (String Interning)

To prevent Cartesian product bloat (e.g. $4 \times 3 \times 6 = 72$ slots), multiple matrix cells point to the **same underlying variant descriptor offset** if their translated wording is identical. A 72-slot matrix referencing 4 unique translations adds only `72 * 2B = 144 bytes`.

---

## 6. Template Segment Pool & BiDi Isolation

Each variant resolves to pre-sliced template segments:

- **Segment Count (2 bytes)**.
- **Segments**:
  - `Type (1 byte)`:
    - `0x00`: Literal UTF-8 text slice.
    - `0x01`: Positional parameter index (`{ $0 }`).
    - `0x02`: Formatted number/currency parameter.
  - `Offset / Index (2 bytes)`: Argument index or literal text offset.
  - `Length (2 bytes)`: Byte length of literal text.

### BiDi Isolation

For RTL locales (Arabic, Hebrew, Persian), the runtime interpolator automatically wraps dynamic parameters (`Type 0x01` and `0x02`) in Unicode First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`), preventing punctuation flipping and text direction corruption.

---

## 7. Runtime Resolution Summary

1. **Hash Lookup**: Compute `xxhash64` in $O(1)$ time using zero-allocation streaming.
2. **Selector Jump**: If dynamic, evaluate `$count` with the embedded CLDR bytecode and look up the variant offset in the jump matrix.
3. **Template Slicing**: Slices are assembled into the output buffer with formatted parameters.
4. **Fallback Safety**: If the hash is missing in the target locale, the runtime follows the locale fallback chain. If completely absent, it falls back to in-code raw template regex substitution.
