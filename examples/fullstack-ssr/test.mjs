// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import { execFileSync, spawn } from "node:child_process";
import * as fs from "node:fs";
import * as http from "node:http";
import * as os from "node:os";
import * as path from "node:path";
import { fileURLToPath } from "node:url";
import { VerbaRuntime } from "../../runtime/js/dist/index.js";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const serverFile = path.join(__dirname, "server.go");

console.log("=== Running Verba Zero-Flicker SSR Parity Test ===");

// 1. Spawn the Go SSR server on an ephemeral port
const port = 8912;

// Build first, so compile time does not count against the startup timeout, and
// run the binary directly, so stopping it does not orphan a `go run` child.
const buildDir = fs.mkdtempSync(path.join(os.tmpdir(), "verba-ssr-"));
const serverBin = path.join(buildDir, "server");
execFileSync("go", ["build", "-o", serverBin, serverFile], {
  cwd: __dirname,
  stdio: "inherit",
});

const serverProcess = spawn(serverBin, [], {
  cwd: __dirname,
  env: { ...process.env, PORT: String(port) },
  stdio: ["ignore", "pipe", "pipe"],
});

let serverStderr = "";
serverProcess.stderr.on("data", (chunk) => {
  serverStderr += chunk.toString();
});

function cleanup() {
  if (serverProcess && !serverProcess.killed) {
    serverProcess.kill("SIGTERM");
  }
  fs.rmSync(buildDir, { recursive: true, force: true });
}
process.on("exit", cleanup);
process.on("SIGINT", () => { cleanup(); process.exit(1); });
process.on("SIGTERM", () => { cleanup(); process.exit(1); });

// Wait for server to start
async function waitForServer(retries = 30) {
  for (let i = 0; i < retries; i++) {
    try {
      await new Promise((resolve, reject) => {
        const req = http.get(`http://127.0.0.1:${port}/healthz`, (res) => {
          if (res.statusCode === 200) resolve();
          else reject(new Error(`Status ${res.statusCode}`));
        });
        req.on("error", reject);
        req.setTimeout(500, () => req.destroy());
      });
      return;
    } catch {
      await new Promise((r) => setTimeout(r, 100));
    }
  }
  throw new Error(`Server failed to start on port ${port}. Stderr: ${serverStderr}`);
}

try {
  await waitForServer();

  // 2. Fetch the SSR rendered page
  const html = await new Promise((resolve, reject) => {
    http.get(`http://127.0.0.1:${port}/`, (res) => {
      let data = "";
      res.on("data", (chunk) => { data += chunk; });
      res.on("end", () => resolve(data));
    }).on("error", reject);
  });

  // 3. Extract SSR rendered text elements
  const greetingMatch = html.match(/id="greeting"[^>]*>([^<]+)<\//);
  const welcomeMatch = html.match(/id="welcome"[^>]*>([^<]+)<\//);
  const cartMatch = html.match(/id="cart"[^>]*>([^<]+)<\//);
  const catalogMatch = html.match(/id="verba-catalog"[^>]*>([^<]+)<\//);

  if (!greetingMatch || !welcomeMatch || !cartMatch || !catalogMatch) {
    throw new Error("Missing required SSR elements in rendered HTML");
  }

  const ssrGreeting = greetingMatch[1].trim();
  const ssrWelcome = welcomeMatch[1].trim();
  const ssrCart = cartMatch[1].trim();
  const catalogB64 = catalogMatch[1].trim();

  // 4. Client hydration using @verba/runtime
  const binaryData = Buffer.from(catalogB64, "base64");
  const buffer = binaryData.buffer.slice(
    binaryData.byteOffset,
    binaryData.byteOffset + binaryData.byteLength
  );

  const verba = new VerbaRuntime(buffer, "en_US");

  // Client-side resolution with exact same parameters
  const clientGreeting = verba.t("hello_world");
  const clientWelcome = verba.t("welcome_user", { name: "Alice" });
  const clientCart = verba.t("items_count", { count: 5 }, { context: "cart" });

  console.log(`[SSR Greeting]    ${ssrGreeting}`);
  console.log(`[Client Greeting] ${clientGreeting}`);
  if (ssrGreeting !== clientGreeting) {
    throw new Error(`Greeting mismatch: SSR="${ssrGreeting}" vs Client="${clientGreeting}"`);
  }

  console.log(`[SSR Welcome]     ${ssrWelcome}`);
  console.log(`[Client Welcome]  ${clientWelcome}`);
  if (ssrWelcome !== clientWelcome) {
    throw new Error(`Welcome mismatch: SSR="${ssrWelcome}" vs Client="${clientWelcome}"`);
  }

  console.log(`[SSR Cart]        ${ssrCart}`);
  console.log(`[Client Cart]     ${clientCart}`);
  if (ssrCart !== clientCart) {
    throw new Error(`Cart mismatch: SSR="${ssrCart}" vs Client="${clientCart}"`);
  }

  console.log("=== [PASS] 100% Zero-Flicker Isomorphic SSR Hydration Verified ===");
  cleanup();
  process.exit(0);
} catch (err) {
  console.error("Test failed:", err.message);
  cleanup();
  process.exit(1);
}
