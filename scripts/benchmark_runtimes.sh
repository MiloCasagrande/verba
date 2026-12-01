#!/usr/bin/env bash
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: GPL-3.0-or-later

# benchmark_runtimes.sh — Comparative cross-runtime performance benchmarking suite.

set -e

REPO_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
cd "$REPO_ROOT"

echo "======================================================================"
echo " Verba Cross-Runtime Empirical Benchmarks"
echo " Platform: $(uname -s) $(uname -m)"
echo "======================================================================"
echo ""

echo "--- 1. Go Zero-Allocation Runtime ---"
go test -bench=BenchmarkStatic -benchmem ./runtime/go/... | grep -E "Benchmark|cpu|pkg" || true
echo ""

echo "--- 2. Native C Core Reader (C99, Apple Clang -O3) ---"
make -C runtime/core bench --quiet
make -C runtime/core clean --quiet
echo ""

echo "--- 3. Rust Zero-Copy Runtime (cargo --release) ---"
cargo run --release --manifest-path runtime/rust/Cargo.toml --example bench --quiet
echo ""

echo "--- 4. JavaScript / TypeScript Runtime (Node.js V8) ---"
# ponytail: install & build dist/index.js on demand if missing on a fresh clone
if [ ! -f runtime/js/dist/index.js ]; then
    [ -d runtime/js/node_modules ] || npm --prefix runtime/js ci --silent
    npm --prefix runtime/js run build --silent
fi
node runtime/js/test/bench.mjs
echo ""

echo "--- 5. Python Zero-Parser Runtime (memoryview) ---"
python3 runtime/python/tests/bench.py
echo ""

echo "======================================================================"
echo " Benchmark suite completed successfully."
echo "======================================================================"
