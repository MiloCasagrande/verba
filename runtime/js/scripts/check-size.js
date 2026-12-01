// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import fs from "node:fs";
import path from "node:path";
import zlib from "node:zlib";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const bundlePath = path.resolve(__dirname, "../dist/index.min.js");

if (!fs.existsSync(bundlePath)) {
  console.error(`Bundle not found at ${bundlePath}`);
  process.exit(1);
}

const content = fs.readFileSync(bundlePath);
const gzipped = zlib.gzipSync(content);
const limit = 5120; // 5KB

console.log(`Minified bundle size: ${content.length} bytes`);
console.log(`Gzipped bundle size:  ${gzipped.length} bytes (Limit: ${limit} bytes)`);

if (gzipped.length > limit) {
  console.error(`[FAIL] Bundle exceeds 5KB limit (${gzipped.length} > ${limit})`);
  process.exit(1);
} else {
  console.log(`[PASS] Bundle is strictly < 5KB (${gzipped.length} <= ${limit})`);
}
