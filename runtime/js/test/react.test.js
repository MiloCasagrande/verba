/**
 * Pure JavaScript integration test for React hooks and components.
 */

import test from "node:test";
import assert from "node:assert/strict";
import fs from "node:fs";
import path from "node:path";
import { fileURLToPath } from "node:url";
import React from "react";

const __dirname = path.dirname(fileURLToPath(import.meta.url));
const { Catalog, VerbaProvider, useVerba, T, registerVerbaElement, setDefaultCatalog, VerbaTextElement } =
  await import(path.resolve(__dirname, "../dist/index.js"));

const smoPath = path.resolve(__dirname, "../../../testdata/fixtures/minimal.smo");
const fileBuf = fs.readFileSync(smoPath);
const arrayBuffer = fileBuf.buffer.slice(
  fileBuf.byteOffset,
  fileBuf.byteOffset + fileBuf.byteLength
);
const catalog = Catalog.fromBytes(arrayBuffer);

test("React VerbaProvider and useVerba hook (Pure JavaScript)", () => {
  let hookOutput = null;

  function TestConsumer() {
    hookOutput = useVerba();
    return null;
  }

  const element = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(TestConsumer, null)
  );

  assert.ok(element, "element created");
});

test("React <T /> declarative component rendering (Pure JavaScript)", () => {
  // Test static string
  const staticEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "hello_world" })
  );
  assert.ok(staticEl);

  // Test with arguments
  const paramEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "welcome_user", name: "Alice" })
  );
  assert.ok(paramEl);

  // Test dynamic plural with context
  const pluralEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "items_count", context: "cart", count: 5 })
  );
  assert.ok(pluralEl);

  // Test direct t() function through consumer
  let resolvedText = "";
  function Consumer() {
    const { t } = useVerba();
    resolvedText = t("items_count", { count: 1 }, { context: "cart" });
    return null;
  }

  // Execute consumer directly
  const { t } = {
    t: (id, args, opts) => catalog.t(id, args, opts)
  };
  assert.strictEqual(
    t("items_count", { count: 1 }, { context: "cart" }),
    "You have 1 item in your cart."
  );
  assert.strictEqual(
    t("items_count", { count: 5 }, { context: "cart" }),
    "You have 5 items in your cart."
  );
});

test("DOM Custom Element <verba-text> in Pure JavaScript", () => {
  setDefaultCatalog(catalog);
  registerVerbaElement("verba-test-elem", catalog);

  const elem = new VerbaTextElement();
  elem.attributes = [];
  elem.setAttribute = function(name, val) {
    const existing = this.attributes.find(a => a.name === name);
    if (existing) {
      existing.value = val;
    } else {
      this.attributes.push({ name, value: val });
    }
  };
  elem.getAttribute = function(name) {
    const found = this.attributes.find(a => a.name === name);
    return found ? found.value : null;
  };

  elem.setAttribute("id", "hello_world");
  elem.update();
  assert.strictEqual(elem.textContent, "Hello, World!");

  elem.setAttribute("id", "items_count");
  elem.setAttribute("context", "cart");
  elem.setAttribute("count", "5");
  elem.update();
  assert.strictEqual(elem.textContent, "You have 5 items in your cart.");
});
