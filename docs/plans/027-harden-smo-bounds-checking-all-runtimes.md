# Plan 027: Harden sMO Binary Bounds Checking and Prevent Integer Overflow Across Go, C, and Rust Runtimes

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- runtime/go/ runtime/core/ runtime/rust/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P1 (Memory Safety & Crash Prevention)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/026-ci-pipeline-and-isomorphism-verification.md`
- **Category**: security
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

While `LoadBytes` / `verba_load_bytes_borrowed` / `Catalog::from_bytes` validate the 32-byte primary header and check that `entry_offset` in the hash index table is 8-byte aligned and `<= fileSize`, they do not verify that the bytes _inside_ each entry descriptor (`entry_offset + 7` for static entries, `entry_offset + 12` for jump matrices, or `str_offset + str_len` in the string pool) lie within the buffer bounds. In Go, `Lookup` and `resolveEntry` pass `&c.data[strOffset]` directly into `unsafe.String` without checking `strOffset + strLen <= len(c.data)`, causing slice panics or arbitrary memory over-reads on truncated/corrupted binaries. In Rust, `self.data[entry_offset + 3..entry_offset + 5]` panics when `entry_offset == fileSize`. In C (`runtime/core/src/verba.c`), `verba_resolve_args` reads `cat->data + entry_offset + 3` without checking `entry_offset + 7 <= cat->size`, and `interpolate_variant` checks `var_offset + 2 > cat->size` using 32-bit `uint32_t` arithmetic that wraps around when `var_offset >= 0xFFFFFFFE`.

## Current state

- `runtime/go/runtime.go` (lines 222–224, 260–270, 384–404):

  ```go
  func (c *Catalog) readUint16(offset uint32) uint16 {
   return binary.LittleEndian.Uint16(c.data[offset : offset+2])
  }
  ...
   strOffset := c.readUint16(entryOffset + 3)
   strLen := c.readUint16(entryOffset + 5)
   if strLen == 0 {
    return "", true
   }
   return unsafe.String(&c.data[strOffset], int(strLen)), true
  ```

- `runtime/core/src/verba.c` (lines 624–635, 736–748):

  ```c
  if (!cat || var_offset + 2 > cat->size || !out_buf || out_buf_size == 0) {
      return 0;
  }
  ...
  for (uint16_t i = 0; i < segment_count; i++) {
      if (pos + 5 > cat->size) break;
  ```

  and in `verba_resolve_args`:

  ```c
  case VERBA_ENTRY_STATIC: {
      uint16_t str_offset = read_u16_le(cat->data + entry_offset + 3);
      uint16_t str_len = read_u16_le(cat->data + entry_offset + 5);
  ```

- `runtime/rust/src/lib.rs` (lines 220–235, 260–278):

  ```rust
  let str_offset = u16::from_le_bytes(
      self.data[entry_offset + 3..entry_offset + 5]
          .try_into()
          .unwrap(),
  ) as usize;
  ```

## Commands you will need

| Purpose            | Command                                                   | Expected on success |
| :----------------- | :-------------------------------------------------------- | :------------------ |
| Go runtime tests   | `go test -v -race ./runtime/go/...`                       | exit 0              |
| C runtime tests    | `make -C runtime/core test && make -C runtime/core clean` | exit 0              |
| Rust runtime tests | `cargo test --manifest-path runtime/rust/Cargo.toml`      | exit 0              |
| Isomorphism suite  | `python3 tests/verify_isomorphism.py`                     | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `runtime/go/runtime.go`
- `runtime/go/runtime_test.go`
- `runtime/core/src/verba.c`
- `runtime/core/tests/test_runtime.c`
- `runtime/rust/src/lib.rs`
- `runtime/rust/tests/test_runtime.rs`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/compiler/**`
- `runtime/js/**`, `runtime/python/**`

## Git workflow

- Branch: `advisor/027-runtime-bounds-hardening`
- Commit message style: conventional commits (`fix(runtime): harden sMO offset bounds checks across Go, C, and Rust`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Harden bounds checking in `runtime/go/runtime.go`

1. In `LoadBytes` (`runtime/go/runtime.go:184-190`), when validating each index table entry:
   - Read `entryType := data[msgPos+12]`.
   - Reject unknown `entryType > EntryTypeDynamic` with `ErrCorruptedBinary`.
   - Require `uint64(entryOffset)+7 <= fileSize` for `EntryTypeStatic`, `uint64(entryOffset)+2 <= fileSize` for `EntryTypeParameterized`, and `uint64(entryOffset)+12 <= fileSize` for `EntryTypeDynamic` (returning `ErrCorruptedBinary` if out of bounds).
2. In `Lookup` (lines 264–269) and `resolveEntry` (lines 385–404):
   - Check `if uint64(entryOffset)+7 > uint64(len(c.data)) { return "", false }` (or return `""` in `resolveEntry`).
   - Check `if int(strOffset)+int(strLen) > len(c.data) { return "", false }` before calling `unsafe.String(&c.data[strOffset], int(strLen))`.
   - In `EntryTypeDynamic`, check `jumpOff := entryOffset + uint32(cat)*2; if int(jumpOff)+2 > len(c.data) { return "" }` before `c.readUint16(jumpOff)`.

**Verify**: `go test -v -race ./runtime/go/...` $\rightarrow$ exits 0.

### Step 2: Harden bounds and integer overflow checks in `runtime/core/src/verba.c`

1. In `verba_load_bytes_borrowed` (`runtime/core/src/verba.c:290-298`), check `entry_type = msg_p[12]`:
   - If `entry_type > VERBA_ENTRY_DYNAMIC`, `free(locales); return NULL;`.
   - Check `(uint64_t)entry_offset + 2 > len` (and `+ 7 > len` for `VERBA_ENTRY_STATIC`, `+ 12 > len` for `VERBA_ENTRY_DYNAMIC`).
2. In `interpolate_variant` (`runtime/core/src/verba.c:624-638`):
   - Cast `var_offset` and `pos` to `size_t` when comparing against `cat->size`: `if (!cat || (size_t)var_offset + 2 > cat->size || !out_buf || out_buf_size == 0) return 0;` and `if ((size_t)pos + 5 > cat->size) break;`.
3. In `verba_resolve_args` (`runtime/core/src/verba.c:736-748`):
   - Check `if ((size_t)entry_offset + 7 <= cat->size)` before reading `str_offset` and `str_len`.

**Verify**: `make -C runtime/core test && make -C runtime/core clean` $\rightarrow$ exits 0.

### Step 3: Harden bounds checks in `runtime/rust/src/lib.rs`

1. In `Catalog::from_bytes` (`runtime/rust/src/lib.rs:178-188`), validate `entry_type = data[msg_pos + 12]` and minimum required bytes per entry type (`+ 7` for static, `+ 2` for parameterized, `+ 12` for dynamic), returning `Err(VerbaError::CorruptedBinary("entry offset out of bounds"))` if violated.
2. In `Catalog::lookup` (lines 220–235) and `Catalog::resolve` (lines 260–278):
   - Check `if entry_offset + 7 > self.data.len() { return None; }` (or `return Cow::Borrowed(msgid);` in `resolve`) before slicing `self.data[entry_offset + 3..entry_offset + 5]`.

**Verify**: `cargo test --manifest-path runtime/rust/Cargo.toml` $\rightarrow$ exits 0.

### Step 4: Add corrupted/truncated binary regression tests in Go, C, and Rust

1. In `runtime/go/runtime_test.go`, add `TestCorruptedEntryAndStringOffsets` that mutates a copy of `minimal.smo` (setting a static string offset to `0xFFF0` past EOF, and setting an `entryOffset` to `uint32(len(data))`) and verifies neither `LoadBytes`, `Lookup`, nor `T` panics.
2. In `runtime/core/tests/test_runtime.c`, add assertions verifying that a catalog with an out-of-bounds `str_offset` (`0xFFF0`) in `verba_lookup` and `verba_resolve` safely falls back without crashing.
3. In `runtime/rust/tests/test_runtime.rs`, add `test_corrupted_offsets_do_not_panic` testing mutated `str_offset` and `entry_offset` values.

**Verify**: `go test -v ./runtime/go/... && make -C runtime/core test && make -C runtime/core clean && cargo test --manifest-path runtime/rust/Cargo.toml` $\rightarrow$ all pass.

## Test plan

- `TestCorruptedEntryAndStringOffsets` in `runtime/go/runtime_test.go`
- Out-of-bounds offset assertions in `runtime/core/tests/test_runtime.c`
- `test_corrupted_offsets_do_not_panic` in `runtime/rust/tests/test_runtime.rs`
- Zero-allocation benchmark check: `go test -bench=BenchmarkStaticLookup -benchmem ./runtime/go/...` must still report `0 B/op` and `0 allocs/op`.

## Done criteria

- [x] `go test -v -race ./runtime/go/...` exits 0
- [x] `go test -bench=BenchmarkStaticLookup -benchmem ./runtime/go/...` reports `0 allocs/op`
- [x] `make -C runtime/core test && make -C runtime/core clean` exits 0
- [x] `cargo test --manifest-path runtime/rust/Cargo.toml` exits 0
- [x] `python3 tests/verify_isomorphism.py` exits 0
- [x] `npm run format:md && npm run lint:md` exits 0
- [x] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if adding bounds checks introduces any heap allocation on `BenchmarkStaticLookup` in `runtime/go`.

## Maintenance notes

- Any new `EntryType` added in future sMO format versions must have its minimum header size validated in `LoadBytes` / `from_bytes` across all runtimes.
