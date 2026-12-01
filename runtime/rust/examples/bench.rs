// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

use std::path::Path;
use std::time::Instant;
use verba::OwnedCatalog;

fn main() {
    let repo_root = Path::new(env!("CARGO_MANIFEST_DIR"))
        .parent()
        .unwrap()
        .parent()
        .unwrap();
    let smo_path = repo_root.join("testdata/fixtures/minimal.smo");

    let owned = OwnedCatalog::from_file(&smo_path).expect("failed loading minimal.smo");
    let cat = owned.catalog();

    // Warm-up
    for _ in 0..10_000 {
        let _ = cat.lookup(None, "hello_world");
    }

    let iterations = 10_000_000;
    let start = Instant::now();
    for _ in 0..iterations {
        let s = cat.lookup(None, "hello_world");
        std::hint::black_box(s);
    }
    let elapsed = start.elapsed();
    let ns_per_op = (elapsed.as_nanos() as f64) / (iterations as f64);
    let mops = (iterations as f64) / elapsed.as_secs_f64() / 1e6;

    println!("Rust Zero-Copy Reader:");
    println!("  BenchmarkStaticLookup: {ns_per_op:.2} ns/op ({mops:.2} M ops/sec)");

    let dyn_iterations = 2_000_000;
    let start = Instant::now();
    for _ in 0..dyn_iterations {
        let s = cat.resolve_str("items_count", Some("cart"), Some("count=5"));
        std::hint::black_box(s);
    }
    let elapsed = start.elapsed();
    let dyn_ns_per_op = (elapsed.as_nanos() as f64) / (dyn_iterations as f64);
    let dyn_mops = (dyn_iterations as f64) / elapsed.as_secs_f64() / 1e6;

    println!("  BenchmarkDynamicResolve: {dyn_ns_per_op:.2} ns/op ({dyn_mops:.2} M ops/sec)");
}
