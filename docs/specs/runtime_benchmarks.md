# Verba Runtime Performance & Empirical Benchmarks

This specification records the empirical performance benchmarks and memory allocation characteristics across all five official Verba runtimes.

---

## 1. Executive Summary

By compiling Unicode MessageFormat 2.0 (MF2) expressions and CLDR plural decision trees **Ahead-of-Time** into 32-byte-aligned `sMO` binaries, Verba eliminates runtime parsing entirely.

| Runtime     | Language Stack                  | Static Lookup Latency | Throughput         | Allocations (Hot Path) | Bundle / Binary Size      |
| :---------- | :------------------------------ | :-------------------- | :----------------- | :--------------------- | :------------------------ |
| **Go**      | Native Go (unsafe slice view)   | **10.89 ns/op**       | **91.8 M ops/sec** | **0 allocs/op (0 B)**  | 0 external deps           |
| **C**       | C99 (Apple Clang -O3)           | **11.69 ns/op**       | **85.5 M ops/sec** | **0 allocs/op (0 B)**  | ~25 KB (`libverba.a`)     |
| **Rust**    | Rust 2021 (`no_std` compatible) | **16.48 ns/op**       | **60.7 M ops/sec** | **0 allocs/op (0 B)**  | 0 runtime deps            |
| **JS / TS** | Node.js V8 (`BigUint64Array`)   | **660.85 ns/op**      | **1.51 M ops/sec** | Negligible V8 nursery  | **4,115 bytes** (gzipped) |
| **Python**  | Python 3.12 (`memoryview`)      | **2,078 ns/op**       | **0.48 M ops/sec** | Slices borrowed views  | 0 pip dependencies        |

All benchmarks were measured on an Apple M3 Pro host (`arm64-apple-darwin25.6.0`).

---

## 2. Invariants & Optimization Techniques

### 2.1 Zero-Allocation Hot Path (Go, C, Rust)

1. **Composite Streaming xxHash64**:
   - Rather than allocating memory to concatenate `msgctxt + "\x00" + msgid`, runtimes utilize fixed stack buffers (`[128]byte` in Go, `stack_buf` in C and Rust) to feed bytes into 64-bit xxHash without invoking the heap allocator.
2. **Zero-Copy Slicing**:
   - Static string resolution (`Lookup` / `verba_lookup`) does not clone strings or copy buffers. Instead, runtimes construct direct views into the mapped binary buffer:
     - In Go: `unsafe.String(&c.data[strOffset], strLen)`
     - In C: pointer into `const uint8_t*`
     - In Rust: borrowed slice `&'a str`

### 2.2 Client-Side JavaScript Budget (< 5KB)

Traditional web i18n runtimes require between 40KB and 250KB of bundle size because they bundle MF2 expression parsers, ICU date/number formatting tables, and full CLDR plural rules.

Verba compiled binaries embed the compact 8-byte CLDR modulo condition bytecode directly in the file header. The entire JavaScript runtime client (`@verba/runtime`) compiles down to:

- **10.3 KB** minified ESM bundle.
- **4,115 bytes** gzipped (safely within the non-negotiable **< 5KB** budget).

---

## 3. Dynamic Resolution & Modulo Plural Evaluation

When messages require parameter substitution or plural evaluation, the runtime evaluates the embedded CLDR modulo condition bytecode:

```text
[Rule Type: 1B] [Operand: 1B] [Modulus: 2B] [Range Min: 2B] [Range Max: 2B]
```

Latency for dynamic resolution (including plural evaluation and parameter assembly):

| Runtime     | Dynamic Resolve Latency | Throughput     |
| :---------- | :---------------------- | :------------- |
| **Go**      | 99.09 ns/op             | 10.1 M ops/sec |
| **C**       | 137.73 ns/op            | 7.26 M ops/sec |
| **Rust**    | 346.15 ns/op            | 2.89 M ops/sec |
| **JS / TS** | 1,193 ns/op             | 0.84 M ops/sec |
| **Python**  | 6,134 ns/op             | 0.16 M ops/sec |

---

## 4. Reproducing the Benchmarks

To execute the benchmark suite across all runtimes:

```bash
./scripts/benchmark_runtimes.sh
```

To run individual benchmarks:

- **Go**: `go test -bench=. -benchmem ./runtime/go/...`
- **C**: `make -C runtime/core bench`
- **Rust**: `cargo run --release --manifest-path runtime/rust/Cargo.toml --example bench`
- **JS / TS**: `node runtime/js/test/bench.mjs`
- **Python**: `python3 runtime/python/tests/bench.py`
