# Plan 041: Over-The-Air (OTA) Signed Manifest Pipeline & Dedicated Web Worker Loader (`DIR-01` — Deferred)

> **Executor instructions**: Follow this plan step by step when scheduled. Run
> every verification command and confirm the expected result before moving to
> the next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan in
> `docs/plans/README.md`.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/cli/ runtime/js/ docs/specs/ota_distribution_and_worker_runtime.md`

## Status

- **Priority**: P3 (`POST-MVP / DEFERRED` — Future Horizon per maintainer direction)
- **Effort**: L
- **Risk**: MED
- **Depends on**: `docs/plans/030-js-packaging-buffer-alignment-and-ssr-hydration.md`, `docs/plans/032-persist-hash-seed-and-guard-64kb-offsets.md`
- **Category**: direction
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

[ADR-006](../decisions/0006-ota-cdn-distribution-worker-loader.md) and [`docs/specs/ota_distribution_and_worker_runtime.md`](../specs/ota_distribution_and_worker_runtime.md) specify an Over-The-Air (OTA) CDN distribution workflow so web applications can ship translation hotfixes without rebuilding application containers. While deferred out of the immediate execution cycle, this plan preserves the self-contained specification for implementing `verba manifest` (with Ed25519 signing and SHA-256 content addressing) and `@verba/runtime/worker` (off-main-thread Web Worker fetching, Cache API storage, and zero-copy `ArrayBuffer` transfer) when prioritized in the future.

## Current state

- `docs/decisions/0006-ota-cdn-distribution-worker-loader.md` and `docs/specs/ota_distribution_and_worker_runtime.md` define the manifest JSON schema, Ed25519 signature verification, and Web Worker message protocol.
- `internal/cli/root.go` currently registers `extract`, `init`, `merge`, `check`, and `compile` (no `manifest` subcommand).
- `runtime/js/src/` currently provides `runtime.ts`, `cldr.ts`, `xxhash.ts`, `react.ts`, and `dom.ts` (no `worker.ts`).

## Commands you will need

| Purpose                 | Command                                                             | Expected on success |
| :---------------------- | :------------------------------------------------------------------ | :------------------ |
| Go CLI tests            | `go test -v -race ./internal/cli/...`                               | exit 0              |
| JS runtime build & test | `npm run --prefix runtime/js build && npm test --prefix runtime/js` | exit 0              |
| Lint Markdown           | `npm run lint:md`                                                   | exit 0              |

## Scope

**In scope** (when scheduled for execution):

- `internal/cli/manifest.go` (create)
- `internal/cli/manifest_test.go` (create)
- `internal/cli/root.go`
- `runtime/js/src/worker.ts` (create)
- `runtime/js/package.json`
- `runtime/js/test/worker.test.ts` (create)
- `docs/plans/README.md`

**Out of scope**:

- Core `.smo` binary layout or non-JS runtimes (`runtime/go`, `runtime/python`, `runtime/rust`, `runtime/core`).

## Steps

### Step 1: Implement `verba manifest` Command with SHA-256 Hashing & Ed25519 Signing (`internal/cli/manifest.go`)

1. Add `verba manifest` subcommand to `internal/cli/` that scans compiled `.smo` files in `localesDir`:
   - Computes SHA-256 digest and content-addressed filename (`<locale>.<hash8>.smo`) for each `.smo` file.
   - Accepts optional `--sign-key <path-to-ed25519-private-key>` (or `VERBA_SIGN_KEY` env var) using Go's standard library `crypto/ed25519` to sign the canonical manifest payload.
   - Emits `manifest.json` containing `version`, `generatedAt`, `locales` map (`url`, `sha256`, `size`), and optional `signature` (base64 Ed25519 signature).

**Verify**: `go test -v ./internal/cli/... -run TestManifestCommand` $\rightarrow$ exits 0.

### Step 2: Implement `@verba/runtime/worker` Off-Main-Thread Loader (`runtime/js/src/worker.ts`)

1. Create `runtime/js/src/worker.ts` and export subpath `"./worker"` in `runtime/js/package.json`.
2. Implement `VerbaWorkerClient` and worker handler:
   - Fetches `manifest.json`, optionally verifies Ed25519 signature via WebCrypto `crypto.subtle.verify("Ed25519", ...)` and SHA-256 integrity via `crypto.subtle.digest("SHA-256", buffer)`.
   - Stores verified `.smo` `ArrayBuffer` payloads in the browser Cache API (`caches.open("verba-smo-v1")`) and transfers aligned buffers to the main thread (`Catalog.fromBytes(buffer)`).

**Verify**: `npm run --prefix runtime/js build && npm test --prefix runtime/js` $\rightarrow$ exits 0.

## Test plan

- `TestManifestCommand_HashAndEd25519Signature` in `internal/cli/manifest_test.go`
- `worker.test.ts` in `runtime/js/test/worker.test.ts` verifying SHA-256 and Ed25519 WebCrypto verification against a `verba manifest`-generated fixture.

## Done criteria

- [ ] `go test -v ./internal/cli/...` exits 0
- [ ] `npm run --prefix runtime/js build && npm test --prefix runtime/js` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Do NOT execute this plan until all P1/P2 plans (`025`–`040` and `020`–`024`) are completed and the maintainer explicitly moves `041` from `POST-MVP / DEFERRED` to `TODO`.

## Maintenance notes

- Uses Go standard library `crypto/ed25519` and browser native `SubtleCrypto` (`Ed25519` / `SHA-256`) so zero third-party cryptographic dependencies are added to either Go or JS.
