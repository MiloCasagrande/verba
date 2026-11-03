# Plan 021: Lean Standalone Reference Examples (`examples/`)

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver three standalone, fully runnable reference implementations demonstrating production web and CLI patterns: Python FastAPI, Rust Clap CLI, and Node.js Fastify.

**Architecture:** Each project under `examples/` is completely self-contained with its own dependencies, entry points, request-scoped locale resolution, and test suites. In accordance with Invariant 1 (zero-parser runtimes), all examples include an explicit compilation build script or command (`verba compile locales/*.po -o locales/`) generating `.smo` binaries prior to application execution. Local workspace dependencies link directly to internal runtime packages.

**Tech Stack:** Python 3.10+ (FastAPI, Pydantic, pytest), Rust 2021 (Clap 4, sys-locale), Node.js 18+ (Fastify 5, node:test), Verba CLI.

**Spec:** [`docs/designs/website_ecosystem_and_gettext_migration.md`](../designs/website_ecosystem_and_gettext_migration.md), [`docs/specs/core_architecture.md`](../specs/core_architecture.md), and [`AGENTS.md`](../../AGENTS.md).

---

## Global Constraints

- **Zero-Parser Runtimes (Invariant 1)**: Applications must NEVER parse `.po` catalogs or MF2 syntax at runtime. Runtimes strictly read Ahead-of-Time compiled `.smo` binaries.
- **Explicit Local Dependencies**: Manifests must declare explicit local workspace paths to internal packages:
  - Python: `verba = { path = "../../runtime/python", develop = true }` in `pyproject.toml`.
  - Rust: `verba = { path = "../../runtime/rust" }` in `Cargo.toml`.
  - Node.js: `"verba": "file:../../runtime/js"` in `package.json`.
- **Standalone Execution**: Each example must be runnable directly from its own directory without requiring global package installations.
- **Lean Footprint**: Keep reference code clean and idiomatic. Avoid synthetic region comments or unnecessary scaffolding.

---

## Status

- **Priority**: P2 (Ecosystem & Reference)
- **Effort**: M (2–3 days)
- **Risk**: LOW
- **Depends on**: `docs/plans/011-go-runtime-zero-alloc.md`, `docs/plans/012-typescript-javascript-runtime.md`, `docs/plans/013-python-runtime-memoryview.md`, `docs/plans/014b-rust-runtime-crate.md`
- **Category**: examples
- **Planned at**: 2026-11-03

## Commands you will need

| Purpose              | Command                                                       | Expected on success    |
| :------------------- | :------------------------------------------------------------ | :--------------------- |
| Test Python FastAPI  | `cd examples/python-fastapi && make compile && pytest tests/` | all tests pass, exit 0 |
| Test Rust CLI        | `cargo test --manifest-path examples/rust-cli/Cargo.toml`     | all tests pass, exit 0 |
| Test Node.js Fastify | `cd examples/js-fastify && npm install && npm test`           | all tests pass, exit 0 |
| Lint markdown docs   | `npm run lint:md`                                             | exit 0, 0 issues       |

---

## Scope

**In scope**:

- `examples/python-fastapi/`:
  - `pyproject.toml`: FastAPI 0.110+, Uvicorn, pytest, local `verba` runtime.
  - `Makefile`: Scaffolding `compile` and `test` targets.
  - `app/main.py`: Async REST API with dependency injection for `VerbaCatalog`.
  - `app/middleware.py`: Request-scoped locale negotiation from `Accept-Language` and `?lang=` query params.
  - `locales/en.po`, `locales/es.po`, `locales/fr.po`: Multi-language message catalogs.
  - `tests/test_api.py`: Pytest suite testing localized endpoints and plural resolution.
- `examples/rust-cli/`:
  - `Cargo.toml`: Clap 4, `sys-locale`, local `verba` crate.
  - `build.rs`: Compiles `.po` catalogs to `.smo` using `verba compile` when changed.
  - `src/main.rs`: CLI command parser, OS locale detection, zero-allocation resolution.
  - `locales/en.po`, `locales/de.po`: PO source catalogs.
  - `tests/cli_tests.rs`: Integration tests for terminal output localization.
- `examples/js-fastify/`:
  - `package.json`: Fastify 5, local `"verba": "file:../../runtime/js"`.
  - `src/server.js`: Fastify server demonstrating request decorator and localized routes.
  - `src/plugins/i18n.js`: Fastify plugin reading `Accept-Language` headers and attaching catalog resolver.
  - `locales/en.po`, `locales/it.po`: Multi-language message catalogs.
  - `scripts/compile.js`: Script compiling catalogs to `.smo` via `verba compile`.
  - `tests/server.test.js`: Integration tests verifying JSON and error responses.
- `.github/workflows/ci.yml`: Extends CI matrix to run test suites across all three reference examples.

**Out of scope**:

- Express 5 reference application (dropped in favor of Fastify to avoid redundancy).
- Stateful database persistence layers in examples.

---

## Implementation Steps

### Step 1: Python FastAPI Reference Implementation

- [ ] Create `examples/python-fastapi/pyproject.toml` declaring dependencies and local path `verba = { path = "../../runtime/python", develop = true }`.
- [ ] Create `examples/python-fastapi/locales/en.po`, `es.po`, and `fr.po` defining greeting, parameter interpolation, and plural count messages.
- [ ] Create `examples/python-fastapi/Makefile` with `compile` target:

  ```makefile
  compile:
    verba compile locales/*.po -o locales/
  ```

- [ ] Create `examples/python-fastapi/app/middleware.py`:
  - Parses `Accept-Language` header and `?lang=` query parameter against supported locales (`en`, `es`, `fr`).
  - Sets active `VerbaCatalog` on request state.
- [ ] Create `examples/python-fastapi/app/main.py`:
  - Endpoints: `GET /` (welcome message), `GET /items?count=N` (pluralized message).
- [ ] Create `examples/python-fastapi/tests/test_api.py` using `fastapi.testclient.TestClient`:
  - Verifies English, Spanish, and French responses.
  - Verifies plural modulo resolution for count=1 vs count=5.

### Step 2: Rust Clap CLI Reference Implementation

- [ ] Create `examples/rust-cli/Cargo.toml` with dependencies: `clap = { version = "4", features = ["derive"] }`, `sys-locale = "0.3"`, `verba = { path = "../../runtime/rust" }`.
- [ ] Create `examples/rust-cli/locales/en.po` and `locales/de.po`.
- [ ] Create `examples/rust-cli/build.rs` to compile `.po` to `.smo` binaries into `OUT_DIR` or `locales/`.
- [ ] Create `examples/rust-cli/src/main.rs`:
  - Embeds compiled `.smo` binaries using `include_bytes!`.
  - Detects system locale via `sys_locale::get_locale()`.
  - Loads catalog via zero-allocation `verba::Catalog::from_bytes()`.
  - Subcommands: `greet --name <NAME>`, `status --files <N>`.
- [ ] Create `examples/rust-cli/tests/cli_tests.rs`:
  - Invokes CLI with `--lang de` and asserts localized output.

### Step 3: Node.js Fastify Reference Implementation

- [ ] Create `examples/js-fastify/package.json` with dependencies: `fastify@^5.0.0`, `"verba": "file:../../runtime/js"`.
- [ ] Create `examples/js-fastify/locales/en.po` and `locales/it.po`.
- [ ] Create `examples/js-fastify/scripts/compile.js` executing `verba compile locales/*.po -o locales/`.
- [ ] Create `examples/js-fastify/src/plugins/i18n.js`:
  - Registers Fastify plugin reading `Accept-Language` and cookies.
  - Decorates `FastifyRequest` with `t(msgid, args)`.
- [ ] Create `examples/js-fastify/src/server.js`:
  - Routes: `GET /api/welcome`, `GET /api/cart?count=N`.
- [ ] Create `examples/js-fastify/tests/server.test.js` using `node:test`:
  - Tests Italian and English header negotiation and plural counts.

### Step 4: CI Workflow Matrix Integration

- [ ] Update `.github/workflows/ci.yml`:
  - Add jobs for `examples-python` (`pytest`), `examples-rust` (`cargo test`), and `examples-fastify` (`npm test`).
  - Ensure `verba` CLI is built in prior step to allow catalog compilation.

### Step 5: Verification & Health Gates

- [ ] Run `cd examples/python-fastapi && make compile && pytest tests/`.
- [ ] Run `cargo test --manifest-path examples/rust-cli/Cargo.toml`.
- [ ] Run `cd examples/js-fastify && npm install && npm test`.
- [ ] Run `npm run lint:md`.
