# Plan 024: Native Kotlin Runtime & Android Compose Reference

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:subagent-driven-development (recommended) or superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [ ]`) syntax for tracking.

**Goal:** Deliver a high-performance, zero-parser native Kotlin/JVM runtime (`runtime/kotlin`) and an Android Jetpack Compose reference application (`examples/android-app/`) demonstrating instant, zero-restart in-app locale switching with Ahead-of-Time compiled `sMO` binaries.

**Architecture:** Following Verba's Invariant 1 and Invariant 2, the Kotlin runtime provides direct, zero-deserialization memory mapping via `java.nio.ByteBuffer` with strict little-endian integer decoding and 8-byte alignment validation. An embedded, pure-Kotlin `XxHash64` implementation ensures exact hash parity with the Go compiler and other runtimes. Plural evaluation executes embedded CLDR 8-byte modulo rules (`[Type, Operand, Modulus, Min, Max]`) with zero external dependencies. A thread-safe `object Verba` registry backed by `AtomicReference<VerbaCatalog?>` allows mobile applications to switch active locales atomically at runtime without Activity destruction or lifecycle re-inflation.

**Tech Stack:** Kotlin 2.0+, Java 17+, Android Gradle Plugin 8.5+, Jetpack Compose, JUnit 5.

**Spec:** [`docs/designs/website_ecosystem_and_gettext_migration.md`](../designs/website_ecosystem_and_gettext_migration.md), [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md), and [`AGENTS.md`](../../AGENTS.md).

---

## Global Constraints

- **Zero-Parser Runtime (Invariant 1)**: The Kotlin runtime must NEVER parse `.po` files, text strings, or full CLDR database tables. All lookups and plural decisions read pre-compiled `sMO` binaries.
- **Binary Layout & Alignment (Invariant 2)**:
  - Header is strictly 32 bytes with magic bytes `VERB` (`0x56 0x45 0x52 0x42`).
  - Integer decoding MUST use `ByteOrder.LITTLE_ENDIAN`.
  - All sub-table offsets MUST align to 8 bytes (`offset % 8 == 0`).
- **Uncompressed Android Asset Mapping**: Android APK assets must be configured with `aaptOptions { noCompress "smo" }` to guarantee 8-byte page alignment for direct `FileChannel.map` access.
- **Fallback Invariant**: If no catalog is loaded or an entry is missing, `Verba.resolve()` returns `msgid` and `Verba.resolvePlural()` returns `msgid` (for count == 1) or `msgidPlural` (for count != 1).

---

## Status

- **Priority**: P1 (Core Runtime & Mobile)
- **Effort**: L (3–4 days)
- **Risk**: MEDIUM (Buffer alignment & memory-mapping nuances on Android)
- **Depends on**: `docs/plans/004-smo-golden-binary-fixture.md`, `docs/plans/009-cldr-bytecode-and-smo-compiler.md`
- **Category**: runtime
- **Planned at**: 2026-11-03

## Commands you will need

| Purpose                    | Command                                             | Expected on success          |
| :------------------------- | :-------------------------------------------------- | :--------------------------- |
| Build Kotlin runtime       | `./gradlew :runtime:kotlin:build`                   | jar created, exit 0          |
| Run Kotlin runtime tests   | `./gradlew :runtime:kotlin:test`                    | all JUnit tests pass, exit 0 |
| Run Android app unit tests | `./gradlew :examples:android-app:testDebugUnitTest` | tests pass, exit 0           |
| Lint markdown docs         | `npm run lint:md`                                   | exit 0, 0 issues             |

---

## Scope

**In scope**:

- `runtime/kotlin/`:
  - `build.gradle.kts`: Kotlin JVM library targeting Java 17.
  - `src/main/kotlin/dev/verba/XxHash64.kt`: Pure Kotlin xxHash64 implementation matching Go/C/Rust output.
  - `src/main/kotlin/dev/verba/CldrEvaluator.kt`: Pure Kotlin evaluation of 8-byte CLDR modulo bytecode records.
  - `src/main/kotlin/dev/verba/VerbaCatalog.kt`: Core binary reader wrapping `ByteBuffer`, validating header, hash table, string pool, and argument interpolation.
  - `src/main/kotlin/dev/verba/Verba.kt`: Thread-safe global catalog manager using `AtomicReference`.
  - `src/main/kotlin/dev/verba/Ergonomics.kt`: Global `_()`, `_c()`, and `_p()` package functions.
  - `src/test/kotlin/dev/verba/VerbaCatalogTest.kt`: Unit tests verifying resolution against golden `sMO` binaries.
- `examples/android-app/`:
  - `settings.gradle.kts` & `build.gradle.kts`: Jetpack Compose setup, `aaptOptions.noCompress "smo"`, local dependency on `runtime/kotlin`.
  - `src/main/assets/locales/en.smo`, `es.smo`, `ja.smo`: Ahead-of-Time compiled binaries.
  - `src/main/kotlin/dev/verba/example/MainActivity.kt`: Compose UI with language picker, dynamic counter, and instant reactive string updates without Activity restart.
  - `src/test/kotlin/dev/verba/example/LocaleSwitchTest.kt`: Instrumented/unit tests verifying zero-restart switching.
- `.github/workflows/ci.yml`: Added Kotlin runtime test step to GitHub Actions.

**Out of scope**:

- Remote Over-the-Air (OTA) binary downloading or background CDN polling (dropped per design review to maintain lean scope).
- iOS Kotlin Multiplatform (KMP) bindings (deferred to future roadmap).

---

## Implementation Steps

### Step 1: Kotlin Runtime Core & Hash Parity (`runtime/kotlin`)

- [ ] Create `runtime/kotlin/build.gradle.kts` configured for Kotlin 2.0+ JVM with JUnit 5.
- [ ] Implement `src/main/kotlin/dev/verba/XxHash64.kt`:
  - Matches 64-bit standard xxHash algorithm.
  - Validates seed 0 against golden strings and UTF-8 byte sequences.
- [ ] Implement `src/main/kotlin/dev/verba/CldrEvaluator.kt`:
  - Decodes 8-byte modulo rule record:
    - Byte 0: Rule Type (`0 = EXACT`, `1 = MODULO`).
    - Byte 1: Operand (`0 = n`, `1 = i`, `2 = v`, `3 = w`).
    - Bytes 2-3: Modulus (`uint16_le`).
    - Bytes 4-5: Min value (`uint16_le`).
    - Bytes 6-7: Max value (`uint16_le`).
  - Evaluates rules into CLDR categories (`0 = other`, `1 = one`, `2 = two`, `3 = few`, `4 = many`, `5 = zero`).
- [ ] Implement `src/main/kotlin/dev/verba/VerbaCatalog.kt`:
  - Validates 32-byte header:
    - Magic bytes: `VERB`.
    - Version: 1.
    - Endianness: Little-Endian (`ByteOrder.LITTLE_ENDIAN`).
    - Assert `stringPoolOffset % 8 == 0` and `hashTableOffset % 8 == 0`.
  - Implements binary hash search over `hashTableOffset`.
  - Resolves static strings directly from string pool.
  - Resolves parameterized messages with argument interpolation (`{var}`).
  - Resolves plural messages via `CldrEvaluator`.

### Step 2: Thread-Safe Singleton Registry & Ergonomics

- [ ] Implement `src/main/kotlin/dev/verba/Verba.kt`:

  ```kotlin
  package dev.verba

  import java.util.concurrent.atomic.AtomicReference

  object Verba {
      private val activeCatalog = AtomicReference<VerbaCatalog?>(null)

      fun setCatalog(catalog: VerbaCatalog) {
          activeCatalog.set(catalog)
      }

      fun getCatalog(): VerbaCatalog? = activeCatalog.get()

      fun resolve(msgid: String, context: String? = null, args: Map<String, Any?>? = null): String {
          return activeCatalog.get()?.resolve(msgid, context, args) ?: msgid
      }

      fun resolvePlural(msgid: String, msgidPlural: String, count: Long, context: String? = null, args: Map<String, Any?>? = null): String {
          return activeCatalog.get()?.resolvePlural(msgid, msgidPlural, count, context, args)
              ?: if (count == 1L) msgid else msgidPlural
      }
  }
  ```

- [ ] Implement `src/main/kotlin/dev/verba/Ergonomics.kt`:
  - Global `_()`, `_c()`, `_p()` top-level functions delegating to `Verba`.

### Step 3: Runtime Unit Tests (`runtime/kotlin/src/test`)

- [ ] Create `runtime/kotlin/src/test/kotlin/dev/verba/VerbaCatalogTest.kt`:
  - Loads golden binary fixture `fixtures/golden.smo`.
  - Verifies static string lookup ("hello_world" -> "Hello, World!").
  - Verifies contextual lookup (`context="cart"`, `msgid="checkout"`).
  - Verifies plural lookups across counts (0, 1, 2, 5, 21).
  - Verifies fallback semantics when catalog is null or entry is missing.

### Step 4: Jetpack Compose Android Reference App (`examples/android-app`)

- [ ] Configure `examples/android-app/app/build.gradle.kts`:
  - Enable Jetpack Compose.
  - Configure uncompressed `.smo` packaging:

    ```kotlin
    android {
        aaptOptions {
            noCompress("smo")
        }
    }
    ```

  - Add project dependency `implementation(project(":runtime:kotlin"))`.
- [ ] Create compiled binaries in `examples/android-app/app/src/main/assets/locales/`:
  - `en.smo`: English catalog.
  - `es.smo`: Spanish catalog.
  - `ja.smo`: Japanese catalog.
- [ ] Create `examples/android-app/app/src/main/kotlin/dev/verba/example/MainActivity.kt`:
  - Asset loader utility mapping asset directly into `ByteBuffer`:

    ```kotlin
    fun loadCatalogFromAssets(context: Context, locale: String): VerbaCatalog {
        context.assets.open("locales/$locale.smo").use { stream ->
            val bytes = stream.readBytes()
            return VerbaCatalog.fromBytes(bytes)
        }
    }
    ```

  - Jetpack Compose UI:
    - Language selector dropdown (`en`, `es`, `ja`). On selection, updates `Verba.setCatalog()` and a Compose state counter to trigger recomposition.
    - Item counter slider/buttons demonstrating dynamic plurals with `_p("%d item", "%d items", count)`.
    - Zero-restart verification: displays Activity instance ID to prove UI updates without Activity recreation.
- [ ] Create `examples/android-app/app/src/test/kotlin/dev/verba/example/ComposeLocalizationTest.kt`:
  - Tests instant switching and string resolution.

---

## Verification & Success Criteria

1. **Zero-Parser Verification**: The Kotlin runtime compiles and executes without importing XML or PO parsers.
2. **Hash Parity**: Pure Kotlin xxHash64 produces identical uint64 values as Go and C runtimes on all test vectors.
3. **8-Byte Alignment Check**: `VerbaCatalog` throws an `IllegalArgumentException` if any sub-table offset violates `offset % 8 == 0`.
4. **Instant In-App Locale Switching**: Changing locale updates all displayed strings immediately without restarting the Activity.
5. **Linting & Code Standards**: All code passes formatting and `npm run format:md && npm run lint:md` exits 0.
