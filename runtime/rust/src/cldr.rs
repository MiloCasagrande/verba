// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

//! Generic CLDR plural bytecode evaluator.
//!
//! A locale's plural table is a sequence of 16-byte instructions
//! `[op u8][arg u8][reserved u16][modulus u32][min u32][max u32]`, produced
//! by `verba compile` from CLDR rules. See docs/specs/data_model_and_format.md.

#[derive(Debug, Clone, Copy, PartialEq, Eq)]
#[repr(u8)]
pub enum Category {
    Zero = 0,
    One = 1,
    Two = 2,
    Few = 3,
    Many = 4,
    Other = 5,
}

impl Category {
    fn from_u8(v: u8) -> Option<Self> {
        Some(match v {
            0 => Category::Zero,
            1 => Category::One,
            2 => Category::Two,
            3 => Category::Few,
            4 => Category::Many,
            5 => Category::Other,
            _ => return None,
        })
    }
}

const OP_CATEGORY: u8 = 0x01;
const OP_OR: u8 = 0x02;
const OP_IN: u8 = 0x03;
const OP_NOT_IN: u8 = 0x04;
const OP_RANGE: u8 = 0x05;

/// Size in bytes of one plural bytecode instruction.
pub const INSTRUCTION_SIZE: usize = 16;

/// Unicode TR35 plural operands of a number.
#[derive(Debug, Clone, Copy, Default)]
pub struct CLDROperands {
    pub n: f64,
    pub i: u64,
    pub v: u64,
    pub f: u64,
    pub t: u64,
    pub w: u64,
    /// `n` has a non-zero fractional part.
    pub fraction: bool,
}

impl CLDROperands {
    pub fn from_u64(val: u64) -> Self {
        Self {
            n: val as f64,
            i: val,
            ..Self::default()
        }
    }

    pub fn from_i64(val: i64) -> Self {
        Self::from_u64(val.unsigned_abs())
    }

    /// Parses a decimal string such as `"5"` or `"1.50"`.
    pub fn parse_str(s: &str) -> Option<Self> {
        let trimmed = s.trim();
        let clean = trimmed
            .strip_prefix('+')
            .or_else(|| trimmed.strip_prefix('-'))
            .unwrap_or(trimmed);

        let (int_part, frac) = clean.split_once('.').unwrap_or((clean, ""));
        if int_part.is_empty() || !int_part.bytes().all(|b| b.is_ascii_digit()) {
            return None;
        }
        if !frac.bytes().all(|b| b.is_ascii_digit()) {
            return None;
        }

        let mut ops = Self::from_u64(int_part.parse().ok()?);
        if !frac.is_empty() {
            ops.v = frac.len() as u64;
            ops.f = frac.parse().ok()?;
            let trimmed_frac = frac.trim_end_matches('0');
            ops.w = trimmed_frac.len() as u64;
            if !trimmed_frac.is_empty() {
                ops.t = trimmed_frac.parse().ok()?;
                ops.fraction = true;
            }
            ops.n = clean.parse().unwrap_or(ops.n);
        }
        Some(ops)
    }

    /// Whether the operand, modulo `modulus` when non-zero, lies in
    /// `[min, max]`. A non-integer `n` is never in an integer range.
    fn in_range(&self, operand: u8, modulus: u32, min: u32, max: u32) -> bool {
        let mut val = match operand {
            0 => {
                if self.fraction {
                    return false;
                }
                self.n as u64
            }
            1 => self.i,
            2 => self.v,
            3 => self.f,
            4 => self.t,
            5 => self.w,
            _ => 0, // e, c: compact exponent, always 0
        };
        if modulus > 0 {
            val %= modulus as u64;
        }
        val >= min as u64 && val <= max as u64
    }
}

fn read_u32(b: &[u8]) -> u32 {
    u32::from_le_bytes([b[0], b[1], b[2], b[3]])
}

/// Runs a locale's plural bytecode and returns the first category whose
/// rule holds, or `Category::Other`.
pub fn evaluate_category(bytecode: &[u8], ops: &CLDROperands) -> Category {
    let mut current: Option<Category> = None;
    let mut group_ok = true;
    let mut relation: Option<(bool, bool)> = None; // (in range, negated)

    for inst in bytecode.chunks_exact(INSTRUCTION_SIZE) {
        let (op, arg) = (inst[0], inst[1]);
        let (modulus, min, max) = (read_u32(&inst[4..8]), read_u32(&inst[8..12]), read_u32(&inst[12..16]));

        if op != OP_RANGE {
            if let Some((rel_in, negated)) = relation.take() {
                group_ok = group_ok && rel_in != negated;
            }
        }
        match op {
            OP_CATEGORY | OP_OR => {
                if let (Some(cat), true) = (current, group_ok) {
                    return cat;
                }
                if op == OP_CATEGORY {
                    match Category::from_u8(arg) {
                        Some(cat) => current = Some(cat),
                        None => return Category::Other, // corrupted bytecode
                    }
                }
                group_ok = true;
            }
            OP_IN | OP_NOT_IN => {
                relation = Some((ops.in_range(arg, modulus, min, max), op == OP_NOT_IN));
            }
            OP_RANGE => {
                if let Some((rel_in, negated)) = relation {
                    relation = Some((rel_in || ops.in_range(arg, modulus, min, max), negated));
                }
            }
            _ => return Category::Other,
        }
    }

    if let Some((rel_in, negated)) = relation {
        group_ok = group_ok && rel_in != negated;
    }
    match (current, group_ok) {
        (Some(cat), true) => cat,
        _ => Category::Other,
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    fn inst(op: u8, arg: u8, modulus: u32, min: u32, max: u32) -> Vec<u8> {
        let mut b = vec![op, arg, 0, 0];
        for v in [modulus, min, max] {
            b.extend_from_slice(&v.to_le_bytes());
        }
        b
    }

    #[test]
    fn test_cldr_operands() {
        let ops = CLDROperands::parse_str("1.50").unwrap();
        assert_eq!((ops.i, ops.v, ops.f, ops.t, ops.w, ops.fraction), (1, 2, 50, 5, 1, true));
        assert!(CLDROperands::parse_str("abc").is_none());
        assert!(CLDROperands::parse_str("1.x").is_none());
    }

    #[test]
    fn test_polish_rules() {
        // one: i = 1 and v = 0; few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14
        let bc: Vec<u8> = [
            inst(OP_CATEGORY, 1, 0, 0, 0),
            inst(OP_IN, 1, 0, 1, 1),
            inst(OP_IN, 2, 0, 0, 0),
            inst(OP_CATEGORY, 3, 0, 0, 0),
            inst(OP_IN, 2, 0, 0, 0),
            inst(OP_IN, 1, 10, 2, 4),
            inst(OP_NOT_IN, 1, 100, 12, 14),
        ]
        .concat();
        let cat = |s: &str| evaluate_category(&bc, &CLDROperands::parse_str(s).unwrap());
        assert_eq!(cat("1"), Category::One);
        assert_eq!(cat("22"), Category::Few);
        assert_eq!(cat("12"), Category::Other);
        assert_eq!(cat("1.5"), Category::Other);
    }
}
