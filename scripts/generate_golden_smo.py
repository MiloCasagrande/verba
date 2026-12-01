#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

"""
generate_golden_smo.py — Deterministic reference sMO binary generator.

Generates testdata/fixtures/minimal.smo according to docs/specs/data_model_and_format.md
and AGENTS.md architectural invariants:
- Standard Little-Endian (<) multi-byte integers.
- Strictly 32-byte header with magic VERB (0x56, 0x45, 0x52, 0x42).
- All sub-tables, hash index arrays, and 64-bit integer values 8-byte aligned (offset % 8 == 0).
- Pure standard library only (no external dependencies).
"""

import os
from pathlib import Path
import struct
import sys

# xxHash64 constants
PRIME64_1 = 11400714785074694791
PRIME64_2 = 14029467366897019727
PRIME64_3 = 1609587929392839161
PRIME64_4 = 9650029242287828579
PRIME64_5 = 2870177450012600261
MASK64 = 0xFFFFFFFFFFFFFFFF


def _rol(x: int, r: int) -> int:
    return (((x << r) & MASK64) | (x >> (64 - r))) & MASK64


def _round64(acc: int, val: int) -> int:
    acc = (acc + val * PRIME64_2) & MASK64
    acc = _rol(acc, 31)
    acc = (acc * PRIME64_1) & MASK64
    return acc


def _merge_round64(acc: int, val: int) -> int:
    val = _round64(0, val)
    acc = (acc ^ val) & MASK64
    acc = (acc * PRIME64_1 + PRIME64_4) & MASK64
    return acc


def xxhash64(data: bytes, seed: int = 0) -> int:
    """Standard 64-bit xxHash (XXH64) implementation with seed 0."""
    length = len(data)
    idx = 0

    if length >= 32:
        v1 = (seed + PRIME64_1 + PRIME64_2) & MASK64
        v2 = (seed + PRIME64_2) & MASK64
        v3 = seed & MASK64
        v4 = (seed - PRIME64_1) & MASK64

        limit = length - 32
        while idx <= limit:
            p1, p2, p3, p4 = struct.unpack_from("<QQQQ", data, idx)
            v1 = _round64(v1, p1)
            v2 = _round64(v2, p2)
            v3 = _round64(v3, p3)
            v4 = _round64(v4, p4)
            idx += 32

        h64 = (_rol(v1, 1) + _rol(v2, 7) + _rol(v3, 12) + _rol(v4, 18)) & MASK64
        h64 = _merge_round64(h64, v1)
        h64 = _merge_round64(h64, v2)
        h64 = _merge_round64(h64, v3)
        h64 = _merge_round64(h64, v4)
    else:
        h64 = (seed + PRIME64_5) & MASK64

    h64 = (h64 + length) & MASK64

    while idx + 8 <= length:
        (k1,) = struct.unpack_from("<Q", data, idx)
        k1 = _round64(0, k1)
        h64 = (h64 ^ k1) & MASK64
        h64 = (_rol(h64, 27) * PRIME64_1 + PRIME64_4) & MASK64
        idx += 8

    if idx + 4 <= length:
        (k1,) = struct.unpack_from("<I", data, idx)
        h64 = (h64 ^ ((k1 * PRIME64_1) & MASK64)) & MASK64
        h64 = (_rol(h64, 23) * PRIME64_2 + PRIME64_3) & MASK64
        idx += 4

    while idx < length:
        k1 = data[idx]
        h64 = (h64 ^ ((k1 * PRIME64_5) & MASK64)) & MASK64
        h64 = (_rol(h64, 11) * PRIME64_1) & MASK64
        idx += 1

    h64 = (h64 ^ (h64 >> 33)) & MASK64
    h64 = (h64 * PRIME64_2) & MASK64
    h64 = (h64 ^ (h64 >> 29)) & MASK64
    h64 = (h64 * PRIME64_3) & MASK64
    h64 = (h64 ^ (h64 >> 32)) & MASK64

    return h64


def pad_to_alignment(data: bytearray, alignment: int = 8) -> None:
    """Appends null bytes to align buffer length to the given boundary."""
    rem = len(data) % alignment
    if rem != 0:
        data.extend(b"\x00" * (alignment - rem))


def build_smo(flags: int = 0) -> bytes:
    """Constructs the golden sMO binary vector with strict 8-byte alignment."""
    buffer = bytearray()

    # Pre-calculate layout offsets:
    # 0..31: Primary Header (32 bytes)
    cldr_table_offset = 32

    # 32..47: CLDR Bytecode (16 bytes)
    # 2 instructions:
    #   1) Cardinal (0x01), i (1), mod 0, min 1, max 1
    #   2) Cardinal (0x01), v (2), mod 0, min 0, max 0
    cldr_table = bytearray()
    cldr_table.extend(struct.pack("<BBHHH", 0x01, 1, 0, 1, 1))
    cldr_table.extend(struct.pack("<BBHHH", 0x01, 2, 0, 0, 0))
    pad_to_alignment(cldr_table, 8)

    locale_dir_offset = cldr_table_offset + len(cldr_table)  # 48

    # Locale Directory entry for "en_US" (24 bytes)
    # - locale_id: "en_US\0\0\0" (8 bytes)
    # - fallback: 0xFFFF (2 bytes, uint16)
    # - message_count: 3 (4 bytes, uint32)
    # - padding: 0 (2 bytes, uint16)
    # - index_table_offset: uint64 (8 bytes, starts at offset 16 within entry)
    locale_dir_entry_size = 24
    index_table_offset = locale_dir_offset + locale_dir_entry_size  # 72

    # 72..119: Hash Index Table (3 entries * 16 bytes = 48 bytes)
    # Sorted by 64-bit composite hash ascending:
    # Entry struct: <Q I B 3x (hash: uint64, entry_offset: uint32, entry_type: uint8, reserved: 3 bytes)
    # Type 0x00: Static, 0x01: Parameterized, 0x02: Dynamic Selector
    index_table_size = 3 * 16  # 48 bytes
    jump_matrix_offset = index_table_offset + index_table_size  # 120

    # 120..135: Jump Matrix for items_count (dynamic selector, 16 bytes aligned)
    # 6 elements of uint16 for CLDR categories 0..5 (zero, one, two, few, many, other)
    # 6 * 2 = 12 bytes + 4 bytes padding = 16 bytes
    jump_matrix_size = 16
    variant_pool_offset = jump_matrix_offset + jump_matrix_size  # 136

    # Variants in pool:
    # Variant A (hello_world, static): 1 segment [Literal("Hello, World!")]
    #   segment_count: uint16 = 1
    #   segment 0: type: uint8 = 0, offset: uint16, length: uint16 = 13
    #   size: 2 + 5 = 7 bytes -> padded to 8 bytes (136..143)
    variant_a_offset = variant_pool_offset  # 136

    # Variant B (welcome_user, parameterized): 3 segments
    #   segment_count: uint16 = 3
    #   segment 0: Literal("Welcome back, ") len 14
    #   segment 1: Var(0)
    #   segment 2: Literal("!") len 1
    #   size: 2 + 15 = 17 bytes -> padded to 24 bytes (144..167)
    variant_b_offset = variant_a_offset + 8  # 144

    # Variant C (items_count, one): 1 segment [Literal("You have 1 item in your cart.")]
    #   size: 2 + 5 = 7 bytes -> padded to 8 bytes (168..175)
    variant_c_offset = variant_b_offset + 24  # 168

    # Variant D (items_count, other): 3 segments
    #   segment 0: Literal("You have ") len 9
    #   segment 1: Var(0)
    #   segment 2: Literal(" items in your cart.") len 20
    #   size: 2 + 15 = 17 bytes -> padded to 24 bytes (176..199)
    variant_d_offset = variant_c_offset + 8  # 176

    string_pool_offset = variant_d_offset + 24  # 200

    # String Pool literals:
    str_hello = b"Hello, World!"
    str_welcome_prefix = b"Welcome back, "
    str_welcome_suffix = b"!"
    str_items_one = b"You have 1 item in your cart."
    str_items_other_prefix = b"You have "
    str_items_other_suffix = b" items in your cart."

    off_hello = string_pool_offset
    off_welcome_prefix = off_hello + len(str_hello)
    off_welcome_suffix = off_welcome_prefix + len(str_welcome_prefix)
    off_items_one = off_welcome_suffix + len(str_welcome_suffix)
    off_items_other_prefix = off_items_one + len(str_items_one)
    off_items_other_suffix = off_items_other_prefix + len(str_items_other_prefix)

    # 1. Primary Header (32 bytes)
    # Magic: 'VERB' (0x56 0x45 0x52 0x42)
    # Version: 0x0001
    # Flags: 0x0000 (LE, uncompressed, bidi default disabled)
    # Locale Count: 1
    # Reserved: 0x0000
    # Header Size: 32
    # CLDR Table Byte Offset: uint64
    # Locale Directory Byte Offset: uint64
    header = struct.pack(
        "<4sHHHHIQQ",
        b"VERB",
        1,
        flags,
        1,
        0,
        32,
        cldr_table_offset,
        locale_dir_offset,
    )
    assert len(header) == 32
    buffer.extend(header)

    # 2. CLDR Bytecode Table (offset 32)
    assert len(buffer) == cldr_table_offset
    assert cldr_table_offset % 8 == 0
    buffer.extend(cldr_table)

    # 3. Locale Directory (offset 48)
    assert len(buffer) == locale_dir_offset
    assert locale_dir_offset % 8 == 0
    locale_dir_entry = struct.pack(
        "<8sHIHQ",
        b"en_US\x00\x00\x00",
        0xFFFF,
        3,
        0,
        index_table_offset,
    )
    assert len(locale_dir_entry) == locale_dir_entry_size
    buffer.extend(locale_dir_entry)

    # 4. Hash Index Table (offset 72)
    assert len(buffer) == index_table_offset
    assert index_table_offset % 8 == 0

    hash_hello = xxhash64(b"\x00hello_world")
    hash_welcome = xxhash64(b"\x00welcome_user")
    hash_items = xxhash64(b"cart\x00items_count")

    entries = [
        # (hash, entry_offset, entry_type, name)
        (hash_items, jump_matrix_offset, 0x02, "items_count"),
        (hash_welcome, variant_b_offset, 0x01, "welcome_user"),
        (hash_hello, variant_a_offset, 0x00, "hello_world"),
    ]
    # Sort by 64-bit hash ascending for binary search
    entries.sort(key=lambda e: e[0])

    for h, off, entry_type, _ in entries:
        buffer.extend(struct.pack("<QIB3x", h, off, entry_type))

    # 5. Jump Matrix for items_count (offset 120)
    assert len(buffer) == jump_matrix_offset
    assert jump_matrix_offset % 8 == 0
    # Plural categories: 0: zero, 1: one, 2: two, 3: few, 4: many, 5: other
    # category 1 (one) -> variant_c; all others -> variant_d (other)
    jump_matrix = struct.pack(
        "<6H4x",
        variant_d_offset,  # 0: zero -> other
        variant_c_offset,  # 1: one -> variant_c
        variant_d_offset,  # 2: two -> other
        variant_d_offset,  # 3: few -> other
        variant_d_offset,  # 4: many -> other
        variant_d_offset,  # 5: other -> variant_d
    )
    assert len(jump_matrix) == jump_matrix_size
    buffer.extend(jump_matrix)

    # 6. Variant Descriptors Pool (offset 136)
    # Variant A: hello_world
    assert len(buffer) == variant_a_offset
    assert variant_a_offset % 8 == 0
    var_a = bytearray()
    var_a.extend(struct.pack("<H", 1))  # 1 segment
    var_a.extend(struct.pack("<BHH", 0x00, off_hello, len(str_hello)))
    pad_to_alignment(var_a, 8)
    assert len(var_a) == 8
    buffer.extend(var_a)

    # Variant B: welcome_user
    assert len(buffer) == variant_b_offset
    assert variant_b_offset % 8 == 0
    var_b = bytearray()
    var_b.extend(struct.pack("<H", 3))  # 3 segments
    var_b.extend(struct.pack("<BHH", 0x00, off_welcome_prefix, len(str_welcome_prefix)))
    var_b.extend(struct.pack("<BHH", 0x01, 0, 0))  # Var(0)
    var_b.extend(struct.pack("<BHH", 0x00, off_welcome_suffix, len(str_welcome_suffix)))
    pad_to_alignment(var_b, 8)
    assert len(var_b) == 24
    buffer.extend(var_b)

    # Variant C: items_count [one]
    assert len(buffer) == variant_c_offset
    assert variant_c_offset % 8 == 0
    var_c = bytearray()
    var_c.extend(struct.pack("<H", 1))  # 1 segment
    var_c.extend(struct.pack("<BHH", 0x00, off_items_one, len(str_items_one)))
    pad_to_alignment(var_c, 8)
    assert len(var_c) == 8
    buffer.extend(var_c)

    # Variant D: items_count [other]
    assert len(buffer) == variant_d_offset
    assert variant_d_offset % 8 == 0
    var_d = bytearray()
    var_d.extend(struct.pack("<H", 3))  # 3 segments
    var_d.extend(struct.pack("<BHH", 0x00, off_items_other_prefix, len(str_items_other_prefix)))
    var_d.extend(struct.pack("<BHH", 0x01, 0, 0))  # Var(0)
    var_d.extend(struct.pack("<BHH", 0x00, off_items_other_suffix, len(str_items_other_suffix)))
    pad_to_alignment(var_d, 8)
    assert len(var_d) == 24
    buffer.extend(var_d)

    # 7. String Pool (offset 200)
    assert len(buffer) == string_pool_offset
    assert string_pool_offset % 8 == 0
    buffer.extend(str_hello)
    buffer.extend(str_welcome_prefix)
    buffer.extend(str_welcome_suffix)
    buffer.extend(str_items_one)
    buffer.extend(str_items_other_prefix)
    buffer.extend(str_items_other_suffix)
    pad_to_alignment(buffer, 8)

    assert len(buffer) % 8 == 0
    return bytes(buffer)


def main() -> int:
    fixtures_dir = Path(__file__).resolve().parent.parent / "testdata" / "fixtures"
    fixtures_dir.mkdir(parents=True, exist_ok=True)

    # ponytail: loop over (filename, flags) pairs instead of duplicating file-write boilerplate
    for name, flags in (("minimal.smo", 0x0000), ("bidi.smo", 0x0004)):
        out = fixtures_dir / name
        smo_bytes = build_smo(flags)
        out.write_bytes(smo_bytes)
        print(f"Generated golden sMO binary: {out} ({len(smo_bytes)} bytes)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
