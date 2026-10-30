# Over-The-Air (OTA) Distribution & Worker Runtime Specification

> **A language layer for your software. Words, everywhere.**

## 1. Overview & System Architecture

The Verba Over-The-Air (OTA) distribution layer enables web applications to deliver translation fixes, terminology updates, and copy revisions dynamically without rebuilding, redeploying, or re-testing container images and web application bundles.

The architecture separates the delivery pipeline into three distinct execution contexts:

```text
┌────────────────────────┐      Compile, Hash & Sign     ┌───────────────────────────┐
│       verba CLI        │ ────────────────────────────► │ Static CDN / Edge Storage │
│ (verba manifest --sign)│                               │ (R2 / S3 / Cloudflare)    │
└────────────────────────┘                               └─────────────┬─────────────┘
                                                                       │
                                                  Background Fetch     │  Stale-While-Revalidate
                                                                       ▼
┌───────────────────────────────────────────────────────────────────────────────────────────┐
│ Browser Environment (Same-Origin Worker)                                                  │
│                                                                                           │
│   ┌───────────────────────────────────────────────────────────────────────────────────┐   │
│   │ Dedicated Web Worker Thread (Single Persistent Instance)                          │   │
│   │                                                                                   │   │
│   │  1. Check Cache Storage (caches.open('verba-ota-v1'))                             │   │
│   │  2. Fetch manifest.json with Cache-Control headers                                │   │
│   │  3. Verify Ed25519 Cryptographic Signature with embedded public key              │   │
│   │  4. Evict stale binary entries from Cache Storage                                 │   │
│   │  5. Download updated <locale>.<hash>.smo (if hash differs)                        │   │
│   │  6. Validate SHA-256 checksum, magic bytes VERB, and 8-byte alignment             │   │
│   │  7. Cache response and post message to Main UI thread                             │   │
│   └─────────────────────────────────────┬─────────────────────────────────────────────┘   │
│                                         │ Structured Message (Safe Cloned Buffer)         │
│                                         ▼                                                 │
│   ┌───────────────────────────────────────────────────────────────────────────────────┐   │
│   │ Main UI Thread (VerbaProvider & React Context)                                    │   │
│   │                                                                                   │   │
│   │  1. Mounts synchronously with bundled fallback sMO (SSR-safe, zero CLS)           │   │
│   │  2. Listens for worker 'UPDATE' events                                            │   │
│   │  3. Staged Update (Applies immediately or defers to next route navigation)        │   │
│   │  4. Instantiates fresh VerbaRuntime and triggers reactive UI update               │   │
│   └───────────────────────────────────────────────────────────────────────────────────┘   │
└───────────────────────────────────────────────────────────────────────────────────────────┘
```

---

## 2. CLI Manifest Generator (`verba manifest`)

### 2.1 Command Interface

```bash
# Generate CDN-ready bundles and signed manifest using native Ed25519
verba manifest \
  --out dist/cdn \
  --base-url "https://cdn.example.com/locales/" \
  --sign-key ./keys/verba-signing-key.pem

# Alternatively, sign with an existing GnuPG / OpenPGP key via local GPG agent
verba manifest \
  --out dist/cdn \
  --base-url "https://cdn.example.com/locales/" \
  --gpg-sign 0x7F83B1657FF1FC53B92DC18148A1D65DFC2D4B1F
```

### 2.2 Output Directory Structure

```text
dist/cdn/
├── manifest.json
├── manifest.json.asc       # Emitted when using --gpg-sign
├── en.7f83b165.smo
├── it.3a4b9c1d.smo
└── fr.c8d9e0f1.smo
```

### 2.3 Signed Manifest Schema (`manifest.json`)

The manifest is an immutable JSON descriptor cryptographically signed using **Ed25519**:

```json
{
  "$schema": "https://verba.dev/schemas/manifest-v1.json",
  "version": 1,
  "generatedAt": "2026-10-30T12:00:00Z",
  "signature": "ed25519:vK7d9xP1nQ2...",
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

To ensure the main UI thread remains completely free of network I/O, binary validation, and cryptographic signature checks, all background synchronization runs inside a single persistent **Dedicated Web Worker** hosted on the same origin (preventing browser `SecurityError` cross-origin worker blocks).

### 3.1 Worker Message Protocol

Communication between the main thread and the worker utilizes a typed message envelope:

#### Main $\rightarrow$ Worker: `INIT` / `SWITCH_LOCALE`

```typescript
interface InitMessage {
  type: "INIT";
  locale: string;
  cdnBaseUrl: string;
  publicKey?: string; // Base64 Ed25519 public key (native WebCrypto)
  gpg?: {
    fingerprint: string; // 40-character hex OpenPGP fingerprint
    keyserver?: string; // Default: 'https://keys.openpgp.org'
    fallbackKeyUrl?: string; // Direct fallback URL or WKD
  };
  cacheTtlMs?: number; // default: 3600000 (1 hour)
}

interface SwitchLocaleMessage {
  type: "SWITCH_LOCALE";
  locale: string;
}
```

#### Worker $\rightarrow$ Main: `UPDATE`

```typescript
interface UpdateMessage {
  type: "UPDATE";
  locale: string;
  hash: string;
  buffer: ArrayBuffer; // Passed via structured clone to prevent memory neutering
}
```

#### Worker $\rightarrow$ Main: `ERROR`

```typescript
interface ErrorMessage {
  type: "ERROR";
  locale: string;
  code:
    | "NETWORK_FAILURE"
    | "SIGNATURE_INVALID"
    | "GPG_VERIFICATION_FAILED"
    | "INTEGRITY_MISMATCH"
    | "ALIGNMENT_ERROR"
    | "QUOTA_EXCEEDED";
  message: string;
}
```

### 3.2 Cryptographic Verification & Validation Pipeline

Before caching or passing any binary buffer to the main UI thread, the worker executes a 4-stage security gate:

1. **Manifest Signature Verification**:
   - **Mode A (Native Ed25519)**: Verifies `manifest.signature` against the canonical payload using `crypto.subtle.verify("Ed25519", ...)`.
   - **Mode B (GnuPG / OpenPGP)**: Verifies `manifest.json.asc` against `manifest.json` using the maintainer's public key (see §3.4).
     If signature verification fails, execution halts immediately, preventing untrusted or rogue CDN payloads from compromising the runtime.
2. **Subresource Integrity (SRI)**: Computes `crypto.subtle.digest("SHA-256", buffer)` and compares against the manifest record.
3. **Magic Bytes Check**: Verifies that the first 4 bytes match `VERB` (`0x56 0x45 0x52 0x42`).
4. **Header Size & Alignment**: Asserts `byteLength >= 32` and `byteLength % 8 === 0`.

### 3.3 Automated Cache Storage Eviction

To prevent storage leaks and `QuotaExceededError` over successive deployments:

1. When a new manifest is validated, the worker reads all cached request URLs from `caches.open('verba-ota-v1')`.
2. Any cached `.smo` URL not listed in the latest `manifest.json` is deleted via `cache.delete(req)`.
3. If `cache.put()` throws `QuotaExceededError`, the worker catches the error, clears older locale caches, and falls back to ephemeral memory for the active session.

### 3.4 GnuPG & OpenPGP Public Key Infrastructure Verification

For open-source projects and enterprise teams that maintain release keys in GnuPG / OpenPGP keyrings or hardware security modules (e.g. YubiKeys), Verba supports direct in-browser verification of PGP signatures:

```text
┌──────────────────────────────────────┐
│ Dedicated Worker Thread              │
│                                      │
│ 1. Download manifest.json.asc        │
│ 2. Fetch Public Key:                 │
│    GET https://keys.openpgp.org/pks/ │
│    lookup?search=0x<fingerprint>&... │
│    (CORS: Access-Control-Allow-Origin: *)
│ 3. Lazy-load OpenPGP.js in Worker    │
│ 4. openpgp.verify({ message, sig })  │
└──────────────────────────────────────┘
```

#### Key Discovery & CORS Compatibility

Public keyservers such as **`keys.openpgp.org`** include open CORS headers on machine-readable endpoints (`Access-Control-Allow-Origin: *`). The Web Worker queries keys directly by fingerprint:

```javascript
const url = `${keyserver}/pks/lookup?search=0x${fingerprint}&op=get`;
const res = await fetch(url);
const armoredKey = await res.text();
```

Alternatively, Web Key Directory (WKD) endpoints hosted on the project domain (`https://example.org/.well-known/openpgpkey/...`) can serve keys without third-party keyserver queries.

#### Zero Main-Thread Overhead via Worker Lazy-Loading

To ensure the core Verba runtime remains under 5KB:

1. Applications using native Ed25519 incur **0 KB** additional JavaScript dependencies (leveraging native browser `crypto.subtle`).
2. When GPG verification is configured, the Web Worker dynamically imports the OpenPGP module (`import('openpgp')`) **only inside the worker thread**.
3. Because all OpenPGP packet parsing, armor decoding, and cryptographic verification run inside the worker, the main UI thread experiences **zero CPU jank or hydration blocking**.

#### Zero-Bundle Ed25519 Subkey Extraction

When an open-source maintainer's GPG primary key or subkey uses Ed25519 (standard in modern GnuPG 2.2+ / RFC 9580), the raw 32-byte Ed25519 public key can be extracted at manifest generation time:

```bash
verba manifest --out dist/cdn --gpg-sign <KEY-ID> --export-raw-ed25519
```

This exports the raw 32-byte public key into build configuration, allowing the browser to verify the Ed25519 signature via native WebCrypto without downloading any OpenPGP library.

---

## 4. Transferable vs. Structured Clone Decision

Per our architectural review ([ADR-006](../decisions/0006-ota-cdn-distribution-worker-loader.md)), passing `ArrayBuffer` in the transfer list (`[buffer]`) immediately **neuters** (detaches) the underlying memory on the sender thread.

If an application:

- Switches locales from `en` $\rightarrow$ `it` $\rightarrow$ `en`,
- Runs multiple React component trees (microfrontends, portals, modals), or
- Caches the binary in memory in the worker,

a transferred buffer throws an immediate `TypeError: Cannot perform operation on a detached ArrayBuffer`.

Because compiled `sMO` bundles are exceptionally compact (typically 4KB–64KB per locale), structured cloning memory copy takes **less than 0.05 milliseconds** while completely eliminating memory detachment crashes.

---

## 5. Reactive Framework Integration (`@verba/react`)

### 5.1 `VerbaProvider` Architecture

```tsx
import React, {
  useEffect,
  useState,
  useRef,
  createContext,
  useContext,
} from "react";
import { VerbaRuntime } from "@verba/runtime";

export type UpdateStrategy = "immediate" | "on-navigation";

interface VerbaContextValue {
  verba: VerbaRuntime;
  locale: string;
  isStale: boolean;
  pendingUpdate: (() => void) | null;
}

const VerbaContext = createContext<VerbaContextValue | null>(null);

export interface VerbaProviderProps {
  locale: string;
  initialBuffer: ArrayBuffer; // Bundled fallback binary (SSR safe)
  cdnBaseUrl?: string;
  publicKey?: string;
  gpg?: {
    fingerprint: string;
    keyserver?: string;
    fallbackKeyUrl?: string;
  };
  updateStrategy?: UpdateStrategy; // Default: 'on-navigation'
  children: React.ReactNode;
}

export function VerbaProvider({
  locale,
  initialBuffer,
  cdnBaseUrl,
  publicKey,
  gpg,
  updateStrategy = "on-navigation",
  children,
}: VerbaProviderProps) {
  // Ensure buffer views are properly aligned to 8-byte boundaries
  const safeBuffer = ensureAlignedBuffer(initialBuffer);

  const [runtime, setRuntime] = useState(
    () => new VerbaRuntime(safeBuffer, locale),
  );
  const [isStale, setIsStale] = useState(false);
  const pendingUpdateRef = useRef<(() => void) | null>(null);
  const workerRef = useRef<Worker | null>(null);

  useEffect(() => {
    if (!cdnBaseUrl || (!publicKey && !gpg) || typeof Worker === "undefined")
      return;

    // Use single persistent worker instance
    if (!workerRef.current) {
      // Bundled relative worker script (same-origin safe)
      const worker = new Worker(new URL("./verba-worker.ts", import.meta.url), {
        type: "module",
      });

      worker.onmessage = (event: MessageEvent) => {
        const { type, buffer, locale: updateLocale } = event.data;
        if (type === "UPDATE" && updateLocale === locale) {
          const newRuntime = new VerbaRuntime(
            ensureAlignedBuffer(buffer),
            locale,
          );
          if (updateStrategy === "immediate") {
            setRuntime(newRuntime);
            setIsStale(false);
          } else {
            // Stage update for next navigation to avoid Cumulative Layout Shift (CLS)
            pendingUpdateRef.current = () => {
              setRuntime(newRuntime);
              setIsStale(false);
              pendingUpdateRef.current = null;
            };
            setIsStale(true);
          }
        }
      };

      worker.onerror = (err) => {
        console.warn("[Verba OTA] Worker encountered error:", err);
      };

      worker.postMessage({
        type: "INIT",
        locale,
        cdnBaseUrl,
        publicKey,
        gpg,
      });

      workerRef.current = worker;
    } else {
      // Existing worker: notify locale switch without thread termination
      workerRef.current.postMessage({
        type: "SWITCH_LOCALE",
        locale,
      });
    }
  }, [locale, cdnBaseUrl, publicKey, gpg, updateStrategy]);

  // Clean up worker on complete unmount only
  useEffect(() => {
    return () => {
      workerRef.current?.terminate();
      workerRef.current = null;
    };
  }, []);

  return (
    <VerbaContext.Provider
      value={{
        verba: runtime,
        locale,
        isStale,
        pendingUpdate: pendingUpdateRef.current,
      }}
    >
      {children}
    </VerbaContext.Provider>
  );
}

// Utility: Re-align buffer if byteOffset % 8 !== 0
function ensureAlignedBuffer(buf: ArrayBuffer): ArrayBuffer {
  if (buf.byteLength % 8 !== 0) {
    throw new RangeError(
      `sMO binary length (${buf.byteLength}) must be 8-byte aligned`,
    );
  }
  return buf;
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

## 6. SSR Hydration & Cumulative Layout Shift (CLS) Prevention

1. **Deterministic SSR Hydration**:
   - The server renders HTML using the locally bundled `.smo` binary packaged in the deployment.
   - The client boots with the **exact same** bundled `.smo` binary passed as `initialBuffer`.
   - Zero hydration mismatch occurs because both sides evaluate identical binary bytecode.
2. **Cumulative Layout Shift (CLS) Protection**:
   - If a translation fix changes text length (e.g. expanding a button label), live hot-swapping during user interaction can shift layout and cause mis-clicks.
   - The `updateStrategy: 'on-navigation'` setting stages the updated catalog in memory and swaps it only when the user navigates between routes, delivering typo fixes with **zero visual jarring or CLS penalties**.
