# ADR-006: Over-The-Air (OTA) CDN Distribution via Off-Main-Thread Worker Loader

## Status

Proposed

## Date

2026-10-30

## Context

While Verba's core architecture guarantees zero-parser, high-performance lookups using statically compiled `sMO` binaries, production web applications frequently encounter copy errors, regulatory disclaimers, or typo fixes that need immediate deployment. Re-building, re-testing, and deploying an entire web application or container image solely to update text copy creates unacceptable operational friction.

Solutions like Transifex Native solve this by streaming JSON translation dictionaries over-the-air from a Content Delivery Service (CDS). However, Transifex's approach incurs dynamic runtime ICU parsing overhead, main-thread network blocking, vendor lock-in, and hydration mismatch risks in SSR applications.

We need a lightweight, open-standard, Over-The-Air (OTA) delivery mechanism for Verba that:

1. Allows updating translations without redeploying the web application.
2. Moves all network fetching, hash validation, and binary caching completely off the main UI thread.
3. Preserves Verba's core invariants: zero runtime parsers, 8-byte aligned `sMO` binaries, and bit-for-bit server/client isomorphism.
4. Requires zero proprietary SaaS services (deployable to any S3, Cloudflare R2, or static Nginx CDN).

## Decision

We adopt a **3-part Over-The-Air (OTA) Distribution System**:

1. **CLI Distribution Generator (`verba manifest`)**:
   - The CLI compiles `.po` catalogs into immutable, content-hashed binary bundles: `<locale>.<hash>.smo`.
   - Generates an immutable, cryptographic `manifest.json` catalog index mapping locales to binary URLs, SHA-256 checksums, and byte sizes.
2. **Off-Main-Thread Worker Runtime (`@verba/worker`)**:
   - Background network polling, manifest revalidation, and binary downloading run strictly in a dedicated browser **Web Worker** (or **SharedWorker** across tabs).
   - Follows a **stale-while-revalidate** caching model utilizing the browser `Cache` API.
   - Verifies the 32-byte header, `VERB` magic bytes, SHA-256 hash, and 8-byte alignment before handing off to the main thread.
   - Employs zero-copy **Transferable `ArrayBuffer`** objects to transfer ownership to the main thread without memory allocation or serialization overhead.
3. **Reactive Framework Adapters (`@verba/react`)**:
   - Applications mount synchronously using bundled local fallback `sMO` binaries, ensuring instant rendering and 100% deterministic SSR hydration.
   - The provider connects to the worker; when an updated `ArrayBuffer` arrives, the runtime swaps the catalog instance and triggers a reactive UI update without page reload.

## Alternatives Considered

### 1. Main-Thread Fetching in `@verba/runtime`

- **Pros:** Simpler implementation without Web Worker messaging.
- **Cons:** Network I/O, hash verification, and binary buffer validation run on the main UI thread, competing with rendering, user input, and animation frames.
- **Rejected:** Violates performance hygiene; background OTA operations must never cause UI frame drops.

### 2. Direct JSON Dictionary Streaming (Transifex Native Model)

- **Pros:** Human-readable HTTP network inspection.
- **Cons:** Re-introduces runtime JSON parsing, heap allocation overhead, and requires shipping runtime ICU/MF2 parsers to the client.
- **Rejected:** Breaks Verba's core invariant of zero-parser runtime execution.

### 3. Dynamic SharedArrayBuffer with Atomics

- **Pros:** Zero message passing between worker and main thread.
- **Cons:** Requires strict Cross-Origin-Opener-Policy (COOP) and Cross-Origin-Embedder-Policy (COEP) headers on the host site, which breaks many third-party integrations and embeds.
- **Rejected:** Too restrictive for general web adoption. Transferable `ArrayBuffer` provides zero-copy transfers without COOP/COEP constraints.

## Consequences

- Teams can deploy typo fixes instantly by uploading updated `.smo` files and `manifest.json` to any static CDN bucket.
- The browser main thread remains completely idle during background updates.
- Initial page loads remain 100% reliable and instantaneous via bundled local fallbacks.
- SSR hydration remains mismatch-free because the initial render always matches the server's bundled binary version before the worker hot-swaps updated text.
