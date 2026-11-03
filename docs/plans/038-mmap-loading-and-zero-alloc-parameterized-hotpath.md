# Plan 038: Implement Zero-Copy `mmap` Loading in Go & Python Runtimes and Optimize Parameterized Hot Path

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- runtime/go/ runtime/python/ internal/compiler/hasher.go`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (Performance & Architectural Invariant 5)
- **Effort**: M
- **Risk**: LOW
- **Depends on**: `docs/plans/031-deterministic-named-parameter-resolution.md`
- **Category**: perf
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

`README.md`, `docs/specs/core_architecture.md` (Section 2 & 3.1), and `docs/decisions/0005-multi-runtime-architecture-and-zero-copy-apis.md` state that the Go and Python runtimes support zero-copy memory-mapping (`mmap`) when loading `.smo` files from disk, and `AGENTS.md` Invariant 5 requires zero-allocation hot paths. Currently:

1. **No `mmap` in Go or Python**: `verba.LoadFile` in Go (`runtime/go/runtime.go:214-220`) calls `os.ReadFile(path)`, allocating the entire file on the Go heap. `Catalog.__init__` in Python (`runtime/python/verba/runtime.py:236-240`) calls `f.read()`, reading the entire file into a heap `bytes` object before wrapping it in `memoryview`.
2. **Heap Allocations on Non-Zero Seed Hashing and Parameter Resolution**:
   - In `internal/compiler/hasher.go:74-77`, `xxhash64WithSeed` allocates `make([]byte, 0, len(msgctxt)+1+len(msgid))` on the heap instead of using a `[256]byte` stack buffer for keys $\le 256$ bytes.
   - In `runtime/go/interpolate.go:69-74`, `resolveVariable` allocates a new `keys := make([]string, 0, len(args))` slice on the heap on every single segment variable lookup, even when a message has multiple segments or only 2–4 keys that fit in a small stack array.

## Current state

- `runtime/go/runtime.go` (lines 214–220):

  ```go
  func LoadFile(path string) (*Catalog, error) {
   data, err := os.ReadFile(path)
   if err != nil {
    return nil, fmt.Errorf("reading sMO file %s: %w", path, err)
   }
   return LoadBytes(data)
  }
  ```

- `runtime/python/verba/runtime.py` (lines 236–240):

  ```python
  if isinstance(data, (str, Path)):
      with open(data, "rb") as f:
          raw_bytes = f.read()
      self._view = memoryview(raw_bytes)
  ```

- `internal/compiler/hasher.go` (lines 73–78):

  ```go
  func xxhash64WithSeed(msgctxt, msgid string, seed uint64) uint64 {
   data := make([]byte, 0, len(msgctxt)+1+len(msgid))
  ```

## Commands you will need

| Purpose       | Command                                                | Expected on success |
| :------------ | :----------------------------------------------------- | :------------------ |
| Go tests      | `go test -v -race ./...`                               | exit 0              |
| Go benchmarks | `go test -bench=. -benchmem ./runtime/go/...`          | exit 0              |
| Python tests  | `python3 -m unittest discover -s runtime/python/tests` | exit 0              |
| Lint Markdown | `npm run lint:md`                                      | exit 0              |

## Scope

**In scope** (the only files you should modify or create):

- `runtime/go/mmap_unix.go` (create, `//go:build unix`)
- `runtime/go/mmap_other.go` (create, `//go:build !unix`)
- `runtime/go/runtime.go`
- `runtime/go/interpolate.go`
- `runtime/go/runtime_test.go`
- `runtime/go/bench_test.go`
- `internal/compiler/hasher.go`
- `runtime/python/verba/runtime.py`
- `runtime/python/tests/test_runtime.py`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `runtime/js/**`, `runtime/rust/**`, `runtime/core/**`

## Git workflow

- Branch: `advisor/038-mmap-and-zero-alloc-optimizations`
- Commit message style: conventional commits (`perf(runtime): add zero-copy mmap file loading in Go/Python and stack-buffer optimizations`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Implement `mmap` File Loading and `Close()` in `runtime/go`

1. Create `runtime/go/mmap_unix.go` (`//go:build unix`) using standard library `syscall.Mmap(int(f.Fd()), 0, int(size), syscall.PROT_READ, syscall.MAP_SHARED)` and `syscall.Munmap(data)` (zero external `go.mod` dependencies required!).
2. Create `runtime/go/mmap_other.go` (`//go:build !unix`) falling back to `os.ReadFile(path)`.
3. In `runtime/go/runtime.go`:
   - Add `mmapped bool` to `Catalog`.
   - Update `LoadFile(path string)` to use `mmapFile(path)` and set `cat.mmapped = isMmapped`.
   - Add `func (c *Catalog) Close() error` that calls `munmapData(c.data)` if `c.mmapped` is true and zeroes `c.data`.

**Verify**: `go test -v -race ./runtime/go/...` $\rightarrow$ exits 0.

### Step 2: Implement `mmap.mmap` File Loading and Context Manager Support in `runtime/python/verba/runtime.py`

In `runtime/python/verba/runtime.py`:

1. Import `mmap` from the Python standard library.
2. In `Catalog.__init__`, when `isinstance(data, (str, Path))`:

   ```python
   self._mmap: mmap.mmap | None = None
   if isinstance(data, (str, Path)):
       with open(data, "rb") as f:
           f.seek(0, 2)
           size = f.tell()
           if size > 0:
               self._mmap = mmap.mmap(f.fileno(), 0, access=mmap.ACCESS_READ)
               self._view = memoryview(self._mmap)
           else:
               self._view = memoryview(b"")
   ```

3. Add `close(self) -> None` (releasing `self._view.release()` and closing `self._mmap.close()`) and `__enter__` / `__exit__` methods on `Catalog` so it can be used as a context manager (`with Catalog.from_file(...) as cat:`).

**Verify**: `python3 -m unittest discover -s runtime/python/tests` $\rightarrow$ exits 0.

### Step 3: Eliminate Stack-Buffer Allocations in `xxhash64WithSeed` and Small-Map Key Sorting in `runtime/go/interpolate.go`

1. In `internal/compiler/hasher.go` (`xxhash64WithSeed`):
   - When `len(msgctxt)+1+len(msgid) <= 256`, copy into `var stackBuf [256]byte` and slice `data = stackBuf[:totalLen]` to avoid heap allocation.
2. In `runtime/go/interpolate.go` (`resolveVariable`):
   - When `len(args) <= 8`, collect keys into a stack-allocated `var stackKeys [8]string` array and sort in-place using a simple insertion sort over `stackKeys[:n]` instead of calling `make([]string, 0, len(args))` + `sort.Strings` (which escapes to the heap due to interface conversion in `sort.Strings`).
   - Also add `func (c *Catalog) AppendT(dst []byte, id string, args Args, context string) []byte` for callers who want a 100% zero-allocation (`0 allocs/op`) buffer-appending API even on parameterized/dynamic messages!

**Verify**: `go test -v ./runtime/go/... ./internal/compiler/... && go test -bench=. -benchmem ./runtime/go/...` $\rightarrow$ exits 0.

### Step 4: Add `mmap` Lifecycle and `AppendT` Zero-Allocation Benchmark Tests

1. In `runtime/go/runtime_test.go`, add `TestLoadFileMmapAndClose` and `TestAppendT`.
2. In `runtime/go/bench_test.go`, add `BenchmarkDynamicAppendT` asserting `0 allocs/op` when appending into a caller-provided stack buffer `var buf [128]byte`.
3. In `runtime/python/tests/test_runtime.py`, add `test_from_file_mmap_and_context_manager` verifying `with Catalog.from_file(...) as cat:` works and `cat.close()` cleanly releases the `memoryview` and `mmap`.

**Verify**: `go test -v ./runtime/go/... && go test -bench=. -benchmem ./runtime/go/... && python3 -m unittest discover -s runtime/python/tests` $\rightarrow$ all pass.

## Test plan

- `TestLoadFileMmapAndClose` and `TestAppendT` in `runtime/go/runtime_test.go`
- `BenchmarkDynamicAppendT` in `runtime/go/bench_test.go` (`0 allocs/op`)
- `test_from_file_mmap_and_context_manager` in `runtime/python/tests/test_runtime.py`

## Done criteria

- [ ] `LoadFile` in Go uses `syscall.Mmap` on Unix platforms and `cat.Close()` unmaps cleanly
- [ ] `Catalog.from_file` in Python uses `mmap.mmap(..., access=mmap.ACCESS_READ)` and supports `with Catalog.from_file(...) as cat:`
- [ ] `go test -bench=BenchmarkDynamicAppendT -benchmem ./runtime/go/...` reports `0 allocs/op`
- [ ] `python3 tests/verify_isomorphism.py` exits 0
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if `self._view.release()` in Python raises `BufferError` during normal `close()`.

## Maintenance notes

- Callers using `LoadBytes` in Go or `Catalog.from_bytes` in Python do not need to call `Close()`; `Close()` is a safe no-op on byte-backed catalogs and unmaps the OS page mapping on file-backed catalogs.
