#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

"""
generate_golden_smo.py — Deterministic reference sMO v2 binary generator.

Writes testdata/fixtures/minimal.smo and bidi.smo from a hand-written
layout that follows docs/specs/data_model_and_format.md, independently of
the Go compiler. internal/compiler tests compare the compiler's output with
minimal.smo byte for byte, so both writers must agree on the format.

- Standard Little-Endian (<) multi-byte integers.
- Strictly 32-byte header with magic VERB (0x56, 0x45, 0x52, 0x42).
- All sub-tables 8-byte aligned (offset % 8 == 0).
- Pure standard library only (no external dependencies).
"""

from pathlib import Path
import struct
import sys

# xxHash64 constants
PRIME64_1 = 11400714785074694791
PRIME64_2 = 14029467366897019727
PRIME64_3 = 1609587929392839161
PRIME64_4 = 9650029242287828579
PRIME64_5 = 2870177450012600261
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


VERSION = 2
HEADER_SIZE = 32
LOCALE_ENTRY_SIZE = 40
INDEX_ENTRY_SIZE = 16
VARIANT_HEADER_SIZE = 4
SEGMENT_SIZE = 12
MATRIX_HEADER_SIZE = 40
NO_FALLBACK = 0xFFFF

ENTRY_STATIC, ENTRY_PARAMETERIZED, ENTRY_DYNAMIC = 0x00, 0x01, 0x02
SEG_LITERAL, SEG_VARIABLE = 0x00, 0x01
OP_CATEGORY, OP_IN = 0x01, 0x03
OPERAND_I, OPERAND_V = 1, 2
CATEGORY_ONE = 1
FLAG_BIDI_AUTO = 0x0004

LOCALE = b"en_US"

# English cardinal rule "one: i = 1 and v = 0" as plural bytecode.
PLURAL_BYTECODE = b"".join(
    struct.pack("<BBHIII", op, arg, 0, 0, lo, hi)
    for op, arg, lo, hi in (
        (OP_CATEGORY, CATEGORY_ONE, 0, 0),
        (OP_IN, OPERAND_I, 1, 1),
        (OP_IN, OPERAND_V, 0, 0),
    )
)

LIT = SEG_LITERAL
VAR = SEG_VARIABLE

# Variants in the order the compiler assigns them: catalog order, then
# branch order within a .match message.
V_HELLO = [(LIT, "Hello, World!")]
V_WELCOME = [(LIT, "Welcome back, "), (VAR, "name"), (LIT, "!")]
V_ITEMS_ONE = [(LIT, "You have 1 item in your cart.")]
V_ITEMS_OTHER = [(LIT, "You have "), (VAR, "count"), (LIT, " items in your cart.")]
VARIANTS = [V_HELLO, V_WELCOME, V_ITEMS_ONE, V_ITEMS_OTHER]

# (context, msgid, entry type, variant or (selector, slot variants))
MESSAGES = [
    ("", "hello_world", ENTRY_STATIC, V_HELLO),
    ("", "welcome_user", ENTRY_PARAMETERIZED, V_WELCOME),
    ("cart", "items_count", ENTRY_DYNAMIC, ("count", [
        V_ITEMS_OTHER,  # zero
        V_ITEMS_ONE,  # one
        V_ITEMS_OTHER,  # two
        V_ITEMS_OTHER,  # few
        V_ITEMS_OTHER,  # many
        V_ITEMS_OTHER,  # other
    ])),
]


def align8(n: int) -> int:
    return (n + 7) & ~7


def build_smo(flags: int = 0) -> bytes:
    dir_off = HEADER_SIZE
    plural_off = dir_off + LOCALE_ENTRY_SIZE
    index_off = plural_off + len(PLURAL_BYTECODE)
    cursor = index_off + len(MESSAGES) * INDEX_ENTRY_SIZE

    matrix_off = {}
    for ctx, msgid, kind, _ in MESSAGES:
        if kind == ENTRY_DYNAMIC:
            matrix_off[msgid] = cursor
            cursor += MATRIX_HEADER_SIZE  # no exact-match entries

    variant_off = []
    for v in VARIANTS:
        variant_off.append(cursor)
        cursor += align8(VARIANT_HEADER_SIZE + len(v) * SEGMENT_SIZE)

    # String pool: segment texts in variant order, then selector names
    pool = bytearray()
    pool_off = {}

    def intern(s: str) -> None:
        if s not in pool_off:
            pool_off[s] = cursor + len(pool)
            pool.extend(s.encode("utf-8"))

    for v in VARIANTS:
        for _, text in v:
            intern(text)
    for _, _, kind, payload in MESSAGES:
        if kind == ENTRY_DYNAMIC:
            intern(payload[0])

    out = bytearray()
    out += struct.pack("<4sHHHHIQQ", b"VERB", VERSION, flags, 1, 0, HEADER_SIZE, plural_off, dir_off)
    out += struct.pack("<16sHHIQII", LOCALE, NO_FALLBACK, 0, len(MESSAGES), index_off, plural_off, len(PLURAL_BYTECODE))
    out += PLURAL_BYTECODE

    index = []
    for ctx, msgid, kind, payload in MESSAGES:
        h = xxhash64(ctx.encode() + b"\x00" + msgid.encode())
        off = matrix_off[msgid] if kind == ENTRY_DYNAMIC else variant_off[VARIANTS.index(payload)]
        index.append((h, off, kind))
    for h, off, kind in sorted(index):
        out += struct.pack("<QIB3x", h, off, kind)

    for ctx, msgid, kind, payload in MESSAGES:
        if kind != ENTRY_DYNAMIC:
            continue
        selector, slots = payload
        out += struct.pack("<II", pool_off[selector], len(selector))
        out += struct.pack("<6I", *(variant_off[VARIANTS.index(v)] for v in slots))
        out += struct.pack("<II", 0, 0)  # exact-match count, reserved

    for v in VARIANTS:
        body = struct.pack("<HH", len(v), 0)
        for kind, text in v:
            body += struct.pack("<BBHII", kind, 0, 0, pool_off[text], len(text.encode("utf-8")))
        out += body + bytes(align8(len(body)) - len(body))

    out += pool + bytes(align8(len(pool)) - len(pool))
    assert len(out) % 8 == 0
    return bytes(out)


def main() -> int:
    out_dir = Path(__file__).resolve().parent.parent / "testdata" / "fixtures"
    out_dir.mkdir(parents=True, exist_ok=True)
    for name, flags in (("minimal.smo", 0x0000), ("bidi.smo", FLAG_BIDI_AUTO)):
        data = build_smo(flags)
        (out_dir / name).write_bytes(data)
        print(f"Wrote {out_dir / name} ({len(data)} bytes)")
    return 0


if __name__ == "__main__":
    sys.exit(main())
