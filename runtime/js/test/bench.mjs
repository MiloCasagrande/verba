#!/usr/bin/env node
// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

/**
 * Benchmark harness for JavaScript/TypeScript Verba runtime.
 */

import fs from "node:fs";
import path from "node:path";
import { performance } from "node:perf_hooks";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const { Catalog } = await import(path.resolve(__dirname, "../dist/index.js"));

const smoPath = path.resolve(__dirname, "../../../testdata/fixtures/minimal.smo");
const fileBuf = fs.readFileSync(smoPath);
const arrayBuffer = fileBuf.buffer.slice(
  fileBuf.byteOffset,
  fileBuf.byteOffset + fileBuf.byteLength
);

const cat = Catalog.fromBytes(arrayBuffer);

// Warm-up
for (let i = 0; i < 10000; i++) {
  cat.lookup("", "hello_world");
}

const iterations = 5000000;
const start = performance.now();
for (let i = 0; i < iterations; i++) {
  const s = cat.lookup("", "hello_world");
  if (!s) throw new Error("not found");
}
const elapsedMs = performance.now() - start;
const nsPerOp = (elapsedMs * 1e6) / iterations;
const mops = iterations / (elapsedMs / 1000) / 1e6;

console.log("JavaScript / TypeScript Zero-Parser Runtime:");
console.log(`  BenchmarkStaticLookup: ${nsPerOp.toFixed(2)} ns/op (${mops.toFixed(2)} M ops/sec)`);

const dynIterations = 1000000;
const dynStart = performance.now();
for (let i = 0; i < dynIterations; i++) {
  const s = cat.t("items_count", { count: 5 }, { context: "cart" });
  if (!s) throw new Error("not found");
}
const dynElapsedMs = performance.now() - dynStart;
const dynNsPerOp = (dynElapsedMs * 1e6) / dynIterations;
const dynMops = dynIterations / (dynElapsedMs / 1000) / 1e6;

console.log(`  BenchmarkDynamicResolve: ${dynNsPerOp.toFixed(2)} ns/op (${dynMops.toFixed(2)} M ops/sec)`);
