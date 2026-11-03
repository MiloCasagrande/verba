# Plan 035: Fix C Runtime `verba_resolve_alloc` Truncation, `verba_resolve` Reentrancy, and `runner.c` Nested JSON Parsing

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- runtime/core/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (C99 Native Core Correctness & Reentrancy)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/031-deterministic-named-parameter-resolution.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Three C-specific bugs exist in `runtime/core/src/verba.c` and `runtime/core/tests/runner.c`:

1. **`verba_resolve_alloc` Truncates at 1,023 Bytes**: `verba_resolve_alloc` (`runtime/core/src/verba.c:885-892`) formats into a fixed `char stack_buf[1024]` before calling `malloc(written + 1)`. Any translated paragraph or legal/privacy notice exceeding 1,023 bytes is silently truncated, defeating the purpose of a heap-allocating API.
2. **Single Static Buffer in `verba_resolve`**: `verba_resolve` (`runtime/core/src/verba.c:879-883`) writes into a single `static VERBA_THREAD_LOCAL char tl_buf[4096]`. If a caller invokes `verba_resolve` more than once in the same expression (e.g. `printf("%s - %s\n", verba_resolve(cat, "a", ...), verba_resolve(cat, "b", ...))`), the second call overwrites `tl_buf` before `printf` executes, printing the same string twice.
3. **Fragile `strchr(cur, '}')` JSON Parsing in `runner.c`**: `runtime/core/tests/runner.c:70-74` finds the end of each JSON test-case object with `char* end = strchr(cur, '}');`. Because `"args": { ... }` is a nested JSON object, `strchr(cur, '}')` stops at the closing brace of `"args"`. Any field placed _after_ `"args"` in a test vector (e.g., if `"context"` is serialized after `"args"` by `json.dumps`) falls after `end` and is silently ignored!

## Current state

- `runtime/core/src/verba.c` (lines 879–892):

  ```c
  const char* verba_resolve(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str) {
      static VERBA_THREAD_LOCAL char tl_buf[4096];
      verba_resolve_buf(cat, tl_buf, sizeof(tl_buf), msgid, context, args_str);
      return tl_buf;
  }

  char* verba_resolve_alloc(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str) {
      char stack_buf[1024];
      size_t written = verba_resolve_buf(cat, stack_buf, sizeof(stack_buf), msgid, context, args_str);
      char* result = (char*)malloc(written + 1);
      if (!result) return NULL;
      memcpy(result, stack_buf, written + 1);
      return result;
  }
  ```

- `runtime/core/tests/runner.c` (lines 70–74):

  ```c
      char* cur = cases_buf;
      while ((cur = strchr(cur, '{')) != NULL) {
          char* end = strchr(cur, '}');
          if (!end) break;
  ```

## Commands you will need

| Purpose               | Command                                                   | Expected on success |
| :-------------------- | :-------------------------------------------------------- | :------------------ |
| Run C unit tests      | `make -C runtime/core test && make -C runtime/core clean` | exit 0              |
| Run Isomorphism Suite | `python3 tests/verify_isomorphism.py`                     | exit 0              |
| Lint Markdown         | `npm run lint:md`                                         | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `runtime/core/tests/runner.c`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `runtime/go/**`, `runtime/js/**`, `runtime/python/**`, `runtime/rust/**`, `internal/**`

## Git workflow

- Branch: `advisor/035-c-runtime-alloc-and-reentrancy`
- Commit message style: conventional commits (`fix(core): support >1KB strings in verba_resolve_alloc, ring buffer in verba_resolve, and nested JSON in runner.c`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Use a 4-Slot Thread-Local Ring Buffer in `verba_resolve` and Dynamic Sizing in `verba_resolve_alloc`

1. In `runtime/core/src/verba.c`:
   - Update `interpolate_variant` and `verba_resolve_args` so that when `out_buf == NULL` or `out_buf_size == 0`, they compute and return the **required byte length** (excluding the null terminator, just like `snprintf(NULL, 0, ...)`).
   - In `verba_resolve`: use a 4-slot thread-local rotating ring buffer:

     ```c
     const char* verba_resolve(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str) {
         static VERBA_THREAD_LOCAL char tl_bufs[4][4096];
         static VERBA_THREAD_LOCAL unsigned int tl_idx = 0;
         char* buf = tl_bufs[tl_idx++ & 3U];
         verba_resolve_buf(cat, buf, sizeof(tl_bufs[0]), msgid, context, args_str);
         return buf;
     }
     ```

   - In `verba_resolve_alloc`: first try a `char stack_buf[4096]`. If the required length is `< sizeof(stack_buf) - 1`, allocate `written + 1` bytes and copy. If `written >= sizeof(stack_buf) - 1`, query the exact required length via `verba_resolve_buf(cat, NULL, 0, msgid, context, args_str)`, `malloc(needed + 1)`, and format directly into `result`.

**Verify**: `make -C runtime/core test && make -C runtime/core clean` $\rightarrow$ exits 0.

### Step 2: Track Brace Depth and String Quotes When Finding Object Boundaries in `runtime/core/tests/runner.c`

In `runtime/core/tests/runner.c` (lines 70–75):

- Write a helper `find_matching_brace(char* start)` that starts at `*start == '{'`, tracks `int depth = 0` and `bool in_quotes = false` (skipping `\"` escapes), increments `depth` on `{` outside quotes, decrements `depth` on `}` outside quotes, and returns a pointer to the matching outer `}` when `depth == 0`.
- Replace `char* end = strchr(cur, '}');` with `char* end = find_matching_brace(cur);`.

**Verify**: `python3 tests/verify_isomorphism.py` $\rightarrow$ exits 0.

### Step 3: Add Multi-Call Expression and >1KB Allocation Tests in `runtime/core/tests/test_runtime.c`

In `runtime/core/tests/test_runtime.c`:

1. Assert that calling `verba_resolve` twice in the same `snprintf` call (`snprintf(combined, sizeof(combined), "%s | %s", verba_resolve(cat, "hello_world", NULL, NULL), verba_resolve(cat, "welcome_user", NULL, "name=Alice"))`) produces `"Hello, World! | Welcome back, Alice!"` (two distinct pointers).
2. Assert that `verba_resolve_alloc` with a 2,000-byte parameter (`name=<2000 'A' chars>`) returns the full ~2,015-byte string without truncating at 1,024 bytes, and free it with `verba_free_str`.

**Verify**: `make -C runtime/core test && make -C runtime/core clean` $\rightarrow$ exits 0.

## Test plan

- Dual `verba_resolve` in single expression assertion in `runtime/core/tests/test_runtime.c`.
- 2,000-byte parameter interpolation via `verba_resolve_alloc` in `runtime/core/tests/test_runtime.c`.
- Reordered JSON keys (`{"args": {"count": "1"}, "context": "cart", "id": "items_count"}`) test via `python3 tests/verify_isomorphism.py`.

## Done criteria

- [ ] `make -C runtime/core test && make -C runtime/core clean` exits 0 with new assertions passing
- [ ] `verba_resolve_alloc` accurately resolves strings > 1,024 bytes without truncation
- [ ] `python3 tests/verify_isomorphism.py` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if the C compiler (`-Wall -Wextra -Werror -pedantic -std=c99`) emits any warnings.

## Maintenance notes

- The 4-slot thread-local ring buffer in `verba_resolve` supports up to 4 concurrent calls within a single C statement/printf argument list on the same thread.
