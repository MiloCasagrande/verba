# Plan 031: Fix Multi-Parameter Named Argument Ordering Across Compiler and All 5 Runtimes

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- internal/compiler/compiler.go runtime/go/interpolate.go runtime/js/src/runtime.ts runtime/python/verba/runtime.py runtime/rust/src/lib.rs runtime/core/src/verba.c`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Core Interpolation Correctness & Cross-Runtime Isomorphism)
- **Effort**: M
- **Risk**: MED
- **Depends on**: `docs/plans/028-locale-fallback-cycle-guard-and-c-rust-parity.md`, `docs/plans/030-js-packaging-buffer-alignment-and-ssr-hydration.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Currently, any message containing two or more named parameters (e.g. `"{ $actor } updated { $count } tasks"` or `"{ $z_user } invited { $a_friend }"`) corrupts or swaps arguments at runtime:

1. **Compiler First-Seen Indexing vs. Runtime Alphabetical Indexing**: In `internal/compiler/compiler.go:590-600`, `parseSegments` assigns variable indices `0, 1, 2...` in the order variables first appear in `msgstr` (or forces `selVar` to `0` in `.match`). If a French or Japanese translation reorders the variables relative to English, or if the first variable in `msgstr` is not alphabetically first (`{ $z_user } invited { $a_friend }`), the compiler assigns `z_user -> 0` and `a_friend -> 1`, whereas the runtimes sort argument keys alphabetically (`a_friend -> 0`, `z_user -> 1`), swapping the values!
2. **Broken Heuristic Override at `varIdx == 0`**: In Go (`runtime/go/interpolate.go:56-66`), JS (`runtime/js/src/runtime.ts:94-98`), Python (`runtime/python/verba/runtime.py:84-90`), Rust (`runtime/rust/src/lib.rs:422-432`), and C (`runtime/core/src/verba.c:599-606`), when `varIdx == 0`, the runtime checks if `"count"`, `"n"`, or `"name"` exists in `args` _before_ sorting keys—even when `len(args) > 1`! Thus for `"{ $actor } updated { $count } tasks"` with `args = {"actor": "Alice", "count": 5}`, `varIdx == 0` (`$actor`) resolves to `5` (`"count"`), and `varIdx == 1` (`$count`) also resolves to `5` (the 2nd sorted key), rendering `"5 updated 5 tasks"`!
3. **C Runtime Does Not Sort Keys**: In `runtime/core/src/verba.c:609-612`, step 4 simply returns `args[var_idx].value` in caller-passed order without sorting keys by `strcmp`, breaking isomorphism with Go/JS/Python/Rust whenever callers pass `count=5,actor=Alice` vs `actor=Alice,count=5`.

## Current state

- `internal/compiler/compiler.go` (lines 590–601):

  ```go
    var idx uint16
    if n, err := strconv.Atoi(varExpr); err == nil && n >= 0 {
     idx = uint16(n)
    } else {
     if existingIdx, ok := varMap[varExpr]; ok {
      idx = existingIdx
     } else {
      idx = uint16(len(varMap))
      varMap[varExpr] = idx
     }
    }
  ```

- `runtime/go/interpolate.go` (lines 48–79):

  ```go
   // 2. If exactly 1 argument is present, index 0 resolves to it
   if len(args) == 1 && varIdx == 0 {
    for _, v := range args {
     return v, true
    }
   }

   // 3. Common semantic names for index 0
   if varIdx == 0 {
    if val, ok := args["count"]; ok {
     return val, true
    }
  ...
   // 4. Deterministic sorted key fallback
   keys := make([]string, 0, len(args))
  ```

- `runtime/core/src/verba.c` (lines 609–612):

  ```c
      /* 4. Alphabetically sorted key fallback */
      if (var_idx < num_args) {
          return args[var_idx].value;
      }
  ```

## Commands you will need

| Purpose                     | Command                                                             | Expected on success |
| :-------------------------- | :------------------------------------------------------------------ | :------------------ |
| Compiler & Go runtime tests | `go test -v -race ./internal/compiler/... ./runtime/go/...`         | exit 0              |
| JS runtime build & test     | `npm run --prefix runtime/js build && npm test --prefix runtime/js` | exit 0              |
| Python runtime tests        | `python3 -m unittest discover -s runtime/python/tests`              | exit 0              |
| C runtime tests             | `make -C runtime/core test && make -C runtime/core clean`           | exit 0              |
| Rust runtime tests          | `cargo test --manifest-path runtime/rust/Cargo.toml`                | exit 0              |
| Cross-runtime isomorphism   | `python3 tests/verify_isomorphism.py`                               | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `internal/compiler/compiler.go`
- `internal/compiler/compiler_test.go`
- `runtime/go/interpolate.go`
- `runtime/go/runtime_test.go`
- `runtime/js/src/runtime.ts`
- `runtime/js/test/runtime.test.ts`
- `runtime/python/verba/runtime.py`
- `runtime/python/tests/test_runtime.py`
- `runtime/rust/src/lib.rs`
- `runtime/rust/tests/test_runtime.rs`
- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `tests/verify_isomorphism.py`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/extractor/**`, `internal/po/**`, `internal/checker/**`

## Git workflow

- Branch: `advisor/031-deterministic-parameter-ordering`
- Commit message style: conventional commits (`fix(compiler,runtime): assign and resolve named parameters in canonical sorted order`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Assign canonical alphabetically-sorted variable indices in `internal/compiler/compiler.go`

In `internal/compiler/compiler.go`:

1. Write a helper `collectCanonicalVarMap(e *po.Entry, branches []mf2Branch, selVar string) map[string]uint16` that extracts all non-numeric variable names referenced across `e.MsgID`, `e.MsgIDPlural`, `e.MsgStr`, `e.MsgStrPlural`, `selVar`, and `branches`, deduplicates them, sorts them alphabetically (`sort.Strings(names)`), and assigns `varMap[name] = uint16(i)`.
   - Also strip any MF2 formatter annotation suffix when extracting variable names in `parseSegments` (e.g. `{ $count :number }` $\rightarrow$ variable name `"count"`, segment type `0x02` if `:number` or `:currency` is present, else `0x01`).
   - Also compute `makeVariantKey(segs)` _after_ `varMap` indices are resolved so variants with different variable indices are not falsely deduplicated! (Notice that currently in `makeVariantKey` at line 45, `s.strOffset` is included in the key, which for `0x01` is the variable index—confirm this remains distinct per variable index.)
2. Use `collectCanonicalVarMap` in `planMessage` for Mode B (`.match`), Mode A (`MsgIDPlural`), and single-variant parameterized messages.

**Verify**: `go test -v ./internal/compiler/...` $\rightarrow$ exits 0.

### Step 2: Fix `resolveVariable` in Go, JS, Python, and Rust to only use single-arg heuristics when `len(args) == 1`

In:

- `runtime/go/interpolate.go` (`resolveVariable`, lines 34–80)
- `runtime/js/src/runtime.ts` (`resolveVariable`, lines 63–107)
- `runtime/python/verba/runtime.py` (`_resolve_variable`, lines 62–98)
- `runtime/rust/src/lib.rs` (`resolve_variable`, lines 403–442)

When `args` is a map/dict:

1. Check direct positional key `"0"`, `"1"`, or `"$0"`, `"$1"`.
2. If `len(args) == 1` and `varIdx == 0`, return the single value.
3. Remove the broken `if varIdx == 0 { check "count", "n", "name" }` block when `len(args) > 1` (since step 2 already handles `len(args) == 1`, and when `len(args) > 1` all named variables are now indexed in canonical sorted key order!).
4. Sort keys alphabetically (ignoring any metadata keys or resolving directly across the sorted user argument keys) and return `args[sortedKeys[varIdx]]`.

**Verify**: `go test -v ./runtime/go/... && npm run --prefix runtime/js build && npm test --prefix runtime/js && python3 -m unittest discover -s runtime/python/tests && cargo test --manifest-path runtime/rust/Cargo.toml` $\rightarrow$ all exit 0.

### Step 3: Sort argument keys alphabetically in C's `find_arg_value` (`runtime/core/src/verba.c`)

In `runtime/core/src/verba.c` (`find_arg_value`, lines 580–615):

1. Check direct positional key `"0"`, `"1"`, or `"$0"`, `"$1"`.
2. If `num_args == 1 && var_idx == 0`, return `args[0].value`.
3. Remove the `if (var_idx == 0)` `"count"`/`"n"`/`"name"` override when `num_args > 1`.
4. For step 4 (`var_idx < num_args`), find the `var_idx`-th argument in lexicographical key order (`strcmp(a.key, b.key) < 0`) so C produces the exact same parameter mapping regardless of the order keys appear in `args` or `args_str`.

**Verify**: `make -C runtime/core test && make -C runtime/core clean` $\rightarrow$ exits 0.

### Step 4: Add multi-variable & reordered-placeholder test cases to compiler, runtime tests, and `tests/verify_isomorphism.py`

1. In `internal/compiler/compiler_test.go`, add `TestCompileMultiVariableAndReorderedTranslation` compiling:
   - `msgid "{ $user } invited { $friend }"` with `msgstr "{ $friend } a été invité par { $user }"`
   - `msgid "{ $actor } updated { $count } tasks"` with `msgstr ".match $count\none {{{$actor} updated 1 task}}\n* {{{$count} tasks updated by {$actor}}}"`
     and verifying with the Go runtime that `cat.T("{ $user } invited { $friend }", verba.Args{"user": "Alice", "friend": "Bob"})` returns `"Bob a été invité par Alice"`, and `cat.T("{ $actor } updated { $count } tasks", verba.Args{"actor": "Alice", "count": 5})` returns `"5 tasks updated by Alice"`.
2. Add the same multi-variable cases to the compiler roundtrip suite in `tests/verify_isomorphism.py` so Go, JS, Python, Rust, and C are all verified for bit-identical multi-variable interpolation.

**Verify**: `go test -v ./... && python3 tests/verify_isomorphism.py` $\rightarrow$ exits 0 with 100% parity across all 5 runtimes.

## Test plan

- `TestCompileMultiVariableAndReorderedTranslation` in `internal/compiler/compiler_test.go`.
- Multi-variable (`{ $user }`, `{ $friend }` and `{ $actor }`, `{ $count }`) cases in `tests/verify_isomorphism.py` across all 5 runtimes.

## Done criteria

- [ ] `go test -v -race ./...` exits 0
- [ ] `npm run --prefix runtime/js build && npm test --prefix runtime/js` exits 0
- [ ] `python3 -m unittest discover -s runtime/python/tests` exits 0
- [ ] `make -C runtime/core test && make -C runtime/core clean` exits 0
- [ ] `cargo test --manifest-path runtime/rust/Cargo.toml` exits 0
- [ ] `python3 tests/verify_isomorphism.py` exits 0 including multi-variable reordered translation cases
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if any existing single-variable test in `vectors.json` or `minimal.smo` changes behavior.

## Maintenance notes

- Any future runtime implementation (such as Kotlin in Plan 024) must follow the exact 3-step `resolveVariable` algorithm: (1) direct numeric index `"0"`/`"$0"`, (2) single-arg shortcut when `len(args) == 1 && varIdx == 0`, (3) lexicographically sorted argument key at `sortedKeys[varIdx]`.
