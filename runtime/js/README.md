# Verba JavaScript & TypeScript Runtime (`runtime/js`)

## Overview

`runtime/js` (`@verba/runtime`) provides an ultra-lightweight (<5KB gzipped), zero-parser JavaScript and TypeScript runtime reader for Verba `sMO` binaries. It executes in Browser, Node.js, Deno, and Edge Worker environments with zero ICU database overhead and zero runtime parsing of MessageFormat 2 strings.

## Interface

- `class VerbaRuntime`: Primary translation engine loaded with an `ArrayBuffer` catalog (`verba.t(id, args, options)`).
- `class Catalog`: Hardware-aligned binary reader exposing `lookup(context, msgid)` and `resolve(...)`.
- `react.ts`: React integration components and hooks (`VerbaProvider`, `useVerba`, `<T />`).
- `dom.ts`: Web Components integration (`<verba-text>`, `registerVerbaElement`, `setDefaultCatalog`).
- `xxhash.ts`: Bit-for-bit `xxhash64` and `hashKey` implementation for 64-bit BigInt hash matching.
- `cldr.ts`: Embedded CLDR modulo evaluation (`evaluateCategory`, `matchInstruction`).

## Invariants

- **Strict 8-Byte Alignment**: Uses `BigUint64Array` and `DataView` over strictly 8-byte aligned offsets (`offset % 8 === 0`).
- **Zero-Parser**: Never imports or parses MF2 ASTs or Unicode CLDR tables at runtime.
- **BiDi Isolation**: Injects First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`) around dynamic parameters in RTL locales.
- **Isomorphism**: Bit-for-bit resolution equivalence across Browser, Node.js, and server-side Go/Python engines.
- **Size Gate**: Minified and gzipped bundle size remains under 5KB.

## Side Effects

- None for core resolution (pure in-memory array buffer lookups and string formatting).
- `dom.ts` registers a custom HTML element `<verba-text>` with `customElements.define` when activated.

## Verification

- Run: `npm test --prefix runtime/js`
- Run: `npm run build --prefix runtime/js`

---

## Features

- **Tiny Footprint**: Less than **5KB** minified and gzipped.
- **Zero-Parser**: Never parses MessageFormat 2 strings or queries Unicode CLDR databases at runtime.
- **Pure JavaScript & TypeScript**: Native ES Modules, CommonJS, and bundled TypeScript type declarations.
- **Hardware-Aligned**: Uses `BigUint64Array` and `DataView` over strictly 8-byte aligned binary buffers.
- **Bidirectional Text (BiDi) Isolation**: Automatically isolates dynamic parameters with Unicode FSI (`\u2068`) and PDI (`\u2069`) in RTL locales.
- **Isomorphic**: Runs identically in Browser, Node.js, Cloudflare Workers, and Deno.

---

## Installation

```bash
npm install @verba/runtime
```

---

## Usage

### 1. Pure JavaScript (Node.js ES Modules)

```javascript
import { VerbaRuntime } from "@verba/runtime";
import * as fs from "node:fs";

// Load compiled sMO binary into ArrayBuffer
const buffer = fs.readFileSync("./locales/it.smo").buffer;

// Initialize runtime with target locale
const verba = new VerbaRuntime(buffer, "it");

// Static message
console.log(verba.t("hello_world"));
// -> "Ciao, Mondo!"

// Parameterized message
console.log(verba.t("welcome_user", { name: "Alice" }));
// -> "Bentornata, Alice!"

// Dynamic selector with context
console.log(verba.t("items_count", { count: 3 }, { context: "cart" }));
// -> "Hai 3 articoli nel tuo carrello."
```

### 2. Pure JavaScript (Node.js CommonJS)

```javascript
const { VerbaRuntime } = require("@verba/runtime");
const fs = require("node:fs");

const buffer = fs.readFileSync("./locales/it.smo").buffer;
const verba = new VerbaRuntime(buffer, "it");

console.log(verba.t("hello_world"));
console.log(verba.t("welcome_user", { name: "Alice" }));
```

### 3. Pure JavaScript (Vanilla Browser)

```html
<!DOCTYPE html>
<html>
  <head>
    <meta charset="utf-8" />
    <title>Verba Browser Demo</title>
  </head>
  <body>
    <h1 id="greeting">Loading...</h1>

    <script type="module">
      import { VerbaRuntime } from "./dist/index.js";

      // Fetch the binary buffer
      const res = await fetch("/locales/it.smo");
      const buffer = await res.arrayBuffer();

      // Initialize runtime
      const verba = new VerbaRuntime(buffer, "it");

      // Resolve translated text
      document.getElementById("greeting").textContent = verba.t(
        "welcome_user",
        {
          name: "Alice",
        },
      );
    </script>
  </body>
</html>
```

### 4. TypeScript (Typed API)

```typescript
import {
  VerbaRuntime,
  type VerbaArgs,
  type VerbaOptions,
} from "@verba/runtime";
import * as fs from "node:fs";

const buffer: ArrayBuffer = fs.readFileSync("./locales/it.smo").buffer;
const verba: VerbaRuntime = new VerbaRuntime(buffer, "it");

const args: VerbaArgs = { count: 5 };
const options: VerbaOptions = { context: "cart" };

const msg: string = verba.t("items_count", args, options);
console.log(msg);
```

---

## Multi-Catalog Management

When your app supports multiple locales simultaneously, manage them with `VerbaRuntime`:

```javascript
import { VerbaRuntime } from "@verba/runtime";
import * as fs from "node:fs";

const v = new VerbaRuntime();

// Load compiled catalogs into runtime
v.loadBytes(fs.readFileSync("./locales/en.smo"));
v.loadBytes(fs.readFileSync("./locales/it.smo"));

// Switch active locale dynamically
v.setLocale("it");
console.log(v.t("hello_world")); // "Ciao, Mondo!"

v.setLocale("en");
console.log(v.t("hello_world")); // "Hello, World!"
```
