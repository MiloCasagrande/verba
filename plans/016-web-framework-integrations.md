# Plan 016: Web Framework Integrations & Template Bindings

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Implement lightweight, zero-dependency integration helpers and middleware for Go templates (`html/template`), HTTP servers, React/Next.js (supporting both pure JavaScript and TypeScript), and vanilla web applications.

**Architecture:** A layered integration suite that bridges Verba catalogs to standard view layers. In Go, provides `template.FuncMap` bindings (`t`, `tctx`, `dict`) and HTTP locale-negotiation middleware. In JavaScript/TypeScript, provides `VerbaProvider`, `useVerba` hook, and `<T />` components supporting both pure JS (`.jsx` / `.js`) and TypeScript (`.tsx` / `.ts`), plus a vanilla DOM custom element `<verba-text>`.

**Tech Stack:** Go (`html/template`, `net/http`), JavaScript (ESM/CJS, React 18+ hooks, DOM Custom Elements), TypeScript (type definitions).

**Spec:** [`docs/specs/core_architecture.md`](../docs/specs/core_architecture.md), [`docs/decisions/0004-isomorphic-runtime-canonical-cldr.md`](../docs/decisions/0004-isomorphic-runtime-canonical-cldr.md), and [`docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md`](../docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md).

---

## Global Constraints

- **Pure JS and TS Parity**: All frontend helpers and React components MUST be usable from pure JavaScript (ESM and CJS) with zero TypeScript toolchain requirement, while providing full `.d.ts` typing for TypeScript users.
- **Zero Heavy Dependencies**: Go integrations must rely only on standard library (`html/template`, `net/http`, `context`). React integration must only list `react` as peer dependency.
- **Zero Hydration Drift**: Server-rendered strings and client-rendered strings must resolve identically.

---

## Status

- **Priority**: P1 (Roadmap Task 3.1)
- **Effort**: M (1 day)
- **Risk**: LOW
- **Depends on**: plans/011-go-runtime-zero-alloc.md, plans/012-typescript-javascript-runtime.md
- **Category**: ecosystem
- **Planned at**: commit `d6ac6c8`, 2026-10-30

## Commands you will need

| Purpose       | Command                                  | Expected on success    |
| :------------ | :--------------------------------------- | :--------------------- |
| Run Go tests  | `go test -v ./runtime/go/middleware/...` | all tests pass, exit 0 |
| Run JS tests  | `npm test --prefix runtime/js`           | all tests pass, exit 0 |
| Lint markdown | `npm run lint:md`                        | exit 0, 0 issues       |

## Scope

**In scope**:

- `runtime/go/middleware/middleware.go`: HTTP locale negotiator and context injector.
- `runtime/go/middleware/template.go`: `template.FuncMap` integration (`t`, `tctx`, `dict`).
- `runtime/go/middleware/middleware_test.go`: Tests for cookie, query param, and `Accept-Language` header negotiation and template rendering.
- `runtime/js/src/react.ts`: React context, `VerbaProvider`, `useVerba`, and `<T>` component.
- `runtime/js/src/dom.ts`: Custom Element `<verba-text>` for zero-framework vanilla DOM.
- `runtime/js/test/react.test.js`: Unit tests for React hooks and components in pure JavaScript.
- Integration exports in `runtime/js/package.json` (`@verba/runtime/react`, `@verba/runtime/dom`).

**Out of scope**:

- Third-party CMS adapters (belongs to future extensions).

## Git workflow

- Branch: `advisor/016-web-framework-integrations`
- Commit message: `feat(integrations): add Go template/HTTP middleware and React/Vanilla JS bindings`

## Implementation Steps

### Step 1: RED — Go HTTP Middleware & Template FuncMap Tests

Create `runtime/go/middleware/middleware_test.go` verifying:

1. `LocaleFromRequest`: Negotiates locale from `?lang=it`, `Cookie: lang=it`, or `Accept-Language: it-IT,it;q=0.9,en;q=0.8`.
2. Context injection: `WithCatalog` and `FromContext` retrieve active catalog.
3. Template rendering with `template.FuncMap`:
   - `{{ t "hello_world" }}` -> `"Hello, World!"`
   - `{{ t "items_count" (dict "count" 5) (dict "context" "cart") }}` -> `"You have 5 items in your cart."`

Run test:

```bash
go test -v ./runtime/go/middleware/...
```

**Verify**: Fails because package does not exist yet.

### Step 2: GREEN — Implement Go Middleware & Template Helpers

Create `runtime/go/middleware/middleware.go` and `runtime/go/middleware/template.go`:

- `Middleware(registry *verba.Runtime) func(http.Handler) http.Handler`
- `FuncMap(cat *verba.Catalog) template.FuncMap`
- Implement `dict` helper for building argument maps in templates.

Run tests:

```bash
go test -v ./runtime/go/middleware/...
```

**Verify**: All Go middleware tests PASS.

### Step 3: RED — Write React & Vanilla DOM Tests in Pure JS

Create `runtime/js/test/react.test.js` using Node.js built-in test runner and React:

- Test `VerbaProvider` and `useVerba()` resolving messages.
- Test `<T id="welcome_user" name="Alice" />` in pure JS.
- Test `<verba-text>` custom element rendering in JSDOM / DOM.

### Step 4: GREEN — Implement React & Vanilla DOM Integration

Create `runtime/js/src/react.ts` and `runtime/js/src/dom.ts`:

- Export `VerbaProvider`, `useVerba`, `T`.
- Register `<verba-text>` custom element.
- Expose subpath exports in `runtime/js/package.json`.

Run tests:

```bash
npm test --prefix runtime/js
```

**Verify**: All JS/TS and React integration tests PASS.

### Step 5: REFACTOR & Format

```bash
npm run prettify:md
npm run lint:md
```

## Done criteria

- [x] Go HTTP middleware and template FuncMap fully tested and passing.
- [x] React integration working for both pure JS and TS.
- [x] Custom Element `<verba-text>` operational for vanilla HTML.
- [x] `plans/README.md` status row updated to DONE.
