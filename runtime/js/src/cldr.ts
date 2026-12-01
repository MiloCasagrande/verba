// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

/**
 * Generic CLDR plural bytecode evaluator. A locale's plural table is a list of
 * 16-byte instructions [op u8][arg u8][reserved u16][modulus u32][min u32][max u32]
 * produced by `verba compile`. See docs/specs/data_model_and_format.md.
 */

export enum Category {
  Zero = 0,
  One = 1,
  Two = 2,
  Few = 3,
  Many = 4,
  Other = 5,
}

export const Operand = {
  N: 0, // absolute value of source number
  I: 1, // integer digits of source number
  V: 2, // count of visible fraction digits
  F: 3, // visible fraction digits with trailing zeros
  T: 4, // visible fraction digits without trailing zeros
  W: 5, // count of visible fraction digits without trailing zeros
} as const;

const OP_CATEGORY = 0x01;
const OP_OR = 0x02;
const OP_IN = 0x03;
const OP_NOT_IN = 0x04;
const OP_RANGE = 0x05;
export const INSTRUCTION_SIZE = 16;

export interface CLDROperands {
  n: number;
  i: bigint;
  v: number;
  f: bigint;
  t: bigint;
  w: number;
  /** n has a non-zero fractional part */
  fraction: boolean;
}

const DECIMAL = /^(\d+)(?:\.(\d*))?$/;

/**
 * Parses a number, bigint, or decimal string into Unicode TR35 CLDR operands.
 */
export function parseOperands(val: unknown): CLDROperands | null {
  let s: string;
  if (typeof val === "number") {
    if (!Number.isFinite(val)) return null;
    s = Math.abs(val).toString();
    if (s.includes("e")) return null;
  } else if (typeof val === "bigint") {
    s = (val < 0n ? -val : val).toString();
  } else if (typeof val === "string") {
    s = val.trim().replace(/^[+-]/, "");
  } else {
    return null;
  }

  const m = DECIMAL.exec(s);
  if (!m) return null;
  const frac = m[2] ?? "";
  const trimmed = frac.replace(/0+$/, "");
  return {
    n: Number(s),
    i: BigInt(m[1]),
    v: frac.length,
    f: frac ? BigInt(frac) : 0n,
    t: trimmed ? BigInt(trimmed) : 0n,
    w: trimmed.length,
    fraction: trimmed.length > 0,
  };
}

/**
 * Whether the operand, modulo `mod` when non-zero, lies in [min, max].
 * A non-integer n is never in an integer range.
 */
function inRange(ops: CLDROperands, operand: number, mod: number, min: number, max: number): boolean {
  let val: bigint;
  switch (operand) {
    case Operand.N:
      if (ops.fraction) return false;
      val = ops.i;
      break;
    case Operand.I:
      val = ops.i;
      break;
    case Operand.V:
      val = BigInt(ops.v);
      break;
    case Operand.F:
      val = ops.f;
      break;
    case Operand.T:
      val = ops.t;
      break;
    case Operand.W:
      val = BigInt(ops.w);
      break;
    default:
      val = 0n; // e, c: compact exponent, always 0
  }
  if (mod > 0) val %= BigInt(mod);
  return val >= BigInt(min) && val <= BigInt(max);
}

/**
 * Runs a locale's plural bytecode and returns the first category whose rule
 * holds, or Category.Other.
 */
export function evaluatePlural(bytecode: Uint8Array, ops: CLDROperands): Category {
  const view = new DataView(bytecode.buffer, bytecode.byteOffset, bytecode.byteLength);
  let current = -1;
  let groupOK = true;
  let inRelation = false;
  let relIn = false;
  let relNegate = false;

  for (let pos = 0; pos + INSTRUCTION_SIZE <= bytecode.length; pos += INSTRUCTION_SIZE) {
    const op = bytecode[pos];
    const arg = bytecode[pos + 1];
    const mod = view.getUint32(pos + 4, true);
    const min = view.getUint32(pos + 8, true);
    const max = view.getUint32(pos + 12, true);

    if (op !== OP_RANGE && inRelation) {
      groupOK = groupOK && relIn !== relNegate;
      inRelation = false;
    }
    switch (op) {
      case OP_CATEGORY:
      case OP_OR:
        if (current >= 0 && groupOK) return current;
        if (op === OP_CATEGORY) {
          if (arg > Category.Other) return Category.Other; // corrupted bytecode
          current = arg;
        }
        groupOK = true;
        break;
      case OP_IN:
      case OP_NOT_IN:
        inRelation = true;
        relNegate = op === OP_NOT_IN;
        relIn = inRange(ops, arg, mod, min, max);
        break;
      case OP_RANGE:
        relIn = relIn || inRange(ops, arg, mod, min, max);
        break;
      default:
        return Category.Other;
    }
  }

  if (inRelation) groupOK = groupOK && relIn !== relNegate;
  return current >= 0 && groupOK ? current : Category.Other;
}

/**
 * Returns the plural category of `val` under the given plural bytecode.
 * Values that are not numbers get Category.Other.
 */
export function evaluateCategory(bytecode: Uint8Array, val: unknown): Category {
  const ops = parseOperands(val);
  return ops ? evaluatePlural(bytecode, ops) : Category.Other;
}
