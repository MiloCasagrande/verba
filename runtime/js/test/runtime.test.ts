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
  new DataView(badVer).setUint16(4, 2, true);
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

test("CLDR evaluator logic against embedded bytecode", () => {
  // English rules:
  // inst 0: i == 1 (mod 0, min 1, max 1)
  // inst 1: v == 0 (mod 0, min 0, max 0)
  const bytecode = new Uint8Array([
    0x01, 1, 0, 0, 1, 0, 1, 0,
    0x01, 2, 0, 0, 0, 0, 0, 0,
  ]);

  assert.strictEqual(evaluateCategory("en_US", bytecode, 1), Category.One);
  assert.strictEqual(evaluateCategory("en_US", bytecode, 0), Category.Other);
  assert.strictEqual(evaluateCategory("en_US", bytecode, 2), Category.Other);
  assert.strictEqual(evaluateCategory("en_US", bytecode, 1.0), Category.One);

  // Polish
  assert.strictEqual(evaluateCategory("pl", bytecode, 1), Category.One);
  assert.strictEqual(evaluateCategory("pl", bytecode, 2), Category.Few);
  assert.strictEqual(evaluateCategory("pl", bytecode, 5), Category.Many);

  // Arabic
  assert.strictEqual(evaluateCategory("ar", bytecode, 0), Category.Zero);
  assert.strictEqual(evaluateCategory("ar", bytecode, 1), Category.One);
  assert.strictEqual(evaluateCategory("ar", bytecode, 2), Category.Two);
  assert.strictEqual(evaluateCategory("ar", bytecode, 5), Category.Few);
  assert.strictEqual(evaluateCategory("ar", bytecode, 15), Category.Many);
  assert.strictEqual(evaluateCategory("ar", bytecode, 100), Category.Other);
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
  const isolated = bidiCatalog.interpolateVariant(144, { name: "Bob" }, true);
  assert.strictEqual(isolated, "Welcome back, \u2068Bob\u2069!");
});

test("Cyclic fallback_idx terminates and VerbaRuntime routes across catalogs", () => {
  const validBuffer = loadFixtureBuffer();
  const cyclicBuffer = validBuffer.slice(0);
  // Mutate fallback_idx of locale 0 (bytes 56..58) from 0xFFFF to 0x0000
  new DataView(cyclicBuffer).setUint16(56, 0x0000, true);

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
  new Uint8Array(bidiAb, 48, 8).set([0x61, 0x72, 0, 0, 0, 0, 0, 0]); // "ar"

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

