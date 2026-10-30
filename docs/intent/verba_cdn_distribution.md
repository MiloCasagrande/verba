# Confirmed Statement of Intent: Verba CDN Distribution & Worker Runtime

> **A language layer for your software. Words, everywhere.**

## Date

2026-10-30

## Statement of Intent

- **Outcome:** A lightweight Over-The-Air (OTA) distribution extension for Verba consisting of:
  1. A CLI manifest generator (`verba manifest`) that compiles, content-hashes, and outputs versioned `.smo` binaries alongside a CDN-ready JSON manifest with asymmetric cryptographic signing (Ed25519 or GnuPG / OpenPGP detached signatures).
  2. An off-main-thread browser Web Worker loader utilizing a stale-while-revalidate pattern with bundled local fallbacks, verifying signatures and public keys (including `keys.openpgp.org` / WKD) off the main thread.
  3. Reactive framework bindings (e.g., React `useVerba()`) that manage worker communication, safe memory handoff, and UI re-renders with staged updates to prevent Cumulative Layout Shift (CLS).
- **User:** Full-stack and frontend web developers who need to ship translation fixes and copy updates live to users without rebuilding or redeploying the web application.
- **Why now:** Transifex Native demonstrates the high commercial demand for OTA copy delivery, but Verba can deliver it with zero runtime parsers, zero main-thread I/O or jank, zero hydration flickers, and zero vendor lock-in.
- **Success:** Running `verba manifest` emits content-hashed `.smo` bundles and an immutable CDN manifest; the web app renders immediately using bundled local translations, while a background Web Worker revalidates against the CDN and transfers the updated `ArrayBuffer` to reactively hot-swap UI strings.
- **Constraint:** Zero main-thread network blocking or parsing; all CDN network fetching, hash verification, and binary caching must run off-main-thread in a Web Worker / SharedWorker; strict 8-byte binary alignment invariants for `sMO` must be preserved.
- **Out of scope (for this phase):** Full cloud CI/CD synchronization daemons, hosted SaaS platforms, and the in-browser visual translation inspector (recorded for the subsequent phase).
