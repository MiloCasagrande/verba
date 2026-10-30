# ADR-006: Over-The-Air (OTA) CDN Distribution via Off-Main-Thread Worker Loader

## Status

Accepted (Post Adversarial Review)

## Date

2026-10-30

## Context

While Verba's core architecture guarantees zero-parser, high-performance lookups using statically compiled `sMO` binaries, production web applications frequently encounter copy errors, regulatory disclaimers, or typo fixes that need immediate deployment. Re-building, re-testing, and deploying an entire web application or container image solely to update text copy creates unacceptable operational friction.

Solutions like Transifex Native solve this by streaming JSON translation dictionaries over-the-air from a Content Delivery Service (CDS). However, Transifex's approach incurs dynamic runtime ICU parsing overhead, main-thread network blocking, vendor lock-in, and hydration mismatch risks in SSR applications.

Following rigorous adversarial review ([Doubt-Driven Development](../specs/ota_distribution_and_worker_runtime.md)), we evaluated critical failure modes:

1. **Transferable `ArrayBuffer` Neutering:** Transferring an `ArrayBuffer` detaches its memory, causing hard `TypeError` crashes if the buffer is accessed by multiple components, cached in memory, or retained across locale switches.
2. **Unsigned Manifest Spoofing:** Simple SHA-256 content hashes in an unsigned manifest provide no security if a CDN bucket or reverse proxy is compromised; an attacker can replace both manifest and binary to inject malicious bytecode.
3. **Cross-Origin Worker Restrictions:** Modern browser security models block `new Worker("https://cdn...")` across origins.
4. **Hydration Interruption & CLS:** Live hot-swapping text while a user is reading or interacting can cause Cumulative Layout Shift (CLS) or disrupt concurrent React hydration.

## Decision

We adopt a **hardened, off-main-thread Over-The-Air (OTA) Distribution System**:

1. **CLI Distribution Generator with Cryptographic Signing (`verba manifest`)**:
   - The CLI compiles `.po` catalogs into immutable, content-hashed binary bundles: `<locale>.<hash>.smo`.
   - Generates an immutable `manifest.json` catalog index signed with either:
     - A native **asymmetric Ed25519 signature** embedded directly in `manifest.json` (`--sign-key`).
     - A standard **GnuPG / OpenPGP detached signature** (`manifest.json.asc`) via local GPG agent (`--gpg-sign <KEY-ID>`), allowing open-source maintainers to sign releases using existing personal/organizational GPG keys and hardware tokens (e.g. YubiKeys).
2. **Single-Instance Dedicated Worker (`@verba/worker`)**:
   - A single, persistent Dedicated Web Worker per application session manages background polling and cache revalidation.
   - Hosted on the same origin (bundled via Vite/Webpack asset pipelines) to respect cross-origin worker security policies.
   - Locale switches send `SWITCH_LOCALE` messages rather than terminating and respawning worker threads.
   - Employs **structured cloning (or slice copy)** for buffer handoff to prevent `ArrayBuffer` neutering across multiple providers, tabs, or locale toggles.
   - Verifies signatures before accepting updates:
     - **Native WebCrypto Ed25519**: 0 KB external footprint via `crypto.subtle.verify`.
     - **OpenPGP Infrastructure**: If GPG mode is configured, the worker dynamically imports OpenPGP.js and queries CORS-enabled keyservers (`keys.openpgp.org`) or Web Key Directory (WKD) based on a pinned fingerprint, completely isolated from the main UI thread.
   - Verifies the 32-byte header, `VERB` magic bytes, and SHA-256 hash.
   - Implements automated cache eviction: deletes stale cached `.smo` files not referenced in the active manifest.
3. **Reactive Framework Adapters with Staged Application (`@verba/react`)**:
   - Applications mount synchronously using bundled local fallback `sMO` binaries, ensuring instant rendering and 100% deterministic SSR hydration.
   - Offers configurable update strategies:
     - `immediate`: Hot-swaps the runtime instance immediately upon download.
     - `on-navigation` (default): Stages updated translations in memory and applies them on the next route change to eliminate Cumulative Layout Shift (CLS) and input mis-clicks.
   - Automatically handles unaligned buffer offsets (`byteOffset % 8 !== 0`) by copying into aligned buffers.

## Alternatives Considered

### 1. Zero-Copy Transferable `ArrayBuffer` Exclusively

- **Pros:** Microsecond handoff without memory copying.
- **Cons:** Neutering detaches memory immediately. Cannot be reused if user switches back to that locale, cannot be read by multiple React roots or microfrontends, and cannot be shared across tabs. For standard `sMO` bundles (<100KB), structured clone memory copy takes under 0.05ms and is completely immune to detachment bugs.
- **Rejected:** Memory neutering is too brittle for multi-component web architectures.

### 2. Main-Thread Fetching in `@verba/runtime`

- **Pros:** Simpler implementation without Web Worker messaging.
- **Cons:** Network I/O, signature verification, and binary buffer validation run on the main UI thread, competing with rendering, user input, and animation frames.
- **Rejected:** Violates performance hygiene; background OTA operations must never cause UI frame drops.

### 3. Dynamic SharedArrayBuffer with Atomics

- **Pros:** Zero message passing between worker and main thread.
- **Cons:** Requires strict Cross-Origin-Opener-Policy (COOP) and Cross-Origin-Embedder-Policy (COEP) headers on the host site, breaking third-party embeds (analytics, payments, authentication widgets).
- **Rejected:** Too restrictive for general web adoption.

## Consequences

- Teams can deploy copy fixes and regulatory revisions instantly without redeploying container images or rebuilding code.
- Cryptographic Ed25519 and GnuPG/OpenPGP signatures protect against CDN tampering, bucket hijacking, and malicious bytecode injection.
- Open-source communities can leverage their existing GPG Web of Trust, keyrings, and keyservers (`keys.openpgp.org`) for release verification without generating new siloed credentials.
- The browser main thread remains completely idle during background updates, and OpenPGP parsing runs strictly off-thread in the worker without bloat on default setups.
- Initial page loads remain 100% reliable and instantaneous via bundled local fallbacks.
- SSR hydration remains mismatch-free and CLS is prevented via staged `on-navigation` updates.
