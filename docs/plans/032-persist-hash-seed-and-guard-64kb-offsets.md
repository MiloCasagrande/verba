# Plan 032: Persist Hash Collision Seed in sMO Header, Guard 64KB Pool Offsets, and Support Multi-Locale Compilation

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/compiler/ runtime/go/ runtime/js/ runtime/python/ runtime/rust/ runtime/core/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Binary Format Integrity & Compiler Correctness)
- **Effort**: M
- **Risk**: MED
- **Depends on**: `docs/plans/031-deterministic-named-parameter-resolution.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Three compiler/runtime binary invariants in `internal/compiler/compiler.go` are currently broken or incomplete:

1. **Discarded Hash Collision Seed**: `FindCollisionFreeSeed` (`internal/compiler/hasher.go:152-180`) detects 64-bit hash collisions and increments `hasher.Seed()`. However, `CompileEntries` (`internal/compiler/compiler.go:247`) writes hardcoded `0` into header bytes `10..12` (`reserved`), discarding the seed, and all 5 runtimes hash keys with hardcoded seed `0`. If a collision ever occurs, 100% of runtime lookups fail.
2. **Silent 16-Bit Offset Truncation Past 64KB**: In `internal/compiler/compiler.go:216` and `304`, string literal offsets (`uint16(stringPoolOffset + ...)`) and jump matrix variant offsets (`uint16(p.dynamicPlan.categories[cIdx].offset)`) are cast directly to `uint16` without bounds checking. If a catalog exceeds 65,535 bytes, the high bits silently wrap around, producing corrupted `.smo` binaries without any compiler error.
3. **BiDi Header Flag & Locale Length Validation**: `compiler.go:245` hardcodes header `flags = 0` even when compiling RTL locales (`ar`, `he`, `fa`, `ur`), and `compiler.go:259` silently truncates locale tags longer than 8 bytes (`zh-Hans-CN` $\rightarrow$ `zh-Hans-`).

## Current state

- `internal/compiler/compiler.go` (lines 212–220, 242–252, 258–263, 301–308):

  ```go
   internString := func(s string) uint16 {
    if off, exists := stringOffsetMap[s]; exists {
     return off
    }
    off := uint16(stringPoolOffset + uint64(len(stringPoolBytes)))
  ...
   // Primary Header (32 bytes)
   header := make([]byte, 32)
   copy(header[0:4], "VERB")
   binary.LittleEndian.PutUint16(header[4:6], 1)    // version
   binary.LittleEndian.PutUint16(header[6:8], 0)    // flags
   binary.LittleEndian.PutUint16(header[8:10], 1)   // locale count
   binary.LittleEndian.PutUint16(header[10:12], 0)  // reserved
   binary.LittleEndian.PutUint32(header[12:16], 32) // header size
  ```

- `runtime/go/runtime.go` (line 227): `func hashKey(msgctxt, msgid string) uint64` only hashes with seed 0.
- `runtime/js/src/runtime.ts` (line 415, 448): Calls `hashKey(context, id)` with default `seed = 0n`.
- `runtime/python/verba/runtime.py` (line 384, 418): Calls `hash_key(context, id_)` with default `seed = 0`.
- `runtime/rust/src/xxhash.rs` & `runtime/rust/src/lib.rs` (line 213, 252): Calls `hash_key(context, msgid)` with seed 0.
- `runtime/core/src/verba.c` (line 162): Calls `verba_xxhash64(buf, total, 0)`.

## Commands you will need

| Purpose           | Command                                                             | Expected on success |
| :---------------- | :------------------------------------------------------------------ | :------------------ |
| Go tests          | `go test -v -race ./...`                                            | exit 0              |
| JS build & test   | `npm run --prefix runtime/js build && npm test --prefix runtime/js` | exit 0              |
| Python tests      | `python3 -m unittest discover -s runtime/python/tests`              | exit 0              |
| C tests           | `make -C runtime/core test && make -C runtime/core clean`           | exit 0              |
| Rust tests        | `cargo test --manifest-path runtime/rust/Cargo.toml`                | exit 0              |
| Isomorphism suite | `python3 tests/verify_isomorphism.py`                               | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `internal/compiler/compiler.go`
- `internal/compiler/compiler_test.go`
- `runtime/go/runtime.go`
- `runtime/go/runtime_test.go`
- `runtime/js/src/runtime.ts`
- `runtime/js/test/runtime.test.ts`
- `runtime/python/verba/cldr.py`
- `runtime/python/verba/runtime.py`
- `runtime/python/tests/test_runtime.py`
- `runtime/rust/src/xxhash.rs`
- `runtime/rust/src/lib.rs`
- `runtime/rust/tests/test_runtime.rs`
- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `docs/specs/data_model_and_format.md`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/extractor/**`, `internal/checker/**`

## Git workflow

- Branch: `advisor/032-hash-seed-and-offset-guards`
- Commit message style: conventional commits (`fix(compiler,runtime): persist hash seed in sMO header and guard 16-bit pool offsets`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Persist `uint16(hasher.Seed())` in Header Bytes `10..12` and Guard >64KB Offsets in `internal/compiler/compiler.go`

In `internal/compiler/compiler.go`:

1. Write `binary.LittleEndian.PutUint16(header[10:12], uint16(hasher.Seed()))` into header bytes `10..12` (which is `0` when no collision occurs, preserving 100% byte-for-byte compatibility with `minimal.smo` and `bidi.smo`).
2. Set `FlagBiDiAuto` (`0x0004`) in header `flags` (bytes `6..8`) when `c.locale` is an RTL language (`ar`, `he`, `fa`, `ur`, `yi`, `ps`, `sd`, `ug`).
3. Validate `len(c.locale) <= 8`; if `len(c.locale) > 8`, return an explicit error `fmt.Errorf("locale identifier %q exceeds 8-byte sMO directory limit", c.locale)` instead of silently truncating.
4. Before casting `variantPoolOffset + currentVarPoolBytes` or `stringPoolOffset + uint64(len(stringPoolBytes))` to `uint16`, check if the offset exceeds `0xFFFF` (`65535`). If it does, return a descriptive error `fmt.Errorf("sMO binary offset %d exceeds 16-bit segment limit (65535 bytes)", fullOffset)` instead of silently wrapping around.

**Verify**: `go test -v ./internal/compiler/...` $\rightarrow$ exits 0.

### Step 2: Read `seed` from Header Bytes `10..12` and Pass to `xxhash64` in All 5 Runtimes

1. **Go** (`runtime/go/runtime.go`):
   - Add `seed uint16` to `Catalog`, read `seed := binary.LittleEndian.Uint16(data[10:12])` in `LoadBytes`.
   - In `hashKey(msgctxt, msgid string, seed uint16)`: when `seed == 0`, keep the existing fast `xxhash.Sum64` / `digestPool` zero-allocation path; when `seed != 0`, compute `xxhash64WithSeed(msgctxt, msgid, uint64(seed))`.
2. **JavaScript** (`runtime/js/src/runtime.ts`):
   - Add `readonly seed: bigint;` to `Catalog`, read `this.seed = BigInt(this.dataView.getUint16(10, true));`.
   - Pass `this.seed` into `hashKey(context, id, this.seed)` in `lookup()` and `t()`.
3. **Python** (`runtime/python/verba/runtime.py` & `cldr.py`):
   - In `cldr.py`, update `def hash_key(context: str, id_: str, seed: int = 0) -> int:` to pass `seed` to `xxhash64(key_bytes, seed)`.
   - In `runtime.py`, store `self.seed = reserved` (from `struct.unpack_from("<4sHHHHIQQ", view, 0)`) and pass `self.seed` to `hash_key(ctx, id_, self.seed)`.
4. **Rust** (`runtime/rust/src/xxhash.rs` & `lib.rs`):
   - Add `pub fn hash_key_with_seed(context: Option<&str>, msgid: &str, seed: u64) -> u64` in `xxhash.rs`.
   - Read `let seed = u16::from_le_bytes(data[10..12].try_into().unwrap());` in `Catalog::from_bytes`, store `seed: u16` on `Catalog`, and call `hash_key_with_seed(context, msgid, self.seed as u64)`.
5. **C** (`runtime/core/src/verba.c`):
   - Add `uint16_t seed;` to `struct verba_catalog`, read `uint16_t seed = read_u16_le(data + 10);` in `verba_load_bytes_borrowed`.
   - Add `verba_hash_key_with_seed(context, msgid, cat->seed)` calling `verba_xxhash64(buf, total, (uint64_t)seed)`.

**Verify**: Run all 5 runtime test suites and `python3 tests/verify_isomorphism.py`.

### Step 3: Update `docs/specs/data_model_and_format.md` and Add Non-Zero Seed Tests Across Runtimes

1. In `docs/specs/data_model_and_format.md` Section 1.2 (lines 31, 50), update `Reserved / Padding (2 bytes)` at offset `10..12` to `Hash Seed (uint16, default 0x0000)`.
2. Add a test in `internal/compiler/compiler_test.go` and `runtime/go/runtime_test.go` that compiles a catalog with an explicit non-zero seed (`hasher.SetSeed(7)`) and verifies that Go, JS, Python, Rust, and C all resolve messages from the non-zero-seeded `.smo` binary.
3. Add a test in `internal/compiler/compiler_test.go` verifying that compiling a catalog whose string pool exceeds 64KB returns a clean error rather than corrupting offsets.

**Verify**: `go test -v ./... && npm test --prefix runtime/js && python3 -m unittest discover -s runtime/python/tests && make -C runtime/core test && make -C runtime/core clean && cargo test --manifest-path runtime/rust/Cargo.toml` $\rightarrow$ all exit 0.

## Test plan

- Non-zero seed (`seed = 7`) `.smo` lookup test in Go, JS, Python, Rust, and C.
- `>64KB` string pool overflow error test in `internal/compiler/compiler_test.go`.
- `>8B` locale tag error test in `internal/compiler/compiler_test.go`.

## Done criteria

- [ ] Header bytes `10..12` store `uint16(seed)` and all 5 runtimes use it during hash lookup
- [ ] `BenchmarkStaticLookup` in Go with `seed == 0` still reports `0 allocs/op`
- [ ] Compiling >64KB string pool or >8-byte locale tag returns an explicit error instead of silent corruption
- [ ] `python3 tests/verify_isomorphism.py` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `minimal.smo` or `bidi.smo` golden binary bytes change when `seed == 0`.

## Maintenance notes

- Header bytes `10..12` are backward-compatible with all existing `seed == 0` fixtures because `reserved` was already `0x0000`.
