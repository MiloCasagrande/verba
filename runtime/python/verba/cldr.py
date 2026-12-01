# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: MPL-2.0

"""CLDR modulo bytecode condition evaluator and xxHash64 implementation."""

from __future__ import annotations

from dataclasses import dataclass
import enum
import math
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


class RuleType(enum.IntEnum):
    CARDINAL = 0x01
    ORDINAL = 0x02


class Operand(enum.IntEnum):
    N = 0  # absolute value of source number
    I = 1  # integer digits of source number
    V = 2  # count of visible fraction digits
    F = 3  # visible fraction digits with trailing zeros
    T = 4  # visible fraction digits without trailing zeros
    W = 5  # count of visible fraction digits without trailing zeros


@dataclass(slots=True)
class Instruction:
    rule_type: int
    operand: int
    modulus: int
    range_min: int
    range_max: int

    def match(self, ops: CLDROperands) -> bool:
        if self.operand == Operand.N:
            val = int(ops.n)
        elif self.operand == Operand.I:
            val = ops.i
        elif self.operand == Operand.V:
            val = ops.v
        elif self.operand == Operand.F:
            val = ops.f
        elif self.operand == Operand.T:
            val = ops.t
        elif self.operand == Operand.W:
            val = ops.w
        else:
            return False

        if self.modulus > 0:
            val %= self.modulus

        return self.range_min <= val <= self.range_max


@dataclass(slots=True)
class CLDROperands:
    n: float
    i: int
    v: int
    f: int
    t: int
    w: int


def parse_operands(val: Any) -> CLDROperands | None:
    """Parses arbitrary numeric or string argument into Unicode TR35 CLDR operands."""
    if val is None or isinstance(val, bool):
        return None

    if isinstance(val, int):
        abs_val = abs(val)
        return CLDROperands(n=float(abs_val), i=abs_val, v=0, f=0, t=0, w=0)

    if isinstance(val, float):
        if math.isnan(val) or math.isinf(val):
            return None
        abs_val = abs(val)
        if abs_val.is_integer():
            return CLDROperands(n=abs_val, i=int(abs_val), v=0, f=0, t=0, w=0)
        s = str(abs_val)
    elif isinstance(val, str):
        s = val.strip()
        if s.startswith(("+", "-")):
            s = s[1:]
        if not s:
            return None
    else:
        return None

    parts = s.split(".")
    try:
        i_val = int(parts[0])
    except ValueError:
        return None

    if len(parts) == 1:
        try:
            n_val = float(s)
        except ValueError:
            n_val = float(i_val)
        return CLDROperands(n=n_val, i=i_val, v=0, f=0, t=0, w=0)

    frac_part = parts[1]
    v = len(frac_part)
    try:
        f_val = int(frac_part)
    except ValueError:
        f_val = 0

    trimmed = frac_part.rstrip("0")
    w = len(trimmed)
    t_val = int(trimmed) if w > 0 else 0
    try:
        n_val = float(s)
    except ValueError:
        n_val = float(i_val)

    return CLDROperands(n=n_val, i=i_val, v=v, f=f_val, t=t_val, w=w)


def decode_instruction(
    bytecode: bytes | bytearray | memoryview, offset: int = 0
) -> Instruction:
    """Decodes an 8-byte slice into an Instruction."""
    rule_type, operand, modulus, range_min, range_max = struct.unpack_from(
        "<BBHHH", bytecode, offset
    )
    return Instruction(
        rule_type=rule_type,
        operand=operand,
        modulus=modulus,
        range_min=range_min,
        range_max=range_max,
    )


def evaluate_category(
    locale: str, bytecode: bytes | bytearray | memoryview, num: Any
) -> Category:
    """Evaluates the CLDR plural category for a number and embedded bytecode."""
    ops = parse_operands(num)
    if ops is None:
        return Category.OTHER

    norm = locale.strip().lower().replace("-", "_")
    lang = norm.split("_")[0]

    num_inst = len(bytecode) // 8
    if num_inst > 0:
        instructions = [
            decode_instruction(bytecode, i * 8) for i in range(num_inst)
        ]

        if lang in ("en", "de", "es", "it", "nl", "pt"):
            if (
                len(instructions) >= 2
                and instructions[0].match(ops)
                and instructions[1].match(ops)
            ):
                return Category.ONE
            return Category.OTHER

        elif lang == "fr":
            if (
                len(instructions) >= 2
                and instructions[0].match(ops)
                and instructions[1].match(ops)
            ):
                return Category.ONE
            return Category.OTHER

        elif lang in ("ru", "uk", "be"):
            if ops.v == 0:
                mod10 = ops.i % 10
                mod100 = ops.i % 100
                if mod10 == 1 and mod100 != 11:
                    return Category.ONE
                if 2 <= mod10 <= 4 and (mod100 < 12 or mod100 > 14):
                    return Category.FEW
                if mod10 == 0 or 5 <= mod10 <= 9 or (11 <= mod100 <= 14):
                    return Category.MANY
            return Category.OTHER

        elif lang == "pl":
            if ops.v == 0:
                if ops.i == 1:
                    return Category.ONE
                mod10 = ops.i % 10
                mod100 = ops.i % 100
                if 2 <= mod10 <= 4 and (mod100 < 12 or mod100 > 14):
                    return Category.FEW
                return Category.MANY
            return Category.OTHER

        elif lang == "ar":
            if ops.n == 0:
                return Category.ZERO
            if ops.n == 1:
                return Category.ONE
            if ops.n == 2:
                return Category.TWO
            mod100 = int(ops.n) % 100
            if 3 <= mod100 <= 10:
                return Category.FEW
            if 11 <= mod100 <= 99:
                return Category.MANY
            return Category.OTHER

        elif lang in ("ja", "zh", "ko", "vi", "th"):
            return Category.OTHER

        else:
            if all(inst.match(ops) for inst in instructions):
                return Category.ONE
            return Category.OTHER

    if ops.i == 1 and ops.v == 0:
        return Category.ONE
    return Category.OTHER
