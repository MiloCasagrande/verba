// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

use serde::Deserialize;
use std::collections::HashMap;
use std::env;
use std::fs;
use std::path::Path;
use verba::OwnedCatalog;

#[derive(Deserialize)]
struct TestCase {
    id: String,
    #[serde(default)]
    context: String,
    #[serde(default)]
    args: HashMap<String, serde_json::Value>,
}

fn main() {
    let args: Vec<String> = env::args().collect();
    if args.len() < 3 {
        eprintln!("Usage: runner <smo_file> <cases_json>");
        std::process::exit(1);
    }

    let smo_path = &args[1];
    let cases_arg = &args[2];

    let cases_raw = if Path::new(cases_arg).exists() {
        fs::read_to_string(cases_arg).expect("failed reading cases file")
    } else {
        cases_arg.clone()
    };

    let cases: Vec<TestCase> = serde_json::from_str(&cases_raw).expect("failed parsing test cases JSON");

    let owned = OwnedCatalog::from_file(smo_path).expect("failed loading sMO catalog");
    let cat = owned.catalog();

    let mut results = Vec::with_capacity(cases.len());

    for c in cases {
        let ctx = if c.context.is_empty() { None } else { Some(c.context.as_str()) };
        let mut string_args = HashMap::new();
        for (k, v) in c.args {
            match v {
                serde_json::Value::String(s) => { string_args.insert(k, s); },
                serde_json::Value::Number(n) => { string_args.insert(k, n.to_string()); },
                serde_json::Value::Bool(b) => { string_args.insert(k, b.to_string()); },
                _ => { string_args.insert(k, v.to_string()); }
            }
        }
        let res = cat.resolve(&c.id, ctx, Some(&string_args));
        results.push(res.into_owned());
    }

    let out = serde_json::to_string(&results).expect("failed serializing results");
    println!("{out}");
}
