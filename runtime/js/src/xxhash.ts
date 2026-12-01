// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

const PRIME64_1 = 11400714785074694791n;
const PRIME64_2 = 14029467366897019727n;
const PRIME64_3 = 1609587929392839161n;
const PRIME64_4 = 9650029242287828579n;
const PRIME64_5 = 2870177450012600261n;
const MASK64 = 0xffffffffffffffffn;

const textEncoder = new TextEncoder();

function rol64(x: bigint, r: bigint): bigint {
  return (((x << r) & MASK64) | (x >> (64n - r))) & MASK64;
}

function round64(acc: bigint, val: bigint): bigint {
  acc = (acc + val * PRIME64_2) & MASK64;
  acc = rol64(acc, 31n);
  acc = (acc * PRIME64_1) & MASK64;
  return acc;
}

function mergeRound64(acc: bigint, val: bigint): bigint {
  val = round64(0n, val);
  acc = (acc ^ val) & MASK64;
  acc = (acc * PRIME64_1 + PRIME64_4) & MASK64;
  return acc;
}

function readUint64LE(data: Uint8Array, offset: number): bigint {
  const b0 = BigInt(data[offset]);
  const b1 = BigInt(data[offset + 1]);
  const b2 = BigInt(data[offset + 2]);
  const b3 = BigInt(data[offset + 3]);
  const b4 = BigInt(data[offset + 4]);
  const b5 = BigInt(data[offset + 5]);
  const b6 = BigInt(data[offset + 6]);
  const b7 = BigInt(data[offset + 7]);
  return (
    b0 |
    (b1 << 8n) |
    (b2 << 16n) |
    (b3 << 24n) |
    (b4 << 32n) |
    (b5 << 40n) |
    (b6 << 48n) |
    (b7 << 56n)
  );
}

function readUint32LE(data: Uint8Array, offset: number): bigint {
  const b0 = BigInt(data[offset]);
  const b1 = BigInt(data[offset + 1]);
  const b2 = BigInt(data[offset + 2]);
  const b3 = BigInt(data[offset + 3]);
  return b0 | (b1 << 8n) | (b2 << 16n) | (b3 << 24n);
}

/**
 * Standard 64-bit xxHash (XXH64) implementation with optional seed.
 */
export function xxhash64(data: Uint8Array, seed: bigint = 0n): bigint {
  const length = data.length;
  let idx = 0;
  let h64: bigint;

  if (length >= 32) {
    let v1 = (seed + PRIME64_1 + PRIME64_2) & MASK64;
    let v2 = (seed + PRIME64_2) & MASK64;
    let v3 = seed & MASK64;
    let v4 = (seed - PRIME64_1) & MASK64;

    const limit = length - 32;
    while (idx <= limit) {
      const p1 = readUint64LE(data, idx);
      const p2 = readUint64LE(data, idx + 8);
      const p3 = readUint64LE(data, idx + 16);
      const p4 = readUint64LE(data, idx + 24);

      v1 = round64(v1, p1);
      v2 = round64(v2, p2);
      v3 = round64(v3, p3);
      v4 = round64(v4, p4);
      idx += 32;
    }

    h64 = (rol64(v1, 1n) + rol64(v2, 7n) + rol64(v3, 12n) + rol64(v4, 18n)) & MASK64;
    h64 = mergeRound64(h64, v1);
    h64 = mergeRound64(h64, v2);
    h64 = mergeRound64(h64, v3);
    h64 = mergeRound64(h64, v4);
  } else {
    h64 = (seed + PRIME64_5) & MASK64;
  }

  h64 = (h64 + BigInt(length)) & MASK64;

  while (idx + 8 <= length) {
    let k1 = readUint64LE(data, idx);
    k1 = round64(0n, k1);
    h64 = (h64 ^ k1) & MASK64;
    h64 = (rol64(h64, 27n) * PRIME64_1 + PRIME64_4) & MASK64;
    idx += 8;
  }

  if (idx + 4 <= length) {
    const k1 = readUint32LE(data, idx);
    h64 = (h64 ^ ((k1 * PRIME64_1) & MASK64)) & MASK64;
    h64 = (rol64(h64, 23n) * PRIME64_2 + PRIME64_3) & MASK64;
    idx += 4;
  }

  while (idx < length) {
    const k1 = BigInt(data[idx]);
    h64 = (h64 ^ ((k1 * PRIME64_5) & MASK64)) & MASK64;
    h64 = (rol64(h64, 11n) * PRIME64_1) & MASK64;
    idx += 1;
  }

  h64 = (h64 ^ (h64 >> 33n)) & MASK64;
  h64 = (h64 * PRIME64_2) & MASK64;
  h64 = (h64 ^ (h64 >> 29n)) & MASK64;
  h64 = (h64 * PRIME64_3) & MASK64;
  h64 = (h64 ^ (h64 >> 32n)) & MASK64;

  return h64;
}

/**
 * Computes the 64-bit composite hash for `msgctxt + "\x00" + msgid`.
 */
export function hashKey(msgctxt: string, msgid: string, seed: bigint = 0n): bigint {
  const key = msgctxt + "\x00" + msgid;
  const bytes = textEncoder.encode(key);
  return xxhash64(bytes, seed);
}
