// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

//! Canonical CLDR modulo condition bytecode interpreter and plural evaluator.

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

#[derive(Debug, Clone, Copy, Default)]
pub struct CLDROperands {
    pub n: f64,
    pub i: u64,
    pub v: u8,
    pub f: u64,
    pub t: u64,
    pub w: u8,
}

impl CLDROperands {
    pub fn from_u64(val: u64) -> Self {
        Self {
            n: val as f64,
            i: val,
            v: 0,
            f: 0,
            t: 0,
            w: 0,
        }
    }

    pub fn from_i64(val: i64) -> Self {
        let abs = val.unsigned_abs();
        Self::from_u64(abs)
    }

    pub fn parse_str(s: &str) -> Option<Self> {
        let trimmed = s.trim();
        if trimmed.is_empty() {
            return None;
        }

        let clean = trimmed.strip_prefix('+').unwrap_or(trimmed);
        let clean = clean.strip_prefix('-').unwrap_or(clean);

        if let Some((int_part, frac_part)) = clean.split_once('.') {
            let i: u64 = int_part.parse().ok()?;
            let v = frac_part.len() as u8;
            let f: u64 = frac_part.parse().unwrap_or(0);
            let trimmed_frac = frac_part.trim_end_matches('0');
            let w = trimmed_frac.len() as u8;
            let t: u64 = if !trimmed_frac.is_empty() {
                trimmed_frac.parse().unwrap_or(0)
            } else {
                0
            };
            let n: f64 = clean.parse().unwrap_or(i as f64);
            Some(Self { n, i, v, f, t, w })
        } else {
            let i: u64 = clean.parse().ok()?;
            Some(Self::from_u64(i))
        }
    }
}

#[derive(Debug, Clone, Copy)]
pub struct Instruction {
    pub rule_type: u8,
    pub operand: u8,
    pub modulus: u16,
    pub range_min: u16,
    pub range_max: u16,
}

impl Instruction {
    pub fn decode(bytes: &[u8]) -> Self {
        Self {
            rule_type: bytes[0],
            operand: bytes[1],
            modulus: u16::from_le_bytes([bytes[2], bytes[3]]),
            range_min: u16::from_le_bytes([bytes[4], bytes[5]]),
            range_max: u16::from_le_bytes([bytes[6], bytes[7]]),
        }
    }

    pub fn matches(&self, ops: &CLDROperands) -> bool {
        let mut val = match self.operand {
            0 => ops.n as u64,
            1 => ops.i,
            2 => ops.v as u64,
            3 => ops.f,
            4 => ops.t,
            5 => ops.w as u64,
            _ => return false,
        };

        if self.modulus > 0 {
            val %= self.modulus as u64;
        }

        val >= self.range_min as u64 && val <= self.range_max as u64
    }
}

/// Evaluates the CLDR plural category for a number and locale.
pub fn evaluate_category(locale: &str, bytecode: &[u8], ops: &CLDROperands) -> Category {
    let norm = locale.trim().to_lowercase().replace('-', "_");
    let lang = norm.split('_').next().unwrap_or("");

    let num_inst = bytecode.len() / 8;
    if num_inst >= 2 {
        let inst0 = Instruction::decode(&bytecode[0..8]);
        let inst1 = Instruction::decode(&bytecode[8..16]);

        match lang {
            "en" | "de" | "es" | "it" | "nl" | "pt" => {
                if inst0.matches(ops) && inst1.matches(ops) {
                    return Category::One;
                }
                return Category::Other;
            }
            "fr" => {
                if inst0.matches(ops) && inst1.matches(ops) {
                    return Category::One;
                }
                return Category::Other;
            }
            "ru" | "uk" | "be" => {
                if ops.v == 0 {
                    let mod10 = ops.i % 10;
                    let mod100 = ops.i % 100;
                    if mod10 == 1 && mod100 != 11 {
                        return Category::One;
                    }
                    if (2..=4).contains(&mod10) && !(12..=14).contains(&mod100) {
                        return Category::Few;
                    }
                    if mod10 == 0 || (5..=9).contains(&mod10) || (11..=14).contains(&mod100) {
                        return Category::Many;
                    }
                }
                return Category::Other;
            }
            _ => {}
        }
    }

    // Default cardinal rule
    if ops.i == 1 && ops.v == 0 {
        Category::One
    } else {
        Category::Other
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_cldr_operands_int() {
        let ops = CLDROperands::parse_str("1").unwrap();
        assert_eq!(ops.i, 1);
        assert_eq!(ops.v, 0);

        let ops5 = CLDROperands::parse_str("5").unwrap();
        assert_eq!(ops5.i, 5);
        assert_eq!(ops5.v, 0);
    }
}
