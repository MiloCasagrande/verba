# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: MPL-2.0

"""Generic CLDR plural bytecode evaluator and xxHash64 implementation."""

from __future__ import annotations

from dataclasses import dataclass
import enum
import math
import re
import struct
from typing import Any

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


def xxhash64(data: bytes | bytearray | memoryview, seed: int = 0) -> int:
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


def hash_key(context: str, id_: str) -> int:
    """Computes xxHash64 composite key for context + \\x00 + id."""
    key_bytes = f"{context}\x00{id_}".encode("utf-8")
    return xxhash64(key_bytes)


class Category(enum.IntEnum):
    ZERO = 0
    ONE = 1
    TWO = 2
    FEW = 3
    MANY = 4
    OTHER = 5


class Operand(enum.IntEnum):
    N = 0  # absolute value
    I = 1  # integer digits
    V = 2  # number of visible fraction digits, with trailing zeros
    F = 3  # visible fraction digits, with trailing zeros
    T = 4  # visible fraction digits, without trailing zeros
    W = 5  # number of visible fraction digits, without trailing zeros


# Plural bytecode: 16-byte instructions [op u8][arg u8][reserved u16][modulus u32][min u32][max u32]
OP_CATEGORY = 0x01
OP_OR = 0x02
OP_IN = 0x03
OP_NOT_IN = 0x04
OP_RANGE = 0x05
INSTRUCTION_SIZE = 16
_INSTRUCTION = struct.Struct("<BBxxIII")

_DECIMAL = re.compile(r"(\d+)(?:\.(\d*))?")


@dataclass(slots=True)
class CLDROperands:
    """Unicode TR35 plural operands of a number."""

    n: float
    i: int
    v: int = 0
    f: int = 0
    t: int = 0
    w: int = 0
    fraction: bool = False  # n has a non-zero fractional part


def parse_operands(val: Any) -> CLDROperands | None:
    """Parses an int, float, or decimal string into CLDR operands."""
    if isinstance(val, bool) or val is None:
        return None
    if isinstance(val, int):
        return CLDROperands(n=float(abs(val)), i=abs(val))
    if isinstance(val, float):
        if not math.isfinite(val):
            return None
        s = repr(abs(val))
        if s.endswith(".0"):
            s = s[:-2]
    elif isinstance(val, str):
        s = val.strip().lstrip("+-")
    else:
        return None

    m = _DECIMAL.fullmatch(s)
    if not m:
        return None
    frac = m.group(2) or ""
    trimmed = frac.rstrip("0")
    return CLDROperands(
        n=float(s),
        i=int(m.group(1)),
        v=len(frac),
        f=int(frac) if frac else 0,
        t=int(trimmed) if trimmed else 0,
        w=len(trimmed),
        fraction=bool(trimmed),
    )


def _in_range(ops: CLDROperands, operand: int, mod: int, lo: int, hi: int) -> bool:
    """Whether the operand, modulo mod when non-zero, lies in [lo, hi].
    A non-integer n is never in an integer range."""
    if operand == Operand.N:
        if ops.fraction:
            return False
        val = ops.i
    elif operand == Operand.I:
        val = ops.i
    elif operand == Operand.V:
        val = ops.v
    elif operand == Operand.F:
        val = ops.f
    elif operand == Operand.T:
        val = ops.t
    elif operand == Operand.W:
        val = ops.w
    else:
        val = 0  # e, c: compact exponent, always 0
    if mod > 0:
        val %= mod
    return lo <= val <= hi


def evaluate_plural(bytecode: bytes | memoryview, ops: CLDROperands) -> Category:
    """Runs a locale's plural bytecode and returns the first category whose
    rule holds, or Category.OTHER."""
    current = -1
    group_ok = True
    relation: tuple[bool, bool] | None = None  # (in range, negated)

    for pos in range(0, len(bytecode) - INSTRUCTION_SIZE + 1, INSTRUCTION_SIZE):
        op, arg, mod, lo, hi = _INSTRUCTION.unpack_from(bytecode, pos)
        if op != OP_RANGE and relation is not None:
            group_ok = group_ok and relation[0] != relation[1]
            relation = None
        if op in (OP_CATEGORY, OP_OR):
            if current >= 0 and group_ok:
                return Category(current)
            if op == OP_CATEGORY:
                if arg > Category.OTHER:
                    return Category.OTHER  # corrupted bytecode
                current = arg
            group_ok = True
        elif op in (OP_IN, OP_NOT_IN):
            relation = (_in_range(ops, arg, mod, lo, hi), op == OP_NOT_IN)
        elif op == OP_RANGE:
            if relation is not None:
                relation = (relation[0] or _in_range(ops, arg, mod, lo, hi), relation[1])
        else:
            return Category.OTHER

    if relation is not None:
        group_ok = group_ok and relation[0] != relation[1]
    return Category(current) if current >= 0 and group_ok else Category.OTHER


def evaluate_category(bytecode: bytes | memoryview, val: Any) -> Category:
    """Returns the plural category of val under the given plural bytecode."""
    ops = parse_operands(val)
    return evaluate_plural(bytecode, ops) if ops is not None else Category.OTHER
