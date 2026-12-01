// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

import {
  Catalog,
  VerbaRuntime,
  VerbaError,
  evaluateCategory,
  Category,
  xxhash64,
  hashKey,
} from "../dist/index.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const smoPath = path.resolve(__dirname, "../../../testdata/fixtures/minimal.smo");
const jsonPath = path.resolve(__dirname, "../../../testdata/fixtures/minimal.json");

function loadFixtureBuffer(): ArrayBuffer {
  const buf = fs.readFileSync(smoPath);
  return buf.buffer.slice(buf.byteOffset, buf.byteOffset + buf.byteLength);
}

test("Golden minimal.smo fixture matches minimal.json assertions", () => {
  const buffer = loadFixtureBuffer();
  const rawJson = fs.readFileSync(jsonPath, "utf-8");
  const fixtureDef = JSON.parse(rawJson);

  const verba = new VerbaRuntime(buffer);
  const catalog = Catalog.fromBytes(buffer);

  // 1. Static: hello_world
  assert.strictEqual(verba.t("hello_world"), "Hello, World!");
  assert.strictEqual(catalog.t("hello_world"), "Hello, World!");

  // 2. Parameterized: welcome_user
  assert.strictEqual(
    verba.t("welcome_user", { name: "Alice" }),
    "Welcome back, Alice!"
  );
  assert.strictEqual(
    catalog.t("welcome_user", { name: "Alice" }),
    "Welcome back, Alice!"
  );

  // 3. Dynamic singular: items_count (count: 1) with context "cart"
  assert.strictEqual(
    verba.t("items_count", { count: 1 }, { context: "cart" }),
    "You have 1 item in your cart."
  );
  assert.strictEqual(
    catalog.t("items_count", { count: 1 }, { context: "cart" }),
    "You have 1 item in your cart."
  );

  // 4. Dynamic plural: items_count (count: 5) with context "cart"
  assert.strictEqual(
    verba.t("items_count", { count: 5 }, { context: "cart" }),
    "You have 5 items in your cart."
  );
  assert.strictEqual(
    catalog.t("items_count", { count: 5 }, { context: "cart" }),
    "You have 5 items in your cart."
  );

  // Loop through all test cases from minimal.json
  for (const tc of fixtureDef.cases) {
    const opts = tc.context ? { context: tc.context } : undefined;
    const actual = verba.t(tc.id, tc.args, opts);
    assert.strictEqual(
      actual,
      tc.expected,
      `Case ${tc.id} with args ${JSON.stringify(tc.args)} failed`
    );
  }
});

test("Fallback resolution", () => {
  const buffer = loadFixtureBuffer();
  const verba = new VerbaRuntime(buffer);

  // Missing id without fallback returns the id itself
  assert.strictEqual(verba.t("unknown_id"), "unknown_id");

  // Missing id with fallback returns the fallback string
  assert.strictEqual(
    verba.t("unknown_id", undefined, { fallback: "In-code fallback string" }),
    "In-code fallback string"
  );
  assert.strictEqual(
    verba.t("unknown_id", { fallback: "In-code fallback string" }),
    "In-code fallback string"
  );
});

test("Header validation and alignment enforcement", () => {
  const validBuffer = loadFixtureBuffer();

  // 1. Bad magic
  const badMagic = validBuffer.slice(0);
  new Uint8Array(badMagic).set([0x42, 0x41, 0x44, 0x4d], 0); // "BADM"
  assert.throws(
    () => new Catalog(badMagic),
    (err: any) => err instanceof VerbaError && err.message.includes("magic mismatch")
  );

  // 2. Unsupported version
  const badVer = validBuffer.slice(0);
  new DataView(badVer).setUint16(4, 1, true);
  assert.throws(
    () => new Catalog(badVer),
    (err: any) => err instanceof VerbaError && err.message.includes("unsupported sMO version")
  );

  // 3. Unaligned CLDR offset
  const unalignedCLDR = validBuffer.slice(0);
  new DataView(unalignedCLDR).setBigUint64(16, 33n, true);
  assert.throws(
    () => new Catalog(unalignedCLDR),
    (err: any) => err instanceof VerbaError && err.message.includes("alignment")
  );

  // 4. Unaligned Locale directory offset
  const unalignedLocDir = validBuffer.slice(0);
  new DataView(unalignedLocDir).setBigUint64(24, 49n, true);
  assert.throws(
    () => new Catalog(unalignedLocDir),
    (err: any) => err instanceof VerbaError && err.message.includes("alignment")
  );

  // 5. Short/truncated buffer
  assert.throws(
    () => new Catalog(new ArrayBuffer(16)),
    (err: any) => err instanceof VerbaError && err.message.includes("corrupted")
  );
});

/** Encodes one 16-byte plural bytecode instruction. */
function inst(op: number, arg: number, mod: number, min: number, max: number): number[] {
  const b = new Uint8Array(16);
  const v = new DataView(b.buffer);
  b[0] = op;
  b[1] = arg;
  v.setUint32(4, mod, true);
  v.setUint32(8, min, true);
  v.setUint32(12, max, true);
  return [...b];
}

test("CLDR evaluator logic against embedded bytecode", () => {
  const [CAT, OR, IN, NOT_IN, RANGE] = [1, 2, 3, 4, 5];
  const [N, I, V] = [0, 1, 2];
  // en: one: i = 1 and v = 0
  const en = new Uint8Array([...inst(CAT, 1, 0, 0, 0), ...inst(IN, I, 0, 1, 1), ...inst(IN, V, 0, 0, 0)]);
  assert.strictEqual(evaluateCategory(en, 1), Category.One);
  assert.strictEqual(evaluateCategory(en, 0), Category.Other);
  assert.strictEqual(evaluateCategory(en, "1.0"), Category.Other);
  assert.strictEqual(evaluateCategory(en, "abc"), Category.Other);

  // pl: one: i = 1 and v = 0; few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14;
  // many: v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 12..14
  const pl = new Uint8Array([
    ...inst(CAT, 1, 0, 0, 0), ...inst(IN, I, 0, 1, 1), ...inst(IN, V, 0, 0, 0),
    ...inst(CAT, 3, 0, 0, 0), ...inst(IN, V, 0, 0, 0), ...inst(IN, I, 10, 2, 4), ...inst(NOT_IN, I, 100, 12, 14),
    ...inst(CAT, 4, 0, 0, 0), ...inst(IN, V, 0, 0, 0), ...inst(IN, I, 10, 5, 9),
    ...inst(OR, 0, 0, 0, 0), ...inst(IN, V, 0, 0, 0), ...inst(IN, I, 100, 12, 14),
  ]);
  assert.strictEqual(evaluateCategory(pl, 1), Category.One);
  assert.strictEqual(evaluateCategory(pl, 22), Category.Few);
  assert.strictEqual(evaluateCategory(pl, 5), Category.Many);
  assert.strictEqual(evaluateCategory(pl, 12), Category.Many);
  assert.strictEqual(evaluateCategory(pl, "1.5"), Category.Other);

  // fr: one: i = 0,1 (two ranges in one relation); ar: few: n % 100 = 3..10
  const fr = new Uint8Array([...inst(CAT, 1, 0, 0, 0), ...inst(IN, I, 0, 0, 0), ...inst(RANGE, I, 0, 1, 1)]);
  assert.strictEqual(evaluateCategory(fr, 0), Category.One);
  assert.strictEqual(evaluateCategory(fr, 2), Category.Other);
  const ar = new Uint8Array([...inst(CAT, 3, 0, 0, 0), ...inst(IN, N, 100, 3, 10)]);
  assert.strictEqual(evaluateCategory(ar, 103), Category.Few);
  assert.strictEqual(evaluateCategory(ar, 3.5), Category.Other);
});

test("xxHash64 bit-for-bit parity with Go and Python", () => {
  // Test vectors from minimal.smo fixture
  const helloHash = hashKey("", "hello_world");
  const welcomeHash = hashKey("", "welcome_user");
  const itemsHash = hashKey("cart", "items_count");

  assert.strictEqual(helloHash, 0xfc8c54dfea0cfe49n);
  assert.strictEqual(welcomeHash, 0xb02ce3d0247271abn);
  assert.strictEqual(itemsHash, 0x56d06fa4421dbc71n);
});

test("BiDi parameter isolation in RTL or FlagBiDiAuto", () => {
  const validBuffer = loadFixtureBuffer();

  // 1. With FlagBiDiAuto set (bit 2 = 0x0004)
  const bidiBuffer = validBuffer.slice(0);
  const flags = new DataView(bidiBuffer).getUint16(6, true);
  new DataView(bidiBuffer).setUint16(6, flags | 0x0004, true);

  const bidiCatalog = new Catalog(bidiBuffer);
  const res = bidiCatalog.t("welcome_user", { name: "Alice" });
  assert.strictEqual(res, "Welcome back, \u2068Alice\u2069!");

  // 2. Direct interpolateVariant with isRTL = true
  const isolated = bidiCatalog.interpolateVariant(224, { name: "Bob" }, true);
  assert.strictEqual(isolated, "Welcome back, \u2068Bob\u2069!");
});

test("Cyclic fallback_idx terminates and VerbaRuntime routes across catalogs", () => {
  const validBuffer = loadFixtureBuffer();
  const cyclicBuffer = validBuffer.slice(0);
  // Mutate fallback_idx of locale 0 (bytes 48..50) from 0xFFFF to 0x0000
  new DataView(cyclicBuffer).setUint16(48, 0x0000, true);

  const cyclicCatalog = new Catalog(cyclicBuffer);
  assert.strictEqual(cyclicCatalog.t("missing_key"), "missing_key");

  // Multi-catalog VerbaRuntime routing (minimal.smo as en_US, bidi.smo as ar)
  const bidiBuf = fs.readFileSync(
    path.resolve(__dirname, "../../../testdata/fixtures/bidi.smo")
  );
  const bidiAb = bidiBuf.buffer.slice(
    bidiBuf.byteOffset,
    bidiBuf.byteOffset + bidiBuf.byteLength
  );
  new Uint8Array(bidiAb, 32, 16).fill(0).set([0x61, 0x72]); // "ar"

  const rt = new VerbaRuntime(validBuffer);
  rt.loadBytes(bidiAb);

  assert.strictEqual(
    rt.t("welcome_user", { name: "Alice" }),
    "Welcome back, Alice!"
  );
  assert.strictEqual(
    rt.t("welcome_user", { name: "Alice" }, { locale: "ar" }),
    "Welcome back, \u2068Alice\u2069!"
  );
});

