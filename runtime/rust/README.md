# Verba Rust Zero-Copy Runtime (`runtime/rust`)

## Overview

`runtime/rust` provides a standalone zero-parser, zero-allocation runtime reader for Verba `sMO` translation binaries written in standard Rust. Operating on borrowed byte slices (`&'a [u8]`), it resolves static strings without heap allocations and evaluates plural selection via embedded CLDR bytecode.

## Interface

- `struct Catalog<'a>`: Zero-copy translation catalog borrowing underlying binary slice data (`cat.lookup(...)`, `cat.resolve_str(...)`).
- `struct OwnedCatalog`: Self-contained catalog owning its binary buffer in memory.
- `OwnedCatalog::from_file(path)`: Reads and parses an `sMO` binary file from disk.
- `Catalog::from_bytes(&'a [u8])`: Maps a borrowed slice into a validated catalog reader.
- `cldr`: Embedded CLDR modulo evaluation sub-module (`evaluate_category`, `CLDROperands`).
- `xxhash`: Standalone xxHash64 composite key hasher (`hash_key`).

## Invariants

- **Zero-Allocation Hot Path**: Static string lookups operate directly on borrowed slices with zero heap allocation.
- **Strict 8-Byte Alignment**: Validates `VERB` magic signature and verifies `offset % 8 == 0` for all internal table pointers.
- **Embedded CLDR Bytecode**: Evaluates plural rules directly from the 8-byte bytecode instructions embedded in the `sMO` header.
- **Bit-for-Bit Hash Parity**: xxHash64 composite key hashing matches Go, C, JS/TS, and Python implementations bit-for-bit.
- **BiDi Isolation**: Injects First Strong Isolate (`\u{2068}`) and Pop Directional Isolate (`\u{2069}`) marks for dynamic parameters in RTL locales.
- **Zero Runtime Dependencies**: Completely standalone (`dependencies = {}`), using only the standard library.

## Side Effects

- `OwnedCatalog::from_file` reads binary data from the filesystem.
- Borrowed lookups and string formatting do not perform I/O or state mutation.

## Verification

- Run: `cargo test --manifest-path runtime/rust/Cargo.toml`

---

## Features

- **Zero-Allocation Hot Path**: Operates directly on borrowed slices (`&'a [u8]`) with zero heap allocations on static string lookups.
- **Strict 8-Byte Alignment**: Validates `offset % 8 == 0` for all sub-tables to ensure safe execution on ARM64, x86-64, and WebAssembly.
- **Embedded CLDR Modulo Bytecode**: Plural evaluation executes directly from the 8-byte bytecode instructions embedded in the `sMO` header.
- **Bit-for-Bit xxHash64**: Matches Go, JS/TS, Python, and C implementations identically.
- **BiDi Isolation**: Injects First Strong Isolate (`\u{2068}`) and Pop Directional Isolate (`\u{2069}`) for right-to-left languages.
- **Zero Runtime Dependencies**: Completely standalone (`dependencies = {}`), using only the standard library.

---

## Usage

### 1. Zero-Allocation Borrowed Buffer

```rust
use verba::Catalog;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let smo_bytes = std::fs::read("messages.smo")?;
    let cat = Catalog::from_bytes(&smo_bytes)?;

    // Zero-copy lookup directly borrowing from `smo_bytes`
    if let Some(msg) = cat.lookup(None, "hello_world") {
        println!("{msg}"); // Output: Hello, World!
    }

    // Dynamic interpolation with arguments
    let text = cat.resolve_str("items_count", Some("cart"), Some("count=5"));
    println!("{text}"); // Output: You have 5 items in your cart.

    Ok(())
}
```

### 2. Owned Catalog from File

```rust
use verba::OwnedCatalog;

fn main() -> Result<(), Box<dyn std::error::Error>> {
    let owned = OwnedCatalog::from_file("messages.smo")?;
    let cat = owned.catalog();

    let welcome = cat.resolve_str("welcome_user", None, Some("name=Alice"));
    println!("{welcome}"); // Output: Welcome back, Alice!

    Ok(())
}
```
