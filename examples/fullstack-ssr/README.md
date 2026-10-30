# Verba Zero-Flicker Full-Stack SSR Sample

This sample application demonstrates **zero-flicker server-side rendering (SSR)** and **client-side hydration** between a Go HTTP backend and a browser client.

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

---

## Zero-Flicker Invariants

1. **Deterministic Byte Parity**: Both server (Go) and client (JavaScript/TypeScript) execute the exact same embedded CLDR modulo bytecode and xxHash64 hash algorithms.
2. **Cumulative Layout Shift (CLS) = 0**: Because the initial HTML contains fully resolved strings, the page renders immediately with no font flashing, placeholder replacement, or DOM shifts.
3. **Zero Network Latency for Client Hydration**: The compiled `.smo` binary (<300 bytes) is embedded directly in the initial HTML document, eliminating round-trip HTTP requests to fetch translation files before hydrating.
