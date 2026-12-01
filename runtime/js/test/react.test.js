// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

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

// ponytail: lightweight recursive React element evaluator avoids pulling in react-dom or testing-library
// Source: https://react.dev/reference/react/createContext
// Source: https://react.dev/reference/react/useContext
// Source: https://react.dev/reference/react/createElement
// Source: https://nodejs.org/api/test.html
function renderToString(el) {
  if (el == null || typeof el === "boolean") return "";
  if (typeof el === "string" || typeof el === "number") return String(el);
  if (Array.isArray(el)) return el.map(renderToString).join("");

  const internals =
    React.__CLIENT_INTERNALS_DO_NOT_USE_OR_WARN_USERS_THEY_CANNOT_UPGRADE ??
    React.__SECRET_INTERNALS_DO_NOT_USE_OR_YOU_WILL_BE_FIRED;
  const isReact19 = internals != null && "H" in internals;
  const prevDispatcher = isReact19
    ? internals.H
    : internals?.ReactCurrentDispatcher?.current;

  const mockDispatcher = {
    useMemo: (fn) => fn(),
    useContext: (ctx) => {
      const targetCtx = ctx?._context ?? ctx;
      return targetCtx?._currentValue;
    },
  };
  if (isReact19) {
    internals.H = mockDispatcher;
  } else if (internals?.ReactCurrentDispatcher) {
    internals.ReactCurrentDispatcher.current = mockDispatcher;
  }

  try {
    if (typeof el.type === "function") {
      return renderToString(el.type(el.props));
    }
    const contextObj =
      el.type && typeof el.type === "object"
        ? (el.type._context ?? el.type)
        : null;
    if (contextObj && "_currentValue" in contextObj) {
      const prev = contextObj._currentValue;
      contextObj._currentValue = el.props.value;
      try {
        return renderToString(el.props.children);
      } finally {
        contextObj._currentValue = prev;
      }
    }
    return renderToString(el.props?.children);
  } finally {
    if (isReact19) {
      internals.H = prevDispatcher;
    } else if (internals?.ReactCurrentDispatcher) {
      internals.ReactCurrentDispatcher.current = prevDispatcher;
    }
  }
}

test("React VerbaProvider and useVerba hook (Pure JavaScript)", () => {
  let hookOutput = null;

  function TestConsumer() {
    hookOutput = useVerba();
    return hookOutput.t("hello_world");
  }

  const element = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(TestConsumer, null)
  );

  const rendered = renderToString(element);
  assert.strictEqual(rendered, "Hello, World!");
  assert.ok(hookOutput, "useVerba() hook executed inside VerbaProvider");
  assert.strictEqual(hookOutput.locale, "en_US");
});

test("React <T /> declarative component rendering (Pure JavaScript)", () => {
  const staticEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "hello_world" })
  );
  assert.strictEqual(renderToString(staticEl), "Hello, World!");

  const paramEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "welcome_user", name: "Alice" })
  );
  assert.strictEqual(renderToString(paramEl), "Welcome back, Alice!");

  const singularEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "items_count", context: "cart", count: 1 })
  );
  assert.strictEqual(
    renderToString(singularEl),
    "You have 1 item in your cart."
  );

  const pluralEl = React.createElement(
    VerbaProvider,
    { catalog },
    React.createElement(T, { id: "items_count", context: "cart", count: 5 })
  );
  assert.strictEqual(
    renderToString(pluralEl),
    "You have 5 items in your cart."
  );

  const fallbackEl = React.createElement(T, {
    id: "missing_key",
    fallback: "Default text",
  });
  assert.strictEqual(renderToString(fallbackEl), "Default text");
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
