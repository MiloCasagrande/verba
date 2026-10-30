# Over-The-Air (OTA) Distribution & Worker Runtime Specification

> **A language layer for your software. Words, everywhere.**

## 1. Overview & System Architecture

The Verba Over-The-Air (OTA) distribution layer enables web applications to deliver translation fixes, terminology updates, and copy revisions dynamically without rebuilding, redeploying, or re-testing container images and web application bundles.

The architecture separates the delivery pipeline into three distinct execution contexts:

```text
┌────────────────┐      Compile & Hash      ┌───────────────────────────┐
│   verba CLI    │ ───────────────────────► │ Static CDN / Edge Storage │
│ (verba manifest│                          │ (R2 / S3 / Cloudflare)    │
└────────────────┘                          └─────────────┬─────────────┘
                                                          │
                                     Background Fetch     │  Stale-While-Revalidate
                                                          ▼
┌───────────────────────────────────────────────────────────────────────────┐
│ Browser Environment                                                       │
│                                                                           │
│   ┌───────────────────────────────────────────────────────────────────┐   │
│   │ Web Worker / SharedWorker Thread                                  │   │
│   │                                                                   │   │
│   │  1. Check Cache Storage                                           │   │
│   │  2. Fetch manifest.json & Compare Hashes                          │   │
│   │  3. Download updated <locale>.<hash>.smo                          │   │
│   │  4. Validate SHA-256 checksum & 8-byte alignment                 │   │
│   │  5. Cache binary & Post Transferable ArrayBuffer                  │   │
│   └─────────────────────────────────┬─────────────────────────────────┘   │
│                                     │ Transferable (Zero-Copy)            │
│                                     ▼                                     │
│   ┌───────────────────────────────────────────────────────────────────┐   │
│   │ Main UI Thread                                                    │   │
│   │                                                                   │   │
│   │  1. Mounts synchronously with bundled fallback sMO (SSR-safe)     │   │
│   │  2. Listens for worker 'UPDATE' message                           │   │
│   │  3. Swaps VerbaRuntime instance in memory                         │   │
│   │  4. Reactively updates UI components (useVerba)                   │   │
│   └───────────────────────────────────────────────────────────────────┘   │
└───────────────────────────────────────────────────────────────────────────┘
```

---

## 2. CLI Manifest Generator (`verba manifest`)

### 2.1 Command Interface

```bash
# Generate CDN-ready bundles and manifest into dist/cdn
verba manifest --out dist/cdn --base-url "https://cdn.example.com/locales/"
```

### 2.2 Output Directory Structure

```text
dist/cdn/
├── manifest.json
├── en.7f83b165.smo
├── it.3a4b9c1d.smo
└── fr.c8d9e0f1.smo
```

### 2.3 Manifest Schema (`manifest.json`)

The manifest is an immutable JSON descriptor signed with content hashes:

```json
{
  "$schema": "https://verba.dev/schemas/manifest-v1.json",
  "version": 1,
  "generatedAt": "2026-10-30T12:00:00Z",
  "locales": {
    "en": {
      "file": "en.7f83b165.smo",
      "hash": "sha256-7f83b1657ff1fc53b92dc18148a1d65dfc2d4b1fa3d677284addd200126d9069",
      "size": 4096,
      "byteAlignment": 8
    },
    "it": {
      "file": "it.3a4b9c1d.smo",
      "hash": "sha256-3a4b9c1d89e0f1a2b3c4d5e6f7a8b9c0d1e2f3a4b5c6d7e8f9a0b1c2d3e4f5a6",
      "size": 4224,
      "byteAlignment": 8
    }
  }
}
```

---

## 3. Off-Main-Thread Worker Architecture (`@verba/worker`)

To ensure the main UI thread remains completely free of network I/O, binary validation, and cryptographic hash checks, all background synchronization runs inside a Web Worker.

### 3.1 Worker Message Protocol

Communication between the main thread and the worker utilizes a typed message envelope:

#### Main $\rightarrow$ Worker: `INIT`

```typescript
interface InitMessage {
  type: "INIT";
  locale: string;
  currentHash?: string;
  cdnBaseUrl: string;
  cacheTtlMs?: number; // default: 3600000 (1 hour)
}
```

#### Worker $\rightarrow$ Main: `UPDATE`

```typescript
interface UpdateMessage {
  type: "UPDATE";
  locale: string;
  hash: string;
  buffer: ArrayBuffer; // Transferred via postMessage(msg, [msg.buffer])
}
```

#### Worker $\rightarrow$ Main: `ERROR`

```typescript
interface ErrorMessage {
  type: "ERROR";
  locale: string;
  code: "NETWORK_FAILURE" | "INTEGRITY_MISMATCH" | "ALIGNMENT_ERROR";
  message: string;
}
```

### 3.2 Integrity & Alignment Verification

Before transferring the `ArrayBuffer` to the main thread, the worker executes mandatory verification:

1. **Magic Bytes Check**: Verifies that the first 4 bytes match `VERB` (`0x56 0x45 0x52 0x42`).
2. **Header Size & Alignment**: Asserts `byteLength >= 32` and `byteLength % 8 === 0`.
3. **Subresource Integrity (SRI)**: Computes `crypto.subtle.digest("SHA-256", buffer)` and compares it against the manifest entry hash.

If any check fails, the worker logs a warning, emits `ERROR`, discards the corrupt payload, and preserves the active in-memory catalog.

---

## 4. Stale-While-Revalidate Caching Lifecycle

The worker utilizes the standard browser `Cache` API (`caches.open('verba-ota-v1')`):

1. **Step 1 (Immediate Cache Check)**: On initial load, the worker queries local Cache Storage. If a valid cached `.smo` exists for the requested locale, it is immediately read and transferred to the main thread.
2. **Step 2 (Background Revalidation)**: In parallel, the worker fetches `manifest.json` with `cache: 'no-cache'` or conditional HTTP headers (`If-None-Match`).
3. **Step 3 (Delta Download)**: If the manifest's hash differs from the currently loaded hash, the worker downloads only the updated `.smo` file.
4. **Step 4 (Zero-Copy Transfer)**: The verified `ArrayBuffer` is written to Cache Storage, and its ownership is transferred to the main thread using:

   ```javascript
   self.postMessage({ type: "UPDATE", locale, hash, buffer }, [buffer]);
   ```

   Transferring the buffer detaches it from the worker thread, avoiding heap allocation and memory cloning.

---

## 5. Reactive Framework Integration (`@verba/react`)

### 5.1 `VerbaProvider` Architecture

```tsx
import React, { useEffect, useState, createContext, useContext } from "react";
import { VerbaRuntime } from "@verba/runtime";

interface VerbaContextValue {
  verba: VerbaRuntime;
  locale: string;
  isStale: boolean;
}

const VerbaContext = createContext<VerbaContextValue | null>(null);

export interface VerbaProviderProps {
  locale: string;
  initialBuffer: ArrayBuffer; // Bundled fallback binary (SSR safe)
  cdnBaseUrl?: string;
  workerUrl?: string;
  children: React.ReactNode;
}

export function VerbaProvider({
  locale,
  initialBuffer,
  cdnBaseUrl,
  workerUrl = "/verba-worker.js",
  children,
}: VerbaProviderProps) {
  const [runtime, setRuntime] = useState(
    () => new VerbaRuntime(initialBuffer, locale),
  );
  const [isStale, setIsStale] = useState(false);

  useEffect(() => {
    if (!cdnBaseUrl || typeof Worker === "undefined") return;

    const worker = new Worker(workerUrl);
    worker.postMessage({
      type: "INIT",
      locale,
      cdnBaseUrl,
    });

    worker.onmessage = (event: MessageEvent) => {
      const { type, buffer, locale: updateLocale } = event.data;
      if (type === "UPDATE" && updateLocale === locale) {
        // Hot-swap runtime instance with transferred zero-copy buffer
        setRuntime(new VerbaRuntime(buffer, locale));
        setIsStale(false);
      }
    };

    return () => worker.terminate();
  }, [locale, cdnBaseUrl, workerUrl]);

  return (
    <VerbaContext.Provider value={{ verba: runtime, locale, isStale }}>
      {children}
    </VerbaContext.Provider>
  );
}

export function useVerba() {
  const context = useContext(VerbaContext);
  if (!context) {
    throw new Error("useVerba must be used within a VerbaProvider");
  }
  return context;
}
```

---

## 6. SSR Hydration & Zero-Flicker Guarantees

In Server-Side Rendering (Next.js, Remix, Astro, SvelteKit, Nuxt):

1. **Server Phase**: The server renders HTML using the locally bundled `.smo` binary packaged inside the application container or server deployment.
2. **Client Hydration Phase**: The client boots with the **exact same** bundled `.smo` binary passed as `initialBuffer`. Because both server and client evaluate the exact same binary rules, number symbols, and CLDR bytecode, **zero hydration mismatch** occurs.
3. **Post-Hydration Hot-Swap**: Once hydration is complete, the background worker completes its revalidation. If a newer `.smo` binary is downloaded, the reactive provider hot-swaps the runtime instance, re-rendering only the components displaying updated text without a full page reload or layout shift.

---

## 7. Security & Network Considerations

1. **Content Security Policy (CSP)**:
   - Worker creation requires `worker-src 'self' blob:;`
   - CDN fetches require `connect-src 'self' https://<cdn-domain>;`
2. **Strict Subresource Integrity**: All downloads are checked against the SHA-256 hash published in `manifest.json`.
3. **Offline Resilience**: If the CDN is unreachable or offline, the worker quietly degrades without disrupting the user, and the app continues executing seamlessly with the bundled fallback.
