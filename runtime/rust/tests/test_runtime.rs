use std::collections::HashMap;
use std::fs;
use std::path::Path;
use verba::{Catalog, OwnedCatalog, VerbaError};

#[test]
fn test_golden_minimal_smo_matches_minimal_json() {
    let repo_root = Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .unwrap()
        .parent()
        .unwrap();
    let smo_path = repo_root.join("testdata/fixtures/minimal.smo");
    assert!(smo_path.exists(), "minimal.smo fixture must exist");

    let owned = OwnedCatalog::from_file(&smo_path).expect("failed to load minimal.smo");
    let cat = owned.catalog();

    // Case 1: hello_world (static)
    let r1 = cat.resolve("hello_world", None, None);
    assert_eq!(r1, "Hello, World!");

    // Case 2: welcome_user (parameterized)
    let mut args2 = HashMap::new();
    args2.insert("name".to_string(), "Alice".to_string());
    let r2 = cat.resolve("welcome_user", None, Some(&args2));
    assert_eq!(r2, "Welcome back, Alice!");

    let r2_str = cat.resolve_str("welcome_user", None, Some("name=Alice"));
    assert_eq!(r2_str, "Welcome back, Alice!");

    // Case 3: items_count (count=1 -> one)
    let mut args3 = HashMap::new();
    args3.insert("count".to_string(), "1".to_string());
    let r3 = cat.resolve("items_count", Some("cart"), Some(&args3));
    assert_eq!(r3, "You have 1 item in your cart.");

    let r3_str = cat.resolve_str("items_count", Some("cart"), Some("count=1"));
    assert_eq!(r3_str, "You have 1 item in your cart.");

    // Case 4: items_count (count=5 -> other)
    let mut args4 = HashMap::new();
    args4.insert("count".to_string(), "5".to_string());
    let r4 = cat.resolve("items_count", Some("cart"), Some(&args4));
    assert_eq!(r4, "You have 5 items in your cart.");

    let r4_str = cat.resolve_str("items_count", Some("cart"), Some("count=5"));
    assert_eq!(r4_str, "You have 5 items in your cart.");
}

#[test]
fn test_lookup_zero_copy() {
    let repo_root = Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .unwrap()
        .parent()
        .unwrap();
    let smo_bytes = fs::read(repo_root.join("testdata/fixtures/minimal.smo")).unwrap();
    let cat = Catalog::from_bytes(&smo_bytes).unwrap();

    let text = cat.lookup(None, "hello_world");
    assert_eq!(text, Some("Hello, World!"));

    // Non-static entry returns None for lookup
    assert_eq!(cat.lookup(None, "welcome_user"), None);
}

#[test]
fn test_fallback() {
    let repo_root = Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .unwrap()
        .parent()
        .unwrap();
    let smo_bytes = fs::read(repo_root.join("testdata/fixtures/minimal.smo")).unwrap();
    let cat = Catalog::from_bytes(&smo_bytes).unwrap();

    let r = cat.resolve("unregistered_key", None, None);
    assert_eq!(r, "unregistered_key");
}

#[test]
fn test_malformed_smo() {
    // 1. Short buffer
    let short_buf = [0u8; 16];
    assert!(matches!(
        Catalog::from_bytes(&short_buf),
        Err(VerbaError::CorruptedBinary(_))
    ));

    // 2. Invalid magic
    let bad_magic = [b'B', b'A', b'D', b'!', 1, 0, 0, 0, 1, 0, 0, 0, 32, 0, 0, 0];
    assert!(matches!(
        Catalog::from_bytes(&bad_magic),
        Err(VerbaError::CorruptedBinary(_))
    ));

    // 3. Unaligned CLDR table offset
    let mut unaligned = vec![0u8; 48];
    unaligned[0..4].copy_from_slice(b"VERB");
    unaligned[4..6].copy_from_slice(&1u16.to_le_bytes()); // version 1
    unaligned[6..8].copy_from_slice(&0u16.to_le_bytes()); // flags
    unaligned[8..10].copy_from_slice(&1u16.to_le_bytes()); // 1 locale
    unaligned[12..16].copy_from_slice(&32u32.to_le_bytes()); // header size 32
    unaligned[16..24].copy_from_slice(&33u64.to_le_bytes()); // unaligned CLDR offset 33!
    unaligned[24..32].copy_from_slice(&48u64.to_le_bytes());

    assert!(matches!(
        Catalog::from_bytes(&unaligned),
        Err(VerbaError::UnalignedTable(_, 33))
    ));
}
