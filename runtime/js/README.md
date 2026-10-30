# @verba/runtime

> **Ultra-lightweight (<5KB), zero-parser JavaScript and TypeScript runtime for Verba.**

`@verba/runtime` resolves translations from pre-compiled `sMO` binaries Ahead-of-Time with zero runtime parser overhead, zero hydration flicker, and no ICU database dependencies.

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

When your app supports multiple locales simultaneously, manage them with `Verba`:

```javascript
import { Verba } from "@verba/runtime";
import * as fs from "node:fs";

const v = new Verba("en");

// Add compiled catalogs
v.addCatalog(fs.readFileSync("./locales/en.smo").buffer);
v.addCatalog(fs.readFileSync("./locales/it.smo").buffer);

// Switch active locale dynamically
v.setLocale("it");
console.log(v.t("hello_world")); // "Ciao, Mondo!"

v.setLocale("en");
console.log(v.t("hello_world")); // "Hello, World!"
```

---

## Verification & Testing

```bash
# Run test suite
npm test

# Build and verify bundle size gate (<5KB gzipped)
npm run build
```
