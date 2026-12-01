// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

export enum Category {
  Zero = 0,
  One = 1,
  Two = 2,
  Few = 3,
  Many = 4,
  Other = 5,
}

export const RuleType = {
  Cardinal: 0x01,
  Ordinal: 0x02,
} as const;

export const Operand = {
  N: 0, // absolute value of source number
  I: 1, // integer digits of source number
  V: 2, // count of visible fraction digits
  F: 3, // visible fraction digits with trailing zeros
  T: 4, // visible fraction digits without trailing zeros
  W: 5, // count of visible fraction digits without trailing zeros
} as const;

export interface Instruction {
  ruleType: number;
  operand: number;
  modulus: number;
  rangeMin: number;
  rangeMax: number;
}

export interface CLDROperands {
  n: number;
  i: bigint;
  v: number;
  f: bigint;
  t: bigint;
  w: number;
}

/**
 * Parses arbitrary numeric or string argument into Unicode TR35 CLDR operands.
 */
export function parseOperands(val: unknown): CLDROperands | null {
  if (val === null || val === undefined) {
    return null;
  }

  let s: string;
  let numVal: number;

  if (typeof val === "number") {
    if (!Number.isFinite(val)) {
      return null;
    }
    numVal = Math.abs(val);
    s = numVal.toString();
  } else if (typeof val === "bigint") {
    const absVal = val < 0n ? -val : val;
    return {
      n: Number(absVal),
      i: absVal,
      v: 0,
      f: 0n,
      t: 0n,
      w: 0,
    };
  } else if (typeof val === "string") {
    s = val.trim();
    if (s.startsWith("-") || s.startsWith("+")) {
      s = s.slice(1);
    }
    if (s === "") {
      return null;
    }
    numVal = Number(s);
    if (!Number.isFinite(numVal)) {
      return null;
    }
  } else {
    return null;
  }

  const parts = s.split(".");
  const intPart = parts[0];
  let iVal: bigint;
  try {
    iVal = BigInt(intPart);
  } catch {
    return null;
  }

  if (parts.length === 1) {
    return {
      n: numVal,
      i: iVal,
      v: 0,
      f: 0n,
      t: 0n,
      w: 0,
    };
  }

  const fracPart = parts[1];
  const v = fracPart.length;
  let fVal = 0n;
  try {
    fVal = BigInt(fracPart);
  } catch {
    // Ignore invalid BigInt
  }

  const trimmed = fracPart.replace(/0+$/, "");
  const w = trimmed.length;
  let tVal = 0n;
  if (w > 0) {
    try {
      tVal = BigInt(trimmed);
    } catch {
      // Ignore
    }
  }

  return {
    n: numVal,
    i: iVal,
    v,
    f: fVal,
    t: tVal,
    w,
  };
}

/**
 * Decodes an 8-byte slice into an Instruction.
 */
export function decodeInstruction(b: Uint8Array, offset: number = 0): Instruction {
  return {
    ruleType: b[offset],
    operand: b[offset + 1],
    modulus: b[offset + 2] | (b[offset + 3] << 8),
    rangeMin: b[offset + 4] | (b[offset + 5] << 8),
    rangeMax: b[offset + 6] | (b[offset + 7] << 8),
  };
}

/**
 * Checks whether an Instruction matches the given operands.
 */
export function matchInstruction(inst: Instruction, ops: CLDROperands): boolean {
  let val: bigint;
  switch (inst.operand) {
    case Operand.N:
      val = BigInt(Math.trunc(ops.n));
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
      return false;
  }

  if (inst.modulus > 0) {
    val = val % BigInt(inst.modulus);
  }

  return val >= BigInt(inst.rangeMin) && val <= BigInt(inst.rangeMax);
}

/**
 * Evaluates the CLDR plural category for a number and embedded bytecode.
 */
export function evaluateCategory(
  locale: string,
  bytecode: Uint8Array,
  num: unknown
): Category {
  const ops = parseOperands(num);
  if (!ops) {
    return Category.Other;
  }

  const norm = locale.trim().toLowerCase().replace(/-/g, "_");
  const lang = norm.split("_")[0];

  const numInst = Math.floor(bytecode.length / 8);
  if (numInst > 0) {
    const instructions: Instruction[] = new Array(numInst);
    for (let i = 0; i < numInst; i++) {
      instructions[i] = decodeInstruction(bytecode, i * 8);
    }

    switch (lang) {
      case "en":
      case "de":
      case "es":
      case "it":
      case "nl":
      case "pt":
        if (
          instructions.length >= 2 &&
          matchInstruction(instructions[0], ops) &&
          matchInstruction(instructions[1], ops)
        ) {
          return Category.One;
        }
        return Category.Other;

      case "fr":
        if (
          instructions.length >= 2 &&
          matchInstruction(instructions[0], ops) &&
          matchInstruction(instructions[1], ops)
        ) {
          return Category.One;
        }
        return Category.Other;

      case "ru":
      case "uk":
      case "be":
        if (ops.v === 0) {
          const mod10 = ops.i % 10n;
          const mod100 = ops.i % 100n;
          if (mod10 === 1n && mod100 !== 11n) {
            return Category.One;
          }
          if (mod10 >= 2n && mod10 <= 4n && (mod100 < 12n || mod100 > 14n)) {
            return Category.Few;
          }
          if (
            mod10 === 0n ||
            (mod10 >= 5n && mod10 <= 9n) ||
            (mod100 >= 11n && mod100 <= 14n)
          ) {
            return Category.Many;
          }
        }
        return Category.Other;

      case "pl":
        if (ops.v === 0) {
          if (ops.i === 1n) {
            return Category.One;
          }
          const mod10 = ops.i % 10n;
          const mod100 = ops.i % 100n;
          if (mod10 >= 2n && mod10 <= 4n && (mod100 < 12n || mod100 > 14n)) {
            return Category.Few;
          }
          return Category.Many;
        }
        return Category.Other;

      case "ar":
        if (ops.n === 0) {
          return Category.Zero;
        }
        if (ops.n === 1) {
          return Category.One;
        }
        if (ops.n === 2) {
          return Category.Two;
        }
        {
          const nInt = BigInt(Math.trunc(ops.n));
          const mod100 = nInt % 100n;
          if (mod100 >= 3n && mod100 <= 10n) {
            return Category.Few;
          }
          if (mod100 >= 11n && mod100 <= 99n) {
            return Category.Many;
          }
        }
        return Category.Other;

      case "ja":
      case "zh":
      case "ko":
      case "vi":
      case "th":
        return Category.Other;

      default: {
        let allMatch = true;
        for (const inst of instructions) {
          if (!matchInstruction(inst, ops)) {
            allMatch = false;
            break;
          }
        }
        if (allMatch) {
          return Category.One;
        }
        return Category.Other;
      }
    }
  }

  // Fallback if no bytecode present
  if (ops.i === 1n && ops.v === 0) {
    return Category.One;
  }
  return Category.Other;
}
