# Verba Full-Stack SSR Sample (`examples/fullstack-ssr`)

## Overview

`examples/fullstack-ssr` is a reference implementation demonstrating zero-flicker server-side rendering (SSR) and client-side hydration. It proves bit-for-bit isomorphism between a Go HTTP backend (`runtime/go`) and a browser client (`runtime/js`).

## Interface

- `server.go`: Go HTTP server entry point serving localized templates with inlined base64 catalog payload.
- `server_test.go`: End-to-end integration test verifying HTTP response rendering and template execution.
- `test.mjs`: Node.js verification script asserting 100% byte-for-byte parity between Go SSR markup and JavaScript runtime resolution.
- `templates/index.html`: Go HTML template utilizing `FuncMap` helpers (`t`, `tctx`, `dict`).
- `static/client.js`: Browser hydration script decoding the base64 catalog and mounting `@verba/runtime`.

## Invariants

- **Deterministic Byte Parity**: Server (Go) and client (JavaScript/TypeScript) yield identical translated strings across all plural forms and contexts.
- **Cumulative Layout Shift (CLS) = 0**: Pre-rendered server HTML matches initial hydrated client DOM with zero flicker or text swapping.
- **Self-Contained Hydration**: The active `.smo` binary is embedded in the initial HTML document, eliminating asynchronous translation fetch requests.

## Side Effects

- Starts an HTTP listener on port `8080` when running `server.go`.
- Reads `testdata/fixtures/minimal.smo` from disk.

## Verification

- Run: `go test -v ./examples/fullstack-ssr/... && node ./examples/fullstack-ssr/test.mjs`

---

## Architecture Overview

```text
 ┌────────────────────────────────────────────────────────┐
 │ Go Backend (net/http + html/template)                  │
 │                                                        │
 │ 1. Loads compiled .smo binary (verba.LoadBytes)        │
 │ 2. Inlines FuncMap template helpers (t, tctx, dict)    │
 │ 3. Renders localized HTML markup server-side           │
 │ 4. Inlines active .smo binary payload as Base64        │
 └──────────────────────────┬─────────────────────────────┘
                            │ Initial HTML Payload
                            ▼
 ┌────────────────────────────────────────────────────────┐
 │ Browser Client (Vanilla JS / TypeScript)               │
 │                                                        │
 │ 1. Reads raw HTML with zero hydration flash (CLS = 0)  │
 │ 2. Decodes Base64 <script id="verba-catalog">          │
 │ 3. Instantiates VerbaRuntime directly over ArrayBuffer │
 │ 4. Verifies 100% byte-for-byte parity with Go SSR      │
 │ 5. Dynamically resolves plural updates on user actions │
 └────────────────────────────────────────────────────────┘
```

---

## Running the Application

### 1. Start the Go Server

```bash
go run server.go
```

Open your browser to [http://localhost:8080](http://localhost:8080).

### 2. Run the Verification Tests

```bash
# Run Go unit and template tests
go test -v ./...

# Run automated SSR-to-client hydration parity test
node ./test.mjs
```
