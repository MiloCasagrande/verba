// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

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
    let bad_magic = [b'B', b'A', b'D', b'!', 2, 0, 0, 0, 1, 0, 0, 0, 32, 0, 0, 0];
    assert!(matches!(
        Catalog::from_bytes(&bad_magic),
        Err(VerbaError::CorruptedBinary(_))
    ));

    // 3. Unaligned CLDR table offset
    let mut unaligned = vec![0u8; 48];
    unaligned[0..4].copy_from_slice(b"VERB");
    unaligned[4..6].copy_from_slice(&2u16.to_le_bytes()); // version 2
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

#[test]
fn test_corrupted_offsets_do_not_panic() {
    let repo_root = Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .unwrap()
        .parent()
        .unwrap();
    let valid_bytes = fs::read(repo_root.join("testdata/fixtures/minimal.smo")).unwrap();

    let loc_dir_off = u64::from_le_bytes(valid_bytes[24..32].try_into().unwrap()) as usize;
    let msg_count = u32::from_le_bytes(valid_bytes[loc_dir_off + 20..loc_dir_off + 24].try_into().unwrap()) as usize;
    let idx_off = u64::from_le_bytes(valid_bytes[loc_dir_off + 24..loc_dir_off + 32].try_into().unwrap()) as usize;

    let mut static_entry_off = None;
    for m in 0..msg_count {
        let pos = idx_off + m * 16;
        if valid_bytes[pos + 12] == 0 {
            static_entry_off = Some(
                u32::from_le_bytes(valid_bytes[pos + 8..pos + 12].try_into().unwrap()) as usize,
            );
            break;
        }
    }
    let static_entry_off = static_entry_off.expect("static entry in minimal.smo");

    // Static variant: [count u16][pad u16][type u8][pad 3][str_offset u32][str_len u32]
    let (str_off_pos, str_len_pos) = (static_entry_off + 8, static_entry_off + 12);

    // 1. Out-of-bounds static str_offset must not panic
    let mut bad_str = valid_bytes.clone();
    bad_str[str_off_pos..str_off_pos + 4].copy_from_slice(&0xFFFF_FFF0u32.to_le_bytes());
    let cat = Catalog::from_bytes(&bad_str).unwrap();
    assert_eq!(cat.lookup(None, "hello_world"), None);
    assert_eq!(cat.resolve("hello_world", None, None), ""); // the corrupted segment is skipped, as in Go and C

    // 2. Entry offset at EOF (8-byte aligned, truncated) must be rejected
    let mut eof_entry = valid_bytes.clone();
    let eof_val = eof_entry.len() as u32;
    eof_entry[idx_off + 8..idx_off + 12].copy_from_slice(&eof_val.to_le_bytes());
    assert!(matches!(
        Catalog::from_bytes(&eof_entry),
        Err(VerbaError::CorruptedBinary(_))
    ));

    // 3. Unknown entry type must be rejected
    let mut bad_type = valid_bytes.clone();
    bad_type[idx_off + 12] = 99;
    assert!(matches!(
        Catalog::from_bytes(&bad_type),
        Err(VerbaError::CorruptedBinary(_))
    ));

    // 4. Partial string-pool overrun (str_offset < len, str_offset + str_len > len)
    let mut partial_str = valid_bytes.clone();
    let near_eof = (partial_str.len() - 2) as u32;
    partial_str[str_off_pos..str_off_pos + 4].copy_from_slice(&near_eof.to_le_bytes());
    partial_str[str_len_pos..str_len_pos + 4].copy_from_slice(&10u32.to_le_bytes());
    let cat_partial = Catalog::from_bytes(&partial_str).unwrap();
    assert_eq!(cat_partial.lookup(None, "hello_world"), None);

    // 5. Huge message_count (0x1000_0000) must be rejected without 32-bit usize overflow
    let mut huge_cnt = valid_bytes.clone();
    huge_cnt[loc_dir_off + 20..loc_dir_off + 24].copy_from_slice(&0x1000_0000u32.to_le_bytes());
    assert!(matches!(
        Catalog::from_bytes(&huge_cnt),
        Err(VerbaError::CorruptedBinary(_))
    ));
}

#[test]
fn test_cyclic_fallback_and_parent_inheritance() {
    let repo_root = Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .unwrap()
        .parent()
        .unwrap();
    let valid_bytes = fs::read(repo_root.join("testdata/fixtures/minimal.smo")).unwrap();

    // 1. Cyclic fallback_idx (0 -> 0) must terminate immediately
    let mut cyclic = valid_bytes.clone();
    cyclic[48..50].copy_from_slice(&0x0000u16.to_le_bytes());
    let cat = Catalog::from_bytes(&cyclic).unwrap();
    assert_eq!(cat.resolve("missing_key", None, None), "missing_key");
    assert_eq!(cat.lookup(None, "missing_key"), None);

    // 2. Parent locale inheritance: locale 0 (0 msgs, fallback_idx=1) -> locale 1
    let orig_len = valid_bytes.len();
    let loc_dir_off = u64::from_le_bytes(valid_bytes[24..32].try_into().unwrap()) as usize;
    let mut two_loc = vec![0u8; orig_len + 80];
    two_loc[..orig_len].copy_from_slice(&valid_bytes);
    two_loc[8..10].copy_from_slice(&2u16.to_le_bytes());
    two_loc[24..32].copy_from_slice(&(orig_len as u64).to_le_bytes());
    two_loc[orig_len..orig_len + 5].copy_from_slice(b"en_GB");
    two_loc[orig_len + 16..orig_len + 18].copy_from_slice(&1u16.to_le_bytes());
    two_loc[orig_len + 40..orig_len + 80].copy_from_slice(&valid_bytes[loc_dir_off..loc_dir_off + 40]);

    let inh_cat = Catalog::from_bytes(&two_loc).unwrap();
    assert_eq!(inh_cat.lookup(None, "hello_world"), Some("Hello, World!"));
    assert_eq!(inh_cat.resolve("hello_world", None, None), "Hello, World!");
}
