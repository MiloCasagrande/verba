# Framework Integrations Guide

> **A language layer for your software. Words, everywhere.**

This guide demonstrates how to integrate Verba's zero-parser, pre-compiled `sMO` binaries across modern web frameworks, full-stack architectures, and rendering paradigms. All JavaScript examples provide complete code in **pure JavaScript** alongside **TypeScript**.

---

## 1. Zero-Flicker SSR & Hydration Contract

When rendering dynamic user interfaces on the server and hydrating on the client, internationalized applications frequently suffer from:

1. **Hydration Mismatches**: Client JavaScript re-evaluates plural rules using differing locale databases, throwing React hydration errors (`Text content did not match`).
2. **Cumulative Layout Shift (CLS)**: Text flashes from placeholder keys or fallback strings to translated content when client translation bundles finish downloading.

### How Verba Solves This

- **Identical CLDR Bytecode**: The server (Go or Python) and the browser client (`@verba/runtime`) execute the **exact same 8-byte CLDR modulo bytecode** embedded in the binary header.
- **Embedded In-Page Catalog**: Server templates inline the compiled `.smo` binary (<300 bytes per locale) directly into a `<script id="verba-catalog" type="application/octet-stream">` tag.
- **Instant Client Instantiation**: Client JavaScript instantiates `VerbaRuntime` directly over the embedded `ArrayBuffer` synchronously during boot, achieving **0ms network delay**, **0 CLS**, and **100% bit-for-bit isomorphic match**.

---

## 2. Next.js (App Router & Pages Router)

### 2.1 Next.js App Router (Server Components + Client Components)

In the Next.js App Router, server components load `.smo` binaries directly from the filesystem or memory cache, while client components hydrate using `@verba/runtime/react`.

#### Server Component (Pure JavaScript: `app/[locale]/page.jsx`)

```jsx
import * as fs from "node:fs";
import * as path from "node:path";
import { VerbaRuntime } from "@verba/runtime";
import { ClientGreeting } from "./ClientGreeting";

export default async function Page({ params }) {
  const { locale } = await params;

  // Load pre-compiled sMO binary on the Node.js server
  const filePath = path.join(process.cwd(), "locales", `${locale}.smo`);
  const buffer = fs.readFileSync(filePath).buffer;
  const verba = new VerbaRuntime(buffer, locale);

  const serverTitle = verba.t("hello_world");
  const catalogBase64 = Buffer.from(buffer).toString("base64");

  return (
    <main>
      <h1>{serverTitle}</h1>
      <ClientGreeting
        initialLocale={locale}
        catalogBase64={catalogBase64}
        initialCount={3}
      />
    </main>
  );
}
```

#### Client Component (Pure JavaScript: `app/[locale]/ClientGreeting.jsx`)

```jsx
"use client";

import { useMemo } from "react";
import { VerbaRuntime } from "@verba/runtime";
import { VerbaProvider, T, useVerba } from "@verba/runtime/react";

function UserStatus() {
  const { t } = useVerba();
  return <p>{t("welcome_user", { name: "Alice" })}</p>;
}

export function ClientGreeting({ initialLocale, catalogBase64, initialCount }) {
  const runtime = useMemo(() => {
    const binary = atob(catalogBase64);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
      bytes[i] = binary.charCodeAt(i);
    }
    return new VerbaRuntime(bytes.buffer, initialLocale);
  }, [initialLocale, catalogBase64]);

  return (
    <VerbaProvider runtime={runtime}>
      <UserStatus />
      <T id="items_count" context="cart" count={initialCount} />
    </VerbaProvider>
  );
}
```

#### Server Component (TypeScript: `app/[locale]/page.tsx`)

```tsx
import * as fs from "node:fs";
import * as path from "node:path";
import { VerbaRuntime } from "@verba/runtime";
import { ClientGreeting } from "./ClientGreeting";

interface PageProps {
  params: Promise<{ locale: string }>;
}

export default async function Page({
  params,
}: PageProps): Promise<React.JSX.Element> {
  const { locale } = await params;

  const filePath = path.join(process.cwd(), "locales", `${locale}.smo`);
  const buffer = fs.readFileSync(filePath).buffer;
  const verba = new VerbaRuntime(buffer, locale);

  const serverTitle = verba.t("hello_world");
  const catalogBase64 = Buffer.from(buffer).toString("base64");

  return (
    <main>
      <h1>{serverTitle}</h1>
      <ClientGreeting
        initialLocale={locale}
        catalogBase64={catalogBase64}
        initialCount={3}
      />
    </main>
  );
}
```

#### Client Component (TypeScript: `app/[locale]/ClientGreeting.tsx`)

```tsx
"use client";

import React, { useMemo } from "react";
import { VerbaRuntime } from "@verba/runtime";
import { VerbaProvider, T, useVerba } from "@verba/runtime/react";

interface ClientGreetingProps {
  initialLocale: string;
  catalogBase64: string;
  initialCount: number;
}

function UserStatus(): React.JSX.Element {
  const { t } = useVerba();
  return <p>{t("welcome_user", { name: "Alice" })}</p>;
}

export function ClientGreeting({
  initialLocale,
  catalogBase64,
  initialCount,
}: ClientGreetingProps): React.JSX.Element {
  const runtime = useMemo<VerbaRuntime>(() => {
    const binary = atob(catalogBase64);
    const bytes = new Uint8Array(binary.length);
    for (let i = 0; i < binary.length; i++) {
      bytes[i] = binary.charCodeAt(i);
    }
    return new VerbaRuntime(bytes.buffer, initialLocale);
  }, [initialLocale, catalogBase64]);

  return (
    <VerbaProvider runtime={runtime}>
      <UserStatus />
      <T id="items_count" context="cart" count={initialCount} />
    </VerbaProvider>
  );
}
```

---

## 3. React Single Page Applications (SPA)

For purely client-rendered React applications, fetch the compiled `.smo` binary as a static asset during initialization.

### 3.1 Pure JavaScript (`src/App.jsx`)

```jsx
import React, { useEffect, useState } from "react";
import { VerbaRuntime } from "@verba/runtime";
import { VerbaProvider, useVerba, T } from "@verba/runtime/react";

function CartBadge({ count }) {
  const { t } = useVerba();
  return <span>{t("items_count", { count }, { context: "cart" })}</span>;
}

export function App() {
  const [runtime, setRuntime] = useState(null);
  const [items, setItems] = useState(2);

  useEffect(() => {
    fetch("/locales/it.smo")
      .then((res) => res.arrayBuffer())
      .then((buffer) => setRuntime(new VerbaRuntime(buffer, "it")));
  }, []);

  if (!runtime) {
    return <div>Caricamento traduzioni...</div>;
  }

  return (
    <VerbaProvider runtime={runtime}>
      <h1>
        <T id="hello_world" />
      </h1>
      <p>
        <T id="welcome_user" name="Alice" />
      </p>
      <CartBadge count={items} />
      <button onClick={() => setItems((c) => c + 1)}>Aggiungi articolo</button>
    </VerbaProvider>
  );
}
```

### 3.2 TypeScript (`src/App.tsx`)

```tsx
import React, { useEffect, useState } from "react";
import { VerbaRuntime } from "@verba/runtime";
import { VerbaProvider, useVerba, T } from "@verba/runtime/react";

interface CartBadgeProps {
  count: number;
}

function CartBadge({ count }: CartBadgeProps): React.JSX.Element {
  const { t } = useVerba();
  return <span>{t("items_count", { count }, { context: "cart" })}</span>;
}

export function App(): React.JSX.Element {
  const [runtime, setRuntime] = useState<VerbaRuntime | null>(null);
  const [items, setItems] = useState<number>(2);

  useEffect(() => {
    fetch("/locales/it.smo")
      .then((res) => res.arrayBuffer())
      .then((buffer) => setRuntime(new VerbaRuntime(buffer, "it")));
  }, []);

  if (!runtime) {
    return <div>Caricamento traduzioni...</div>;
  }

  return (
    <VerbaProvider runtime={runtime}>
      <h1>
        <T id="hello_world" />
      </h1>
      <p>
        <T id="welcome_user" name="Alice" />
      </p>
      <CartBadge count={items} />
      <button onClick={() => setItems((c) => c + 1)}>Aggiungi articolo</button>
    </VerbaProvider>
  );
}
```

---

## 4. Go Full-Stack & `html/template`

Verba provides dedicated Go HTTP middleware and `html/template` bindings via `runtime/go/middleware`.

### 4.1 Go Server Implementation (`main.go`)

```go
package main

import (
  "encoding/base64"
  "html/template"
  "net/http"
  "os"

  verba "github.com/MiloCasagrande/verba/runtime/go"
  "github.com/MiloCasagrande/verba/runtime/go/middleware"
)

type PageData struct {
  Locale        string
  UserName      string
  ItemCount     int
  CatalogBase64 string
}

func main() {
  // 1. Read binary once at server startup
  rawSmo, _ := os.ReadFile("locales/it.smo")
  catalog, _ := verba.LoadBytes(rawSmo)
  catalogB64 := base64.StdEncoding.EncodeToString(rawSmo)

  // 2. Attach template functions: "t", "tctx", and "dict"
  tmpl := template.Must(template.New("index.html").
    Funcs(middleware.FuncMap(catalog)).
    ParseFiles("templates/index.html"))

  http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
    data := PageData{
      Locale:        "it",
      UserName:      "Alice",
      ItemCount:     5,
      CatalogBase64: catalogB64,
    }
    tmpl.Execute(w, data)
  })

  http.ListenAndServe(":8080", nil)
}
```

### 4.2 Go Template Markup (`templates/index.html`)

```html
<!DOCTYPE html>
<html lang="{{ .Locale }}">
  <head>
    <title>Verba SSR</title>
  </head>
  <body>
    <!-- Server-rendered translated strings -->
    <h1>{{ t "hello_world" }}</h1>
    <p>{{ t "welcome_user" (dict "name" .UserName) }}</p>
    <p>{{ tctx "cart" "items_count" (dict "count" .ItemCount) }}</p>

    <!-- Embedded binary catalog for client hydration -->
    <script
      id="verba-catalog"
      type="application/octet-stream"
      data-locale="{{ .Locale }}"
    >
      {{ .CatalogBase64 }}
    </script>
    <script type="module" src="/static/client.js"></script>
  </body>
</html>
```

---

## 5. Python Web Frameworks (FastAPI & Flask)

The Python runtime (`verba`) uses zero-copy binary slicing without third-party dependencies, integrating natively with Jinja2 and WSGI/ASGI handlers.

### 5.1 FastAPI with Jinja2 Templates (`main.py`)

```python
import base64
from fastapi import FastAPI, Request
from fastapi.responses import HTMLResponse
from fastapi.templating import Jinja2Templates
from verba import Verba

app = FastAPI()
templates = Jinja2Templates(directory="templates")

# Load catalog once at startup
with open("locales/it.smo", "rb") as f:
    smo_bytes = f.read()

catalog = Verba.from_bytes(smo_bytes, default_locale="it")
catalog_b64 = base64.b64encode(smo_bytes).decode("ascii")

# Register Jinja2 template filters
templates.env.globals["t"] = lambda msgid, **kwargs: catalog.t(msgid, kwargs)
templates.env.globals["tctx"] = lambda ctx, msgid, **kwargs: catalog.t(msgid, kwargs, context=ctx)

@app.get("/", response_class=HTMLResponse)
async def read_root(request: Request):
    return templates.TemplateResponse(
        "index.html",
        {
            "request": request,
            "user_name": "Alice",
            "item_count": 4,
            "catalog_base64": catalog_b64,
            "locale": "it",
        },
    )
```

---

## 6. Vanilla HTML & Web Components

For lightweight websites without frontend frameworks, Verba provides the custom element `<verba-text>` via `@verba/runtime/dom`.

### 6.1 Pure JavaScript (`main.js`)

```javascript
import { VerbaRuntime } from "@verba/runtime";
import { registerVerbaElement } from "@verba/runtime/dom";

// 1. Fetch compiled binary
const res = await fetch("/locales/it.smo");
const buffer = await res.arrayBuffer();

// 2. Initialize runtime and register <verba-text>
const verba = new VerbaRuntime(buffer, "it");
registerVerbaElement("verba-text", verba);
```

### 6.2 TypeScript (`main.ts`)

```typescript
import { VerbaRuntime } from "@verba/runtime";
import { registerVerbaElement } from "@verba/runtime/dom";

const res: Response = await fetch("/locales/it.smo");
const buffer: ArrayBuffer = await res.arrayBuffer();

const verba: VerbaRuntime = new VerbaRuntime(buffer, "it");
registerVerbaElement("verba-text", verba);
```

### 6.3 Declarative HTML Markup (`index.html`)

```html
<!DOCTYPE html>
<html lang="it">
  <head>
    <script type="module" src="./main.js"></script>
  </head>
  <body>
    <!-- Static string -->
    <h1><verba-text id="hello_world"></verba-text></h1>

    <!-- Interpolated message with attribute parameters -->
    <p><verba-text id="welcome_user" name="Alice"></verba-text></p>

    <!-- Context-aware dynamic plural selector -->
    <p><verba-text id="items_count" context="cart" count="5"></verba-text></p>
  </body>
</html>
```

---

## 7. Runnable End-to-End Sample Application

A production-ready full-stack reference implementation is available in the repository at [`examples/fullstack-ssr`](../../examples/fullstack-ssr):

```bash
# Run the Go HTTP server
go run examples/fullstack-ssr/server.go

# Verify zero-flicker SSR hydration parity
node examples/fullstack-ssr/test.mjs
```
