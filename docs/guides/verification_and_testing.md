# Verification and Testing Guide

> **A language layer for your software. Words, everywhere.**

This guide explains how to test, benchmark, and mathematically verify the Verba toolchain, binary format invariants, and static contracts.

---

## 1. Running the Test Suite

Verba maintains comprehensive unit and integration test coverage across all toolchain packages:

```bash
# Run all Go package tests
go test -v ./...

# Run tests with race detection
go test -v -race ./...

# Run static analysis
go vet ./...
```

### Key Test Suites

| Package              | Test File                                                         | Scope                                                                         |
| :------------------- | :---------------------------------------------------------------- | :---------------------------------------------------------------------------- |
| `internal/config`    | [`config_test.go`](../../internal/config/config_test.go)          | Default settings, config loading, root directory discovery.                   |
| `internal/extractor` | [`extractor_test.go`](../../internal/extractor/extractor_test.go) | AST extraction for Go, TypeScript/JS, and Python with context and comments.   |
| `internal/po`        | [`po_test.go`](../../internal/po/po_test.go)                      | Mode A/B PO serialization, ADR-001 invariants, catalog merging.               |
| `internal/compiler`  | [`compiler_test.go`](../../internal/compiler/compiler_test.go)    | sMO binary compilation across 9 language families and alignment verification. |
| `internal/checker`   | [`checker_test.go`](../../internal/checker/checker_test.go)       | Call-site variable verification, undefined variable detection.                |
| `internal/cli`       | [`root_test.go`](../../internal/cli/root_test.go)                 | Subcommand registration and end-to-end CLI command execution.                 |
| `runtime/go`         | [`runtime_test.go`](../../runtime/go/runtime_test.go)             | Go zero-allocation reader, CLDR evaluator, BiDi parameter isolation.          |
| `runtime/js`         | [`runtime.test.ts`](../../runtime/js/test/runtime.test.ts)        | JS/TS TypedArray reader, <5KB bundle, BigUint64Array 8-byte alignment.        |
| `runtime/python`     | [`test_runtime.py`](../../runtime/python/tests/test_runtime.py)   | Python zero-copy memoryview reader, CLDR operands, stdlib-only.               |
| `runtime/core`       | [`test_runtime.c`](../../runtime/core/tests/test_runtime.c)       | Native C core reader, alignment validation, thread-local buffer resolution.   |
| `runtime/rust`       | [`test_runtime.rs`](../../runtime/rust/tests/test_runtime.rs)     | Rust zero-copy reader, CLDR evaluation, xxHash64 bit parity.                  |
| `tests/isomorphism`  | [`verify_isomorphism.py`](../../tests/verify_isomorphism.py)      | Cross-runtime 100% bit-for-bit parity harness across Go, JS, Python, Rust, C. |
| `tests/ci`           | [`test_ci_action.sh`](../../tests/test_ci_action.sh)              | Local integration verification of `verba-action` composite GitHub Action.     |

---

## 2. Testing the Multi-Language Runtimes

### 2.1 Go Runtime Tests & Zero-Allocation Benchmarks

```bash
# Run Go runtime unit tests
go test -v ./runtime/go/...

# Verify zero heap allocations on message lookup hot paths
go test -bench=. -benchmem ./runtime/go/...
```

Expected output:

```text
BenchmarkHashLookup-11      100000000    10.79 ns/op    0 B/op    0 allocs/op
BenchmarkStaticLookup-11    100000000    10.87 ns/op    0 B/op    0 allocs/op
BenchmarkStaticT-11         100000000    10.36 ns/op    0 B/op    0 allocs/op
```

> [!NOTE]
> `0 B/op` and `0 allocs/op` confirm that no temporary strings or buffers are allocated on the garbage-collected heap during hash computation or static string lookups.

### 2.2 TypeScript / JavaScript Runtime Tests & Bundle Size Gate

```bash
# Run JS runtime tests (Node.js test runner)
npm test --prefix runtime/js

# Build and verify bundle size limit (< 5KB gzipped)
npm run build --prefix runtime/js
```

Expected output:

```text
✔ Golden minimal.smo fixture matches minimal.json assertions
✔ Fallback resolution
✔ Header validation and alignment enforcement
✔ CLDR evaluator logic against embedded bytecode
✔ xxHash64 bit-for-bit parity with Go and Python
✔ BiDi parameter isolation in RTL or FlagBiDiAuto
Minified bundle size: 10,343 bytes
Gzipped bundle size:  4,115 bytes (Limit: 5,120 bytes)
[PASS] Bundle is strictly < 5KB (4115 <= 5120)
```

### 2.3 Python Runtime Tests

```bash
# Run Python runtime tests (standard library unittest)
python3 -m unittest discover -s runtime/python/tests -p 'test_*.py' -v
```

Expected output:

```text
test_bidi_parameter_isolation ... ok
test_cldr_evaluator_logic ... ok
test_fallback_resolution ... ok
test_from_file_and_load_file ... ok
test_golden_minimal_smo_matches_minimal_json ... ok
test_header_validation_and_alignment ... ok
test_kwargs_and_options ... ok
test_lookup_static ... ok
test_xxhash64_bit_for_bit_parity ... ok

Ran 9 tests in 0.002s
OK
```

### 2.4 Native C Runtime Tests (`runtime/core`)

```bash
# Build static & dynamic libraries and run C test runner
make -C runtime/core test
```

Expected output:

```text
Running test_golden_minimal_smo_assertions... PASS
Running test_header_validation_and_alignment... PASS
Running test_cldr_evaluator_logic... PASS
Running test_xxhash64_bit_for_bit_parity... PASS
Running test_thread_local_and_custom_buffer_resolution... PASS
[SUCCESS] All C runtime tests passed!
```

### 2.5 Rust Runtime Tests (`runtime/rust`)

```bash
# Run unit & integration tests
cargo test --manifest-path runtime/rust/Cargo.toml
```

Expected output:

```text
running 7 tests
test tests::test_header_validation_and_alignment ... ok
test tests::test_golden_minimal_smo_assertions ... ok
test tests::test_cldr_evaluator_logic ... ok
test tests::test_xxhash64_bit_for_bit_parity ... ok
test tests::test_fallback_resolution ... ok
test tests::test_bidi_parameter_isolation ... ok
test tests::test_from_file_and_owned_catalog ... ok

test result: ok. 7 passed; 0 failed; 0 ignored; 0 measured; 0 filtered out
```

### 2.6 Cross-Runtime Isomorphism Verification Suite

To verify **100% bit-for-bit output isomorphism** across all 5 runtimes (Go, JS/TS, Python, C, Rust), Verba includes an automated harness that evaluates identical test vectors across all implementations:

```bash
python3 tests/verify_isomorphism.py
```

Expected output:

```text
======================================================================
Verba Multi-Runtime Isomorphism Verification Suite
Comparing bit-for-bit outputs across: Go, JS, Python, C, Rust
======================================================================
Vector 1 (Static string):
  [Go]     "Hello, World!"
  [JS]     "Hello, World!"
  [Python] "Hello, World!"
  [C]      "Hello, World!"
  [Rust]   "Hello, World!"
  Result: 100% ISOMORPHIC MATCH (5/5)
...
======================================================================
Summary: 10/10 vectors match bit-for-bit across all 5 runtimes.
Status: [PASS] Isomorphism guaranteed.
======================================================================
```

### 2.7 Cross-Runtime Benchmarking Suite

Verba provides an automated benchmarking script to measure execution speed across all runtimes:

```bash
./scripts/benchmark_runtimes.sh
```

Metrics and findings across Go, C, Rust, JS, and Python are documented in [`docs/specs/runtime_benchmarks.md`](../specs/runtime_benchmarks.md).

### 2.8 Local CI Action Verification

To verify that the composite GitHub Action (`action.yml`) passes locally without committing or pushing:

```bash
bash tests/test_ci_action.sh
```

Expected output:

```text
Testing Verba GitHub Action locally...
  [PASS] Clean workspace extraction and contract check succeeded
  [PASS] Strict mode fails when template is out-of-sync
  [PASS] Contract failure triggers exit code 1
All Verba CI action tests passed!
```

---

## 3. Compiler Zero-Allocation Benchmarks

Verba requires the compiler's hash computation to achieve **zero heap allocations** (`0 allocs/op`). In Go, 64-bit composite hashes (`xxhash64(msgctxt + "\x00" + msgid)`) are computed via streaming digests without heap allocating concatenated strings:

```bash
# Run compiler memory allocation benchmarks
go test -bench=. -benchmem ./internal/compiler/...
```

Expected output:

```text
BenchmarkHashStreaming-11    92451111    13.56 ns/op    0 B/op    0 allocs/op
```

---

## 4. Verifying `sMO` Binary Alignment Invariants

As specified in [ADR-002](../decisions/0002-smo-binary-format-decision-trees.md) and [`docs/specs/data_model_and_format.md`](../specs/data_model_and_format.md), every `.smo` binary must satisfy strict architectural invariants:

1. **Primary header size**: strictly 32 bytes.
2. **Magic bytes**: `VERB` (`0x56 0x45 0x52 0x42`).
3. **Byte order**: Little-Endian (`flags bit 0 = 0`).
4. **8-Byte table alignment**: `CLDR Table`, `Locale Directory`, `Index Table`, `Variant Pool`, and `String Pool` offsets must all satisfy `offset % 8 === 0`.

### Using `verify_smo_alignment.py`

Verba provides an independent Python validator to check any `.smo` file:

```bash
# Verify the reference golden fixture
python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo

# Verify any compiled binary produced by the CLI
python3 scripts/verify_smo_alignment.py locales/it.smo
```

Successful verification output:

```text
Verifying sMO binary: testdata/fixtures/minimal.smo
  File size: 288 bytes
  [PASS] File size >= 32 bytes
  [PASS] Magic: b'VERB'
  [PASS] Version: 1
  [PASS] Header size: 32 bytes
  Flags: 0x0000, Locale count: 1, Reserved: 0x0000
  [PASS] CLDR table offset: 32 (aligned, in-bounds)
  [PASS] Locale directory offset: 48 (aligned, in-bounds)
  Locale [0]: id='en_US', fallback=0xffff, msg_count=3
    [PASS] Index table offset: 72 (aligned, in-bounds)
    Entry [0]: hash=0x56d06fa4421dbc71, type=0x02, offset=120
    Entry [1]: hash=0xb02ce3d0247271ab, type=0x01, offset=144
    Entry [2]: hash=0xfc8c54dfea0cfe49, type=0x00, offset=136
  [SUCCESS] All sMO binary layout and 8-byte alignment invariants verified.
```

### Hexadecimal Inspection

You can inspect the 32-byte header directly using standard hex tools:

```bash
xxd -g 1 -l 32 testdata/fixtures/minimal.smo
```

Sample output:

```text
00000000: 56 45 52 42 01 00 00 00 01 00 00 00 20 00 00 00  VERB........ ...
00000010: 20 00 00 00 00 00 00 00 30 00 00 00 00 00 00 00   .......0.......
```

- Byte `0..3`: `56 45 52 42` (`VERB` magic)
- Byte `4..5`: `01 00` (Version 1, LE)
- Byte `6..7`: `00 00` (Flags, LE)
- Byte `8..9`: `01 00` (1 locale, LE)
- Byte `12..15`: `20 00 00 00` (Header size 32, uint32 LE)
- Byte `16..23`: `20 00 00 00 00 00 00 00` (CLDR offset 32, uint64 LE)
- Byte `24..31`: `30 00 00 00 00 00 00 00` (Locale directory offset 48, uint64 LE)

---

## 5. Regenerating the Golden Reference Fixture

The repository includes a deterministic reference generator (`scripts/generate_golden_smo.py`) using only Python standard library `struct` (zero external dependencies):

```bash
# Regenerate reference fixture
python3 scripts/generate_golden_smo.py

# Verify alignment
python3 scripts/verify_smo_alignment.py testdata/fixtures/minimal.smo
```

The expected test cases and resolution assertions are documented in [`testdata/fixtures/minimal.json`](../../testdata/fixtures/minimal.json).

---

## 6. Static Contract Verification (`verba check`)

To verify that your translation files contain no missing or misnamed variables:

```bash
# Run contract check on project
./bin/verba check
```

- Returns exit code `0` if all translations adhere to source code variable contracts.
- Returns exit code `1` and outputs file, line, and message IDs if any undefined variables are detected.

---

## 7. Documentation Formatting & Linting

All documentation adheres to Markdownlint and Prettier standards:

```bash
# Check formatting
npx prettier --check "**/*.md"

# Automatically format all markdown files
npm run format:md
# or
npm run prettify:md

# Run markdownlint checks
npm run lint:md
```

All verification commands must exit with code `0`.
