# Verba Native C Core Reader (`libverba`)

The native C core reader provides a zero-copy, zero-parser runtime implementation of the Verba `sMO` binary format written in standard C99.

It serves as the reference native implementation and C-FFI foundation for C, C++, and native host bindings.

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
