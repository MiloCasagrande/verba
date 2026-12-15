# Getting Started with Verba

> **A language layer for your software. Words, everywhere.**

This guide walks you through building the `verba` CLI, annotating source code for translation, managing `.po` translation catalogs, and compiling production-ready, 8-byte aligned `sMO` binaries.

---

## 1. Building the `verba` CLI

Verba is implemented in Go with zero external runtime dependencies. To build the CLI from source:

```bash
# Clone and build the binary
go build -o bin/verba ./cmd/verba

# Verify installation
./bin/verba --version
# Outputs: verba version 0.1.0-dev

# View available commands
./bin/verba --help
```

You can optionally install it into your `GOBIN` or `PATH`:

```bash
go install ./cmd/verba
```

---

## 2. Configuring Your Project (`verba.config.json`)

Verba operates with zero configuration by default (scanning standard source extensions and placing translations in `./locales`). To customize project boundaries, supported locales, or custom extraction markers, create `verba.config.json` at your repository root:

```json
{
  "sourceLocale": "en",
  "targetLocales": ["it", "fr", "de", "es"],
  "localesDir": "locales",
  "mode": "dual",
  "markers": ["t", "translate", "msg", "verba.T"],
  "include": [
    "**/*.go",
    "**/*.ts",
    "**/*.tsx",
    "**/*.js",
    "**/*.jsx",
    "**/*.py"
  ],
  "ignore": [
    "node_modules/**",
    "vendor/**",
    "target/**",
    ".git/**",
    "dist/**",
    "build/**",
    "**/*_test.go",
    "**/*.test.ts"
  ]
}
```

### Configuration Options

| Option          | Type       | Default                   | Description                                                                   |
| :-------------- | :--------- | :------------------------ | :---------------------------------------------------------------------------- |
| `sourceLocale`  | `string`   | `"en"`                    | BCP 47 code of in-code natural strings (e.g. `"en"`, `"de_DE"`).              |
| `targetLocales` | `string[]` | `[]`                      | List of target locales managed by the project.                                |
| `localesDir`    | `string`   | `"locales"`               | Directory path where `.pot`, `.po`, and `.smo` files live.                    |
| `mode`          | `string`   | `"dual"`                  | Translation envelope mode: `"dual"` (Gettext Mode A + MF2 Mode B) or `"mf2"`. |
| `markers`       | `string[]` | `["t", "translate", ...]` | Function and method names that mark translatable strings.                     |
| `include`       | `string[]` | Glob patterns             | File patterns to scan for strings.                                            |
| `ignore`        | `string[]` | Glob patterns             | Directory and file patterns ignored during extraction.                        |

Markers are strings, or objects with a `name` key (`{ "name": "t" }`). Keys also accept snake_case (`source_locale`, `locales_dir`, `include_patterns`, `exclude_patterns`).

Settings resolve as CLI flags, then environment variables, then `verba.config.json`, then defaults:

| Setting       | Flag              | Environment           |
| :------------ | :---------------- | :-------------------- |
| Config file   | `--config`, `-c`  | -                     |
| Locales dir   | `--locales-dir`   | `VERBA_LOCALES_DIR`   |
| Source locale | `--source-locale` | `VERBA_SOURCE_LOCALE` |

`--config` makes the config file's directory the project root. Locale arguments such as `fr`, `pt_BR` or `sr@latin` must not contain path separators, and the locales directory must stay inside the project root. Verba refuses to follow symlinked `.po` files and locale directories.

---

## 3. Annotating Source Code

Verba extracts natural in-code strings across Go, TypeScript/JavaScript, and Python.

### 3.1 Basic Messages

Use any configured marker function (such as `t()`):

```go
// Go
msg := t("Welcome to our service!")
```

```javascript
// Pure JavaScript
const greeting = t("Welcome to our service!");
```

```typescript
// TypeScript
const greeting: string = t("Welcome to our service!");
```

```python
# Python
greeting = t("Welcome to our service!")
```

### 3.2 Disambiguation Context (`msgctxt`)

When the same source string has different meanings in different parts of your UI, pass context as a second argument or within an options object:

```go
// Go: context as second parameter
saveBtn := t("Save", "button_action")
fileSave := t("Save", "file_menu")
```

```typescript
// TypeScript: context string or object options
const btn = t("Save", "button_action");
const menu = t("Save", { context: "file_menu" });
```

```python
# Python: positional or keyword context
btn = t("Save", "button_action")
menu = t("Save", context="file_menu")
```

### 3.3 Translator Comments (`#.`)

Provide explanatory notes to translators by placing a comment starting with `//.` or `///` immediately above the marker call:

```go
//. Header displayed on user checkout screen
title := t("Complete your purchase")
```

```typescript
//. Label displayed next to primary telephone input
const label = t("Mobile number");
```

```python
#. Explains the storage quota status
status = t("Storage capacity reached")
```

### 3.4 Declaring Variables & Latent Variables (`// verba:vars`)

When strings contain variables, or when using abstract message keys that require parameters not visible in the message ID, declare them inline or with the `// verba:vars` directive:

```typescript
// Inline parameters
const msg = t("Hello, {name}!");

// Latent variables for complex selector patterns
// verba:vars count, user
const cartStatus = t("cart_summary");
```

---

## 4. The Complete Localization Workflow

Verba provides an end-to-end command line lifecycle:

```text
 EXTRACT            INIT               TRANSLATE          CHECK              COMPILE
┌───────────┐      ┌───────────┐      ┌───────────┐      ┌───────────┐      ┌───────────┐
│ verba     │ ───► │ verba     │ ───► │ Human /   │ ───► │ verba     │ ───► │ verba     │
│ extract   │      │ init it   │      │ TMS Edit  │      │ check     │      │ compile   │
└───────────┘      └───────────┘      └───────────┘      └───────────┘      └───────────┘
 Discovers          Generates          Edits PO           Statically         Emits 8-byte
 in-code strings    target PO          translations       verifies           aligned .smo
 to .pot            catalog            (Mode A / B)       call contracts     binaries
```

### Step 4.1: Extract Strings (`verba extract`)

Scan the codebase and generate the master Portable Object Template (`locales/messages.pot`):

```bash
./bin/verba extract
```

Output:

```text
verba: extracted 42 messages across 12 files
verba: updated /path/to/project/locales/messages.pot
```

### Step 4.2: Initialize a New Locale (`verba init <locale>`)

Create a target `.po` catalog from the master template:

```bash
./bin/verba init it
```

This generates `locales/it.po` populated with entries and correct plural headers.

### Step 4.3: Translate Messages (Mode A & Mode B)

Translators edit `locales/it.po` in standard editors (Poedit, VS Code) or Translation Management Systems (Crowdin, Weblate).

#### Mode A: Standard Plurals

```po
msgid "You have one new notification."
msgid_plural "You have %d new notifications."
msgstr[0] "Hai una nuova notifica."
msgstr[1] "Hai %d nuove notifiche."
```

#### Mode B: Multidimensional Unicode MF2 Envelopes

For multidimensional selectors (gender, plural + context), translations use Unicode MessageFormat 2.0 syntax inside `msgstr` flagged with `#, mf2-format`:

```po
#, mf2-format
#. Notification count with user reference
msgid "notifications_summary"
msgstr ""
".match $count\n"
"one {{$user ha 1 notifica non letta.}}\n"
"*   {{$user ha {$count} notifiche non lette.}}"
```

> [!IMPORTANT]
> In accordance with [ADR-001](../decisions/0001-po-envelope-with-mf2-syntax.md), `msgstr[0]` is **never** emitted without `msgid_plural`. Simple strings use plain `msgstr`, and MF2 messages use `#, mf2-format`.

### Step 4.4: Static Contract Validation (`verba check`)

Before building or deploying, verify that all variables referenced in your `.po` files actually match source code call-sites and latent variable declarations:

```bash
./bin/verba check
```

- If a translation references an undefined variable (e.g. `{$username}` instead of `{$user}`), `verba check` reports an error with line numbers and exits with code 1.
- If a parameter is declared in code but unused in a translation, it reports a non-blocking warning.

### Step 4.5: Compile Optimized Binaries (`verba compile`)

Compile all `.po` files into binary `.smo` bundles:

```bash
./bin/verba compile
```

Output:

```text
verba: compiled 1 locales:
  - locales/it.smo (288 bytes)
```

The resulting `locales/*.smo` files are production-ready:

- **32-byte header** with `VERB` magic bytes.
- **Strict 8-byte alignment** for zero-copy memory mapping and `BigUint64Array` views.
- **Zero-allocation 64-bit xxHash lookups**.
- **Embedded CLDR modulo bytecode** (<128B) for deterministic plural evaluations.

### Step 4.6: Synchronize Ongoing Changes (`verba merge`)

When source code changes (new strings added, existing strings modified), update the catalogs without losing existing translations:

```bash
./bin/verba merge
```

- Adds new strings to all `.po` catalogs.
- Preserves all completed translations and headers.
- Marks deleted strings as obsolete (`#~`).

---

## 5. Consuming Translations at Runtime

Once `.smo` binaries are compiled, applications resolve translations using zero-parser native runtimes. All runtimes share the exact same 64-bit hashing, embedded CLDR modulo evaluation, and 3-tier fallback resolution.

### 5.1 Go Runtime (`runtime/go`)

The Go runtime provides zero heap allocations (`0 allocs/op`) on the translation lookup hot path.

```go
package main

import (
  "fmt"
  "log"

  verba "github.com/MiloCasagrande/verba/runtime/go"
)

func main() {
  // 1. Load compiled sMO binary (zero-copy view)
  catalog, err := verba.LoadFile("locales/it.smo")
  if err != nil {
    log.Fatalf("failed to load translations: %v", err)
  }

  // 2. Static message lookup (0 allocs/op)
  greeting := catalog.T("hello_world")
  fmt.Println(greeting) // "Ciao, Mondo!"

  // 3. Parameterized message
  welcome := catalog.T("welcome_user", verba.Args{"name": "Alice"})
  fmt.Println(welcome) // "Bentornata, Alice!"

  // 4. Plural selection with context (evaluates embedded CLDR modulo bytecode)
  cartMsg := catalog.T("items_count", verba.Args{"count": 5}, verba.Context("cart"))
  fmt.Println(cartMsg) // "Hai 5 articoli nel tuo carrello."

  // 5. Multi-locale runtime manager
  rt := verba.NewRuntime()
  rt.AddCatalog(catalog)
  rt.SetActiveLocale("it")
  fmt.Println(rt.T("hello_world"))
}
```

### 5.2 JavaScript and TypeScript Runtime (`@verba/runtime`)

The client/server runtime weighs strictly **<5KB** gzipped with zero external dependencies. It operates directly over `ArrayBuffer` views without deserialization or AST evaluation. Both pure JavaScript and TypeScript are first-class targets.

#### Pure JavaScript (Node.js ESM)

```javascript
import { VerbaRuntime } from "@verba/runtime";
import * as fs from "node:fs";

// 1. Read binary into ArrayBuffer
const buffer = fs.readFileSync("locales/it.smo").buffer;

// 2. Initialize runtime
const verba = new VerbaRuntime(buffer, "it");

// 3. Static string
console.log(verba.t("hello_world")); // "Ciao, Mondo!"

// 4. Interpolation
console.log(verba.t("welcome_user", { name: "Alice" })); // "Bentornata, Alice!"

// 5. Dynamic selector with context
console.log(verba.t("items_count", { count: 3 }, { context: "cart" })); // "Hai 3 articoli nel tuo carrello."
```

#### Pure JavaScript (Node.js CommonJS)

```javascript
const { VerbaRuntime } = require("@verba/runtime");
const fs = require("node:fs");

const buffer = fs.readFileSync("locales/it.smo").buffer;
const verba = new VerbaRuntime(buffer, "it");

console.log(verba.t("hello_world"));
console.log(verba.t("welcome_user", { name: "Alice" }));
```

#### Pure JavaScript (Vanilla Browser)

```html
<script type="module">
  import { VerbaRuntime } from "./dist/index.js";

  // Fetch compiled binary
  const res = await fetch("/locales/it.smo");
  const buffer = await res.arrayBuffer();

  // Initialize runtime
  const verba = new VerbaRuntime(buffer, "it");

  // Render localized string with zero hydration delay
  document.getElementById("greeting").textContent = verba.t("welcome_user", {
    name: "Alice",
  });
</script>
```

#### TypeScript (with Types)

```typescript
import {
  VerbaRuntime,
  type VerbaArgs,
  type VerbaOptions,
} from "@verba/runtime";
import * as fs from "node:fs";

const buffer: ArrayBuffer = fs.readFileSync("locales/it.smo").buffer;
const verba = new VerbaRuntime(buffer, "it");

const args: VerbaArgs = { count: 3 };
const opts: VerbaOptions = { context: "cart" };

const message: string = verba.t("items_count", args, opts);
console.log(message);
```

### 5.3 Python Runtime (`verba`)

The Python runtime uses `memoryview` binary slicing with zero third-party dependencies (standard library only):

```python
from verba import Verba

# Load compiled binary into zero-copy memoryview
v = Verba.from_file("locales/it.smo", default_locale="it")

# 1. Static lookup
print(v.t("hello_world")) # "Ciao, Mondo!"

# 2. Interpolation
print(v.t("welcome_user", {"name": "Alice"})) # "Bentornata, Alice!"

# 3. Dynamic plural selector with context
print(v.t("items_count", {"count": 4}, context="cart")) # "Hai 4 articoli nel tuo carrello."
```

### 5.4 Native C Core Reader (`libverba`)

The native C core reader (`runtime/core`) provides ultra-fast binary inspection, thread-local string resolution, and zero runtime dependencies beyond standard libc:

```c
#include <stdio.h>
#include "verba.h"

int main(void) {
    // 1. Load compiled sMO binary into memory
    verba_catalog_t* cat = verba_load_file("locales/it.smo");
    if (!cat) {
        fprintf(stderr, "Failed to load sMO binary\n");
        return 1;
    }

    // 2. Zero-allocation static lookup (direct pointer into binary string pool)
    const char* greeting = verba_lookup(cat, NULL, "hello_world", NULL);
    printf("%s\n", greeting); // "Ciao, Mondo!"

    // 3. Dynamic resolution into thread-local buffer
    const char* cart_msg = verba_resolve(cat, "items_count", "cart", "count=5");
    printf("%s\n", cart_msg); // "Hai 5 articoli nel tuo carrello."

    // 4. Thread-safe caller-supplied buffer resolution
    char out_buf[256];
    verba_resolve_buf(cat, "welcome_user", NULL, "name=Alice", out_buf, sizeof(out_buf));
    printf("%s\n", out_buf); // "Bentornata, Alice!"

    // 5. Clean up
    verba_free(cat);
    return 0;
}
```

Compile and link against `libverba.a`:

```bash
gcc -O3 -Iruntime/core/include main.c runtime/core/libverba.a -o app
./app
```

### 5.5 Rust Zero-Copy Runtime (`verba`)

The Rust crate (`runtime/rust`) provides memory-safe, zero-copy borrowed slices with strict header and 8-byte alignment verification:

```rust
use std::collections::HashMap;
use verba::{Catalog, OwnedCatalog};

fn main() -> Result<(), Box<dyn std::error::Error>> {
    // 1. Load binary from disk into owned buffer
    let owned = OwnedCatalog::from_file("locales/it.smo")?;
    let cat = owned.catalog();

    // 2. Static lookup (zero-copy string slice referencing binary memory)
    if let Some(greeting) = cat.resolve_static(None, "hello_world") {
        println!("{greeting}"); // "Ciao, Mondo!"
    }

    // 3. Dynamic resolution with comma-separated arguments
    let cart_msg = cat.resolve_str("items_count", Some("cart"), Some("count=5"));
    println!("{cart_msg}"); // "Hai 5 articoli nel tuo carrello."

    // 4. Dynamic resolution with structured HashMap arguments
    let mut args = HashMap::new();
    args.insert("name".to_string(), "Alice".to_string());
    let welcome = cat.resolve("welcome_user", None, &args);
    println!("{welcome}"); // "Bentornata, Alice!"

    Ok(())
}
```

---

## 6. Web Framework & Template Integrations

### 6.1 Go HTTP Middleware & `html/template`

Verba provides first-class HTTP middleware for locale negotiation and `html/template` helper functions.

#### HTTP Server Setup

```go
package main

import (
  "html/template"
  "net/http"

  verba "github.com/MiloCasagrande/verba/runtime/go"
  "github.com/MiloCasagrande/verba/runtime/go/middleware"
)

func main() {
  cat, _ := verba.LoadFile("locales/it.smo")

  // Bind template helpers: "t", "tctx", and "dict"
  tmpl := template.Must(template.New("index.html").
    Funcs(middleware.FuncMap(cat)).
    ParseFiles("templates/index.html"))

  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    data := map[string]any{
      "UserName":  "Alice",
      "ItemCount": 3,
    }
    tmpl.Execute(w, data)
  })

  http.ListenAndServe(":8080", nil)
}
```

#### Go Template (`templates/index.html`)

```html
<!DOCTYPE html>
<html>
  <body>
    <!-- Simple translation -->
    <h1>{{ t "hello_world" }}</h1>

    <!-- Interpolated message with dict helper -->
    <p>{{ t "welcome_user" (dict "name" .UserName) }}</p>

    <!-- Context-qualified plural message with dict helper -->
    <p>{{ tctx "cart" "items_count" (dict "count" .ItemCount) }}</p>
  </body>
</html>
```

### 6.2 React Integration (`@verba/runtime/react`)

The React integration weighs <5KB gzipped and works identically in pure JavaScript (`.jsx`) and TypeScript (`.tsx`).

#### Pure JavaScript (`App.jsx`)

```jsx
import React, { useEffect, useState } from "react";
import { VerbaRuntime } from "@verba/runtime";
import { VerbaProvider, useVerba, T } from "@verba/runtime/react";

function Greeting({ name }) {
  const { t } = useVerba();
  return <h2>{t("welcome_user", { name })}</h2>;
}

export function App() {
  const [runtime, setRuntime] = useState(null);

  useEffect(() => {
    fetch("/locales/it.smo")
      .then((res) => res.arrayBuffer())
      .then((buffer) => setRuntime(new VerbaRuntime(buffer, "it")));
  }, []);

  if (!runtime) return <div>Loading translations...</div>;

  return (
    <VerbaProvider runtime={runtime}>
      <Greeting name="Alice" />
      {/* Declarative <T /> component */}
      <p>
        <T id="items_count" context="cart" count={3} />
      </p>
    </VerbaProvider>
  );
}
```

#### TypeScript (`App.tsx`)

```tsx
import React, { useEffect, useState } from "react";
import { VerbaRuntime } from "@verba/runtime";
import { VerbaProvider, useVerba, T } from "@verba/runtime/react";

interface GreetingProps {
  name: string;
}

function Greeting({ name }: GreetingProps): React.JSX.Element {
  const { t } = useVerba();
  return <h2>{t("welcome_user", { name })}</h2>;
}

export function App(): React.JSX.Element {
  const [runtime, setRuntime] = useState<VerbaRuntime | null>(null);

  useEffect(() => {
    fetch("/locales/it.smo")
      .then((res) => res.arrayBuffer())
      .then((buffer) => setRuntime(new VerbaRuntime(buffer, "it")));
  }, []);

  if (!runtime) return <div>Loading translations...</div>;

  return (
    <VerbaProvider runtime={runtime}>
      <Greeting name="Alice" />
      <p>
        <T id="items_count" context="cart" count={3} />
      </p>
    </VerbaProvider>
  );
}
```

### 6.3 Zero-Framework Vanilla HTML Custom Element (`<verba-text>`)

For projects without heavy UI frameworks, Verba provides the `<verba-text>` Web Component for instant, zero-flicker DOM localization.

#### Pure JavaScript (`main.js`)

```javascript
import { VerbaRuntime } from "@verba/runtime";
import { registerVerbaElement } from "@verba/runtime/dom";

// 1. Fetch compiled binary
const res = await fetch("/locales/it.smo");
const buffer = await res.arrayBuffer();
const verba = new VerbaRuntime(buffer, "it");

// 2. Register custom element bound to the active runtime
registerVerbaElement("verba-text", verba);
```

#### TypeScript (`main.ts`)

```typescript
import { VerbaRuntime } from "@verba/runtime";
import { registerVerbaElement } from "@verba/runtime/dom";

const res: Response = await fetch("/locales/it.smo");
const buffer: ArrayBuffer = await res.arrayBuffer();
const verba: VerbaRuntime = new VerbaRuntime(buffer, "it");

registerVerbaElement("verba-text", verba);
```

#### HTML Markup (`index.html`)

```html
<!DOCTYPE html>
<html lang="it">
  <head>
    <script type="module" src="./main.js"></script>
  </head>
  <body>
    <!-- Static string -->
    <h1><verba-text id="hello_world">Hello World</verba-text></h1>

    <!-- Interpolated message -->
    <p><verba-text id="welcome_user" name="Alice">Welcome</verba-text></p>

    <!-- Context-aware dynamic plural selector -->
    <p><verba-text id="items_count" context="cart" count="5"></verba-text></p>
  </body>
</html>
```

---

## 7. Automated CI with GitHub Actions (`verba-action`)

Verba provides an official composite GitHub Action (`action.yml`) to enforce localization discipline and template synchronization in pull requests.

Add `.github/workflows/i18n.yml` to your repository:

```yaml
name: Internationalization
on:
  push:
    branches: [main]
  pull_request:
    branches: [main]

jobs:
  verify:
    name: Verify Translation Integrity
    runs-on: ubuntu-latest
    steps:
      - name: Checkout Code
        uses: actions/checkout@v4

      - name: Setup Go
        uses: actions/setup-go@v5
        with:
          go-version: "1.22"

      - name: Run Verba CI Checks
        uses: MiloCasagrande/verba@v1 # Or './' within the verba repo
        with:
          working-directory: "."
          strict: "true"
          compile: "true"
```

### Action Steps Performed

1. **Extraction Verification (`verba extract`)**: Re-extracts strings into `.pot` and, when `strict: true`, asserts that no uncommitted source strings exist via `git diff --exit-code`.
2. **Catalog Merging (`verba merge`)**: Ensures all locale `.po` files are synchronized with extracted template entries.
3. **Static Contract Checking (`verba check`)**: Validates that every variable in `.po` translations exists in source code markers.
4. **Binary Compilation (`verba compile`)**: When `compile: true`, compiles production `.smo` binaries to catch formatting errors before merging.

---

## 8. Next Steps

- Consult [Verification and Testing](verification_and_testing.md) to inspect binary layouts, run zero-allocation benchmarks, and test alignment invariants.
- Read [ADR-001: PO Envelope with MF2 Syntax](../decisions/0001-po-envelope-with-mf2-syntax.md) and [ADR-002: sMO Binary Format](../decisions/0002-smo-binary-format-decision-trees.md) for architectural details.
- Review [ADR-005: Multi-Runtime Architecture](../decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md) for runtime invariants.
