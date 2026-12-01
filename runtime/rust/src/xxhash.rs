// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

//! Standard 64-bit xxHash (XXH64) implementation matching Go, JS, Python, and C.

const PRIME64_1: u64 = 11400714785074694791;
const PRIME64_2: u64 = 14029467366897019727;
const PRIME64_3: u64 = 1609587929392839161;
const PRIME64_4: u64 = 9650029242287828579;
const PRIME64_5: u64 = 2870177450012600261;

#[inline(always)]
fn round64(mut acc: u64, val: u64) -> u64 {
    acc = acc.wrapping_add(val.wrapping_mul(PRIME64_2));
    acc = acc.rotate_left(31);
    acc.wrapping_mul(PRIME64_1)
}

#[inline(always)]
fn merge_round64(mut acc: u64, val: u64) -> u64 {
    let v = round64(0, val);
    acc ^= v;
    acc.wrapping_mul(PRIME64_1).wrapping_add(PRIME64_4)
}

#[inline(always)]
fn read_u64_le(data: &[u8], offset: usize) -> u64 {
    u64::from_le_bytes(data[offset..offset + 8].try_into().unwrap())
}

#[inline(always)]
fn read_u32_le(data: &[u8], offset: usize) -> u32 {
    u32::from_le_bytes(data[offset..offset + 4].try_into().unwrap())
}

/// Computes the standard 64-bit xxHash (XXH64) of a byte slice.
pub fn xxhash64(data: &[u8], seed: u64) -> u64 {
    let len = data.len();
    let mut idx = 0;
    let mut h64: u64;

    if len >= 32 {
        let mut v1 = seed.wrapping_add(PRIME64_1).wrapping_add(PRIME64_2);
        let mut v2 = seed.wrapping_add(PRIME64_2);
        let mut v3 = seed;
        let mut v4 = seed.wrapping_sub(PRIME64_1);

        let limit = len - 32;
        while idx <= limit {
            v1 = round64(v1, read_u64_le(data, idx));
            v2 = round64(v2, read_u64_le(data, idx + 8));
            v3 = round64(v3, read_u64_le(data, idx + 16));
            v4 = round64(v4, read_u64_le(data, idx + 24));
            idx += 32;
        }

        h64 = v1
            .rotate_left(1)
            .wrapping_add(v2.rotate_left(7))
            .wrapping_add(v3.rotate_left(12))
            .wrapping_add(v4.rotate_left(18));

        h64 = merge_round64(h64, v1);
        h64 = merge_round64(h64, v2);
        h64 = merge_round64(h64, v3);
        h64 = merge_round64(h64, v4);
    } else {
        h64 = seed.wrapping_add(PRIME64_5);
    }

    h64 = h64.wrapping_add(len as u64);

    while idx + 8 <= len {
        let k1 = round64(0, read_u64_le(data, idx));
        h64 ^= k1;
        h64 = h64
            .rotate_left(27)
            .wrapping_mul(PRIME64_1)
            .wrapping_add(PRIME64_4);
        idx += 8;
    }

    if idx + 4 <= len {
        let k1 = read_u32_le(data, idx) as u64;
        h64 ^= k1.wrapping_mul(PRIME64_1);
        h64 = h64
            .rotate_left(23)
            .wrapping_mul(PRIME64_2)
            .wrapping_add(PRIME64_3);
        idx += 4;
    }

    while idx < len {
        let k1 = data[idx] as u64;
        h64 ^= k1.wrapping_mul(PRIME64_5);
        h64 = h64.rotate_left(11).wrapping_mul(PRIME64_1);
        idx += 1;
    }

    h64 ^= h64 >> 33;
    h64 = h64.wrapping_mul(PRIME64_2);
    h64 ^= h64 >> 29;
    h64 = h64.wrapping_mul(PRIME64_3);
    h64 ^= h64 >> 32;

    h64
}

/// Computes the 64-bit composite hash for `(context + "\x00" + msgid)`.
pub fn hash_key(context: Option<&str>, msgid: &str) -> u64 {
    let ctx = context.unwrap_or("");
    let total_len = ctx.len() + 1 + msgid.len();
    if total_len <= 128 {
        let mut buf = [0u8; 128];
        buf[..ctx.len()].copy_from_slice(ctx.as_bytes());
        buf[ctx.len()] = 0;
        buf[ctx.len() + 1..total_len].copy_from_slice(msgid.as_bytes());
        xxhash64(&buf[..total_len], 0)
    } else {
        let mut buf = Vec::with_capacity(total_len);
        buf.extend_from_slice(ctx.as_bytes());
        buf.push(0);
        buf.extend_from_slice(msgid.as_bytes());
        xxhash64(&buf, 0)
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn test_xxhash64_hello() {
        let h = xxhash64(b"\x00hello_world", 0);
        assert_eq!(h, hash_key(None, "hello_world"));
        assert_eq!(h, 0xfc8c54dfea0cfe49);
    }
}
