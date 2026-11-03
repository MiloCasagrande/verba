# Plan 028: Guard Locale Fallback Chains Against Infinite Loops and Implement Fallback Traversal in C & Rust

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- runtime/go/runtime.go runtime/js/src/runtime.ts runtime/python/verba/runtime.py runtime/core/src/verba.c runtime/rust/src/lib.rs`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Denial-of-Service Prevention & Multi-Runtime Parity)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/027-harden-smo-bounds-checking-all-runtimes.md`
- **Category**: security
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Three defects exist in locale resolution and fallback chain traversal:

1. **Infinite Loop DoS**: In Go (`runtime/go/runtime.go:331-343`), JavaScript (`runtime/js/src/runtime.ts:451-487`), and Python (`runtime/python/verba/runtime.py:421-455`), `t()` follows `currentIdx = loc.FallbackIdx` in an unbounded loop. If a corrupted or maliciously crafted `.smo` binary contains a self-referential fallback (`FallbackIdx == 0`) or a cycle (`0 -> 1 -> 0`), looking up any missing key spins at 100% CPU forever.
2. **Missing Parent Fallback in C and Rust**: `runtime/core/src/verba.c` (lines 424, 723) and `runtime/rust/src/lib.rs` (lines 212, 248) hardcode `locales[0]` and never inspect `fallback_idx` at all, violating the 3-tier fallback pipeline specified in `docs/specs/core_architecture.md` Section 4.
3. **Ignored Multi-Catalog Map in Go and JS `Runtime`**: `runtime.Runtime` in Go (`runtime/go/runtime.go:463-469`) and `VerbaRuntime` in JS (`runtime/js/src/runtime.ts:546-563`) populate `catalogs[loc.ID] = cat` when multiple single-locale `.smo` files are loaded, but `T()` / `t()` only queries `r.primary` instead of looking up the requested locale in `catalogs` (whereas Python's `Verba.t` at `runtime/python/verba/runtime.py:559` correctly does `catalog = self._catalogs.get(effective_locale, self._primary)`).

## Current state

- `runtime/go/runtime.go` (lines 331–343, 463–469):

  ```go
   for currentIdx >= 0 && currentIdx < len(c.locales) {
    loc := &c.locales[currentIdx]
    entryOffset, entryType, found := c.binarySearchEntry(loc, h)
    if found {
     return c.resolveEntry(loc, entryOffset, entryType, opts.args)
    }
    if loc.FallbackIdx == 0xFFFF || int(loc.FallbackIdx) >= len(c.locales) {
     break
    }
    currentIdx = int(loc.FallbackIdx)
   }
  ```

- `runtime/js/src/runtime.ts` (lines 451–487, 546–563): Unbounded `while (currentIdx >= 0 && currentIdx < this.locales.length)` and `this.primary.t(id, args, resolvedOpts)`.
- `runtime/python/verba/runtime.py` (lines 421–455): Unbounded `while 0 <= current_idx < len(self.locales):`.
- `runtime/core/src/verba.c` (lines 723–731): Checks only `&cat->locales[0]`.
- `runtime/rust/src/lib.rs` (lines 248–255): Checks only `self.locales.first()`.

## Commands you will need

| Purpose                 | Command                                                             | Expected on success |
| :---------------------- | :------------------------------------------------------------------ | :------------------ |
| Go runtime tests        | `go test -v -race ./runtime/go/...`                                 | exit 0              |
| JS runtime build & test | `npm run --prefix runtime/js build && npm test --prefix runtime/js` | exit 0              |
| Python runtime tests    | `python3 -m unittest discover -s runtime/python/tests`              | exit 0              |
| C runtime tests         | `make -C runtime/core test && make -C runtime/core clean`           | exit 0              |
| Rust runtime tests      | `cargo test --manifest-path runtime/rust/Cargo.toml`                | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `runtime/go/runtime.go`
- `runtime/go/runtime_test.go`
- `runtime/js/src/runtime.ts`
- `runtime/js/test/runtime.test.ts`
- `runtime/python/verba/runtime.py`
- `runtime/python/tests/test_runtime.py`
- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `runtime/rust/src/lib.rs`
- `runtime/rust/tests/test_runtime.rs`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/**`

## Git workflow

- Branch: `advisor/028-locale-fallback-cycle-guard`
- Commit message style: conventional commits (`fix(runtime): bound locale fallback loops and add fallback chain support in C and Rust`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Bound fallback traversal and fix multi-catalog lookup in Go (`runtime/go/runtime.go`)

1. In `Catalog.T` (`runtime/go/runtime.go:331-343`), bound the loop to at most `len(c.locales)` hops and break immediately if `int(loc.FallbackIdx) == currentIdx`:

   ```go
   maxHops := len(c.locales)
   for hops := 0; hops < maxHops && currentIdx >= 0 && currentIdx < len(c.locales); hops++ {
    loc := &c.locales[currentIdx]
    entryOffset, entryType, found := c.binarySearchEntry(loc, h)
    if found {
     return c.resolveEntry(loc, entryOffset, entryType, opts.args)
    }
    if loc.FallbackIdx == 0xFFFF || int(loc.FallbackIdx) >= len(c.locales) || int(loc.FallbackIdx) == currentIdx {
     break
    }
    currentIdx = int(loc.FallbackIdx)
   }
   ```

2. Also add in-code fallback parameter interpolation in `Catalog.T` when a message misses all locales (matching JS/Python `_interpolate_fallback` and `docs/specs/core_architecture.md` Section 4.3).
3. In `Runtime.T` (`runtime/go/runtime.go:463-469`), inspect `options` for a `localeOption` (or use `r.defaultLocale`), look up the corresponding `*Catalog` in `r.catalogs[targetLocale]`, and delegate to that catalog if found (falling back to `r.primary`).

**Verify**: `go test -v -race ./runtime/go/...` $\rightarrow$ exits 0.

### Step 2: Bound fallback traversal and fix multi-catalog lookup in JS (`runtime/js/src/runtime.ts`) and Python (`runtime/python/verba/runtime.py`)

1. In `runtime/js/src/runtime.ts`:
   - In `Catalog.t` (line 451), add `for (let hops = 0; hops < this.locales.length && currentIdx >= 0 && currentIdx < this.locales.length; hops++)` and break if `loc.fallbackIdx === currentIdx`.
   - In `VerbaRuntime.t` (line 556), resolve `const targetCatalog = this.catalogs.get(effectiveLocale) ?? this.primary;` and call `targetCatalog.t(id, args, resolvedOpts)`.
2. In `runtime/python/verba/runtime.py`:
   - In `Catalog.t` (line 421), add `for _ in range(len(self.locales)):` and break if `loc_entry.fallback_idx == current_idx`.

**Verify**: `npm run --prefix runtime/js build && npm test --prefix runtime/js && python3 -m unittest discover -s runtime/python/tests` $\rightarrow$ exits 0.

### Step 3: Implement bounded `fallback_idx` traversal in C (`runtime/core/src/verba.c`) and Rust (`runtime/rust/src/lib.rs`)

1. In `runtime/core/src/verba.c`:
   - In both `verba_lookup` (line 424) and `verba_resolve_args` (line 723), loop through the locale chain starting at index `0` for at most `cat->locale_count` hops, advancing via `loc->fallback_idx` until found or `fallback_idx == 0xFFFF || fallback_idx >= cat->locale_count || fallback_idx == current_idx`.
2. In `runtime/rust/src/lib.rs`:
   - In both `Catalog::lookup` (line 212) and `Catalog::resolve` (line 248), iterate up to `self.locales.len()` hops starting from index `0` and following `loc.fallback_idx as usize`.

**Verify**: `make -C runtime/core test && make -C runtime/core clean && cargo test --manifest-path runtime/rust/Cargo.toml` $\rightarrow$ exits 0.

### Step 4: Add cyclic fallback and parent locale inheritance tests across all 5 runtimes

Add a test in each of the 5 runtimes (`runtime_test.go`, `runtime.test.ts`, `test_runtime.py`, `test_runtime.c`, `test_runtime.rs`) that mutates byte `56..58` (`fallback_idx` of locale 0 in `minimal.smo`) from `0xFFFF` to `0x0000` (a self-loop `0 -> 0`) and calls `t("missing_key")`, verifying that it terminates immediately and returns `"missing_key"` instead of hanging.

**Verify**: Run all 5 runtime test suites and `python3 tests/verify_isomorphism.py`.

## Test plan

- Cyclic fallback (`fallback_idx = 0`) termination test in Go, JS, Python, C, and Rust.
- Multi-catalog locale selection test in Go `Runtime` and JS `VerbaRuntime`.

## Done criteria

- [ ] Cyclic `fallback_idx = 0` test exists and passes in under 10ms in Go, JS, Python, C, and Rust
- [ ] C and Rust traverse valid parent `fallback_idx` chains
- [ ] Go `Runtime.T` and JS `VerbaRuntime.t` resolve locales across multiple loaded `Catalog` instances
- [ ] `python3 tests/verify_isomorphism.py` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if any runtime test hangs or exceeds 1 second during fallback resolution.

## Maintenance notes

- When multi-locale `.smo` bundles are compiled (Plan 032), parent fallback chains are guaranteed to be DAGs at compile time, while runtime readers remain protected against cyclic binaries via the `hops < len(locales)` guard.
