# Verba Rust Zero-Copy Runtime (`verba`)

Zero-parser, zero-allocation runtime reader for Verba `sMO` translation binaries written in standard Rust.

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

---

## Running Tests

```bash
cargo test --manifest-path runtime/rust/Cargo.toml
```
