#!/usr/bin/env node
// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

/**
 * CLI test runner for JavaScript/Node.js Verba runtime.
 */

import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const { Catalog } = await import(path.resolve(__dirname, "../dist/index.js"));

function main() {
  const args = process.argv.slice(2);
  if (args.length < 2) {
    console.error("Usage: runner.mjs <smo_file> <cases_json>");
    process.exit(1);
  }

  const [smoPath, casesArg] = args;
  const fileBuf = fs.readFileSync(path.resolve(process.cwd(), smoPath));
  const arrayBuffer = fileBuf.buffer.slice(
    fileBuf.byteOffset,
    fileBuf.byteOffset + fileBuf.byteLength
  );

  let cases;
  if (fs.existsSync(path.resolve(process.cwd(), casesArg))) {
    cases = JSON.parse(fs.readFileSync(path.resolve(process.cwd(), casesArg), "utf-8"));
  } else {
    cases = JSON.parse(casesArg);
  }

  const cat = Catalog.fromBytes(arrayBuffer);
  const results = [];

  for (const c of cases) {
    const msgid = c.id;
    const ctx = c.context || undefined;
    const msgArgs = c.args || undefined;
    const res = cat.t(msgid, msgArgs, ctx ? { context: ctx } : undefined);
    results.push(res);
  }

  console.log(JSON.stringify(results));
}

main();
