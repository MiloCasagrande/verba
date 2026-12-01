// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

import { VerbaRuntime, type VerbaArgs, type VerbaOptions } from "/runtime.js";

// Helper to convert Base64 string to ArrayBuffer
function base64ToArrayBuffer(base64: string): ArrayBuffer {
  const binaryString = atob(base64.trim());
  const len = binaryString.length;
  const bytes = new Uint8Array(len);
  for (let i = 0; i < len; i++) {
    bytes[i] = binaryString.charCodeAt(i);
  }
  return bytes.buffer;
}

// 1. Locate embedded catalog script tag
const catalogEl = document.getElementById("verba-catalog");
if (!catalogEl || !catalogEl.textContent) {
  throw new Error("Missing #verba-catalog embedded binary");
}

const locale: string = catalogEl.getAttribute("data-locale") || "en_US";
const buffer: ArrayBuffer = base64ToArrayBuffer(catalogEl.textContent);

// 2. Initialize typed Verba runtime
const verba: VerbaRuntime = new VerbaRuntime(buffer, locale);

// State for interactive demo
let itemCount: number = 5;
let userName: string = "Alice";

// 3. Verify zero-flicker hydration parity
const greetingEl = document.getElementById("greeting");
const welcomeEl = document.getElementById("welcome");
const cartEl = document.getElementById("cart");
const statusEl = document.getElementById("hydration-status");

const ssrGreeting: string = greetingEl ? greetingEl.textContent?.trim() || "" : "";
const ssrWelcome: string = welcomeEl ? welcomeEl.textContent?.trim() || "" : "";
const ssrCart: string = cartEl ? cartEl.textContent?.trim() || "" : "";

const clientGreeting: string = verba.t("hello_world");
const clientWelcome: string = verba.t("welcome_user", { name: userName } as VerbaArgs);
const clientCart: string = verba.t(
  "items_count",
  { count: itemCount } as VerbaArgs,
  { context: "cart" } as VerbaOptions
);

const isIsomorphic: boolean =
  ssrGreeting === clientGreeting &&
  ssrWelcome === clientWelcome &&
  ssrCart === clientCart;

if (statusEl) {
  if (isIsomorphic) {
    statusEl.textContent = "✔ Zero-flicker SSR hydration verified: Go SSR === Client JS";
    statusEl.style.color = "#059669";
  } else {
    statusEl.textContent = "✖ Hydration mismatch detected!";
    statusEl.style.color = "#dc2626";
  }
}

// 4. Interactive event handlers
const btnAdd = document.getElementById("btn-add");
if (btnAdd && cartEl) {
  btnAdd.addEventListener("click", () => {
    itemCount += 1;
    cartEl.textContent = verba.t(
      "items_count",
      { count: itemCount } as VerbaArgs,
      { context: "cart" } as VerbaOptions
    );
  });
}

const btnSwitch = document.getElementById("btn-switch");
if (btnSwitch && welcomeEl) {
  btnSwitch.addEventListener("click", () => {
    userName = userName === "Alice" ? "Bob" : "Alice";
    welcomeEl.textContent = verba.t(
      "welcome_user",
      { name: userName } as VerbaArgs
    );
  });
}
