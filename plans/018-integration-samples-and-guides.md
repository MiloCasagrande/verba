# Plan 018: End-to-End Integration Samples & Zero-Flicker SSR Hydration

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Build a complete, runnable end-to-end full-stack sample application demonstrating zero-hydration-flicker SSR between a Go backend and a JavaScript/TypeScript frontend, accompanied by comprehensive framework integration guides covering both pure JavaScript and TypeScript.

**Architecture:** A lightweight full-stack application (`examples/fullstack-ssr`) where a Go HTTP server renders HTML translations server-side and embeds the active locale catalog in the page payload. A client script (provided in both pure JavaScript and TypeScript) hydrates the page using `@verba/runtime`, asserting zero layout shift and 100% isomorphic rendering.

**Tech Stack:** Go (`net/http`, `html/template`), JavaScript (ESM, Browser `<script type="module">`), TypeScript, HTML5.

**Spec:** [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/guides/getting_started.md`](../docs/guides/getting_started.md).

---

## Global Constraints

- **Pure JS & TS Requirement**: Client examples and guides MUST provide complete, working code in pure JavaScript (Vanilla Browser ESM, Node.js) alongside TypeScript, giving pure JS equal prominence.
- **Zero-Flicker Hydration Verification**: The sample test must explicitly verify that text rendered by Go SSR matches the text rendered by browser JS byte-for-byte.
- **Zero External Server Dependencies**: The sample server must run directly with standard Go (`go run server.go`) without requiring Docker, external databases, or heavy Node daemons.

---

## Status

- **Priority**: P1 (Roadmap Task 3.3)
- **Effort**: M (1 day)
- **Risk**: LOW
- **Depends on**: plans/011-go-runtime-zero-alloc.md, plans/012-typescript-javascript-runtime.md, plans/016-web-framework-integrations.md
- **Category**: examples
- **Planned at**: commit `d6ac6c8`, 2026-10-30

## Commands you will need

| Purpose         | Command                                   | Expected on success    |
| :-------------- | :---------------------------------------- | :--------------------- |
| Run sample test | `go test -v ./examples/fullstack-ssr/...` | all tests pass, exit 0 |
| Verify SSR test | `node ./examples/fullstack-ssr/test.mjs`  | matches Go SSR, exit 0 |
| Lint markdown   | `npm run lint:md`                         | exit 0, 0 issues       |

## Scope

**In scope**:

- `examples/fullstack-ssr/server.go`: Minimal Go HTTP server with locale negotiation and HTML template rendering.
- `examples/fullstack-ssr/templates/index.html`: Go template rendering translated messages and embedding catalog base64 for client hydration.
- `examples/fullstack-ssr/static/client.js`: Pure JavaScript client hydrating the page via `@verba/runtime`.
- `examples/fullstack-ssr/static/client.ts`: TypeScript variant demonstrating typed hydration.
- `examples/fullstack-ssr/test.mjs`: Node.js test asserting that the HTML produced by Go SSR and the text updated by JS client match 100%.
- `docs/guides/framework_integrations.md`: Complete developer guide covering:
  - Next.js (App Router & Pages Router) in pure JS and TS.
  - React SPA in pure JS and TS.
  - Go `html/template` and Go `net/http`.
  - Python Flask / FastAPI.
  - Vanilla HTML with `<script type="module">`.

**Out of scope**:

- Third-party mobile native apps (iOS/Android native belongs to Phase 4).

## Git workflow

- Branch: `advisor/018-integration-samples-and-guides`
- Commit message: `docs(guides): add full-stack zero-flicker SSR sample and framework integration guides`

## Implementation Steps

### Step 1: RED — Write SSR Hydration Parity Test

Create `examples/fullstack-ssr/test.mjs` that:

1. Starts or invokes the Go SSR template renderer with `minimal.smo`.
2. Inspects rendered HTML for `server-rendered` strings.
3. Decodes the embedded catalog in Node.js with `@verba/runtime`.
4. Asserts 100% character-for-character parity between Go SSR output and JS runtime output.

Run test:

```bash
node ./examples/fullstack-ssr/test.mjs
```

**Verify**: Fails because sample app does not exist yet.

### Step 2: GREEN — Implement Full-Stack SSR Sample

Create:

- `examples/fullstack-ssr/server.go`
- `examples/fullstack-ssr/templates/index.html`
- `examples/fullstack-ssr/static/client.js` (pure JS)
- `examples/fullstack-ssr/static/client.ts` (TypeScript)
- `examples/fullstack-ssr/README.md`

Run test:

```bash
node ./examples/fullstack-ssr/test.mjs
```

**Verify**: Passes cleanly with exit code 0.

### Step 3: Write Developer Guide `docs/guides/framework_integrations.md`

Write detailed setup guides and code samples for:

- Next.js 14/15 in pure JS (`page.jsx`) and TypeScript (`page.tsx`).
- React 18+ in pure JS (`App.jsx`) and TypeScript (`App.tsx`).
- Go standard `html/template` with `runtime/go/middleware`.
- Python FastAPI / Jinja2 templates.
- Vanilla HTML browser script.

### Step 4: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [ ] `examples/fullstack-ssr` runs and passes hydration parity test.
- [ ] Both pure JS and TS client implementations provided.
- [ ] `docs/guides/framework_integrations.md` added and linked in `README.md`.
- [ ] `plans/README.md` status row updated to DONE.
