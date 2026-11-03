# Verba Native C Core Reader (`runtime/core`)

## Overview

`runtime/core` provides `libverba`, a reference zero-copy, zero-parser runtime reader of the Verba `sMO` binary format implemented in standard C99. It acts as both a standalone native runtime and the C-FFI foundation for native host bindings across C, C++, and foreign function interfaces.

## Interface

- `verba_catalog_t* verba_load_file(const char* path)`: Loads and validates an `sMO` binary file from disk.
- `verba_catalog_t* verba_load_bytes(const uint8_t* data, size_t size)`: Maps a catalog directly from an in-memory byte buffer by copying.
- `verba_catalog_t* verba_load_bytes_borrowed(const uint8_t* data, size_t len)`: Zero-copy mapping directly over caller-owned memory without copying.
- `void verba_free(verba_catalog_t* cat)`: Releases catalog memory and mapped resources.
- `const char* verba_resolve(verba_catalog_t* cat, const char* msgid, const char* msgctxt, const char* args)`: Resolves a message using a fast thread-local static scratch buffer.
- `size_t verba_resolve_buf(verba_catalog_t* cat, char* out_buf, size_t buf_size, const char* msgid, const char* msgctxt, const char* args)`: Zero-heap message resolution into a caller-provided memory buffer.
- `size_t verba_resolve_args(const verba_catalog_t* cat, char* out_buf, size_t buf_size, const char* msgid, const char* msgctxt, const verba_arg_t* args, size_t num_args)`: Zero-heap message resolution accepting an array of structured `verba_arg_t` key-value pairs for C-FFI.
- `char* verba_resolve_alloc(verba_catalog_t* cat, const char* msgid, const char* msgctxt, const char* args)`: Dynamically allocates and formats a message string on the heap.
- `void verba_free_str(char* str)`: Frees strings created by `verba_resolve_alloc`.
- `const char* verba_lookup(verba_catalog_t* cat, const char* msgctxt, const char* msgid, size_t* out_len)`: Direct zero-copy pointer lookup into the binary string pool for static messages.

## Invariants

- **Zero Runtime Parser**: Operates directly on mapped binary memory without runtime ICU or MF2 parsing dependencies.
- **Strict 8-Byte Alignment**: Validates `VERB` magic signature and enforces `offset % 8 == 0` for all internal table pointers.
- **CLDR Modulo Bytecode**: Plural evaluation executes directly from the 8-byte bytecode instructions embedded in the `sMO` header.
- **Bit-for-Bit Hash Parity**: xxHash64 composite key hashing matches Go, Rust, JS, and Python implementations bit-for-bit.
- **BiDi Isolation**: Injects First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`) wrapping for dynamic arguments in RTL locales.

## Side Effects

- `verba_load_file` performs disk I/O to read binary catalogs into memory.
- `verba_resolve` mutates a thread-local character buffer.
- `verba_resolve_alloc` allocates heap memory via `malloc`.

## Verification

- Run: `make -C runtime/core test`

---

## Features

- **Zero Runtime Parser**: Operates directly on mapped binary memory with zero runtime ICU, MF2 parser, or CLDR dependencies.
- **Strict 8-Byte Alignment**: Validates that all sub-tables and index entries maintain `offset % 8 == 0` for safe execution across ARM64, x86-64, and WebAssembly.
- **Embedded CLDR Modulo Bytecode**: Evaluates plural rules using compact 8-byte bytecode instructions (`[RuleType, Operand, Modulus, RangeMin, RangeMax]`).
- **Bit-for-Bit xxHash64**: Computes composite hashes (`msgctxt + "\0" + msgid`) identical to Go, JavaScript, and Python runtimes.
- **BiDi Isolation**: Supports automatic Unicode First Strong Isolate (`\u2068`) and Pop Directional Isolate (`\u2069`) wrapping for right-to-left scripts.
- **Thread-Local Ergonomics**: `verba_resolve` provides instant thread-local string resolution without requiring manual string allocation or cleanup.
- **Caller-Supplied Buffers**: `verba_resolve_buf` allows 100% stack-allocated, zero-heap string formatting.

---

## Building and Testing

### Prerequisites

- Standard C99 compiler (`clang` or `gcc`)
- `make`

### Build Static and Dynamic Libraries

```bash
make -C runtime/core all
```

This compiles:

- Static library: `runtime/core/libverba.a`
- Dynamic library: `runtime/core/libverba.dylib` (macOS) or `runtime/core/libverba.so` (Linux)

### Run Tests

```bash
make -C runtime/core test
```

Runs the test suite against `testdata/fixtures/minimal.smo` verifying static lookups, variable interpolation, dynamic CLDR plural jump matrices, and corrupt binary rejection.

---

## Usage Examples

### 1. Simple Resolution (Thread-Local Buffer)

```c
#include "verba.h"
#include <stdio.h>

int main(void) {
  verba_catalog_t* cat = verba_load_file("messages.smo");
  if (!cat) {
    fprintf(stderr, "Failed to load catalog\n");
    return 1;
  }

  // Static string lookup
  printf("%s\n", verba_resolve(cat, "hello_world", NULL, NULL));
  // Output: Hello, World!

  // Dynamic selector (plural)
  printf("%s\n", verba_resolve(cat, "items_count", "cart", "count=1"));
  // Output: You have 1 item in your cart.

  printf("%s\n", verba_resolve(cat, "items_count", "cart", "count=5"));
  // Output: You have 5 items in your cart.

  verba_free(cat);
  return 0;
}
```

### 2. Zero-Heap Allocation (Caller Buffer)

```c
#include "verba.h"
#include <stdio.h>

void display_welcome(verba_catalog_t* cat, const char* username) {
  char buf[256];
  char args[128];
  snprintf(args, sizeof(args), "name=%s", username);

  size_t len = verba_resolve_buf(cat, buf, sizeof(buf), "welcome_user", NULL, args);
  if (len > 0) {
    printf("%s\n", buf);
  }
}
```

### 3. Zero-Copy Static String Lookup

```c
#include "verba.h"
#include <stdio.h>

void print_static(verba_catalog_t* cat) {
  size_t str_len = 0;
  // Direct pointer into binary data, zero copying
  const char* ptr = verba_lookup(cat, NULL, "hello_world", &str_len);
  if (ptr) {
    printf("Static string (%.*s)\n", (int)str_len, ptr);
  }
}
```

### 4. Dynamic Heap Allocation

```c
#include "verba.h"
#include <stdio.h>

void log_message(verba_catalog_t* cat) {
  char* str = verba_resolve_alloc(cat, "items_count", "cart", "count=3");
  if (str) {
    printf("%s\n", str);
    verba_free_str(str);
  }
}
```

---

## Linking Against `libverba`

To link your application against `libverba`:

```bash
clang main.c -Iruntime/core/include -Lruntime/core -lverba -o my_app
```
