#!/usr/bin/env python3
# SPDX-FileCopyrightText: 2026 Milo Casagrande
# SPDX-License-Identifier: MPL-2.0

"""Benchmark harness for Python Verba runtime."""

from pathlib import Path
import sys
import time

repo_root = Path(__file__).resolve().parent.parent.parent.parent
sys.path.insert(0, str(repo_root / "runtime" / "python"))

from verba import Catalog

smo_path = repo_root / "testdata" / "fixtures" / "minimal.smo"
cat = Catalog.from_file(smo_path)

# Warm-up
for _ in range(10000):
    cat.lookup("", "hello_world")

iterations = 1000000
start = time.perf_counter_ns()
for _ in range(iterations):
    s = cat.lookup("", "hello_world")
    if not s:
        raise ValueError("not found")
elapsed_ns = time.perf_counter_ns() - start
ns_per_op = elapsed_ns / iterations
mops = iterations / (elapsed_ns / 1e9) / 1e6

print("Python Zero-Parser Runtime (memoryview):")
print(f"  BenchmarkStaticLookup: {ns_per_op:.2f} ns/op ({mops:.2f} M ops/sec)")

dyn_iterations = 500000
start = time.perf_counter_ns()
for _ in range(dyn_iterations):
    s = cat.t("items_count", {"count": 5}, context="cart")
    if not s:
        raise ValueError("not found")
elapsed_ns = time.perf_counter_ns() - start
dyn_ns_per_op = elapsed_ns / dyn_iterations
dyn_mops = dyn_iterations / (elapsed_ns / 1e9) / 1e6

print(f"  BenchmarkDynamicResolve: {dyn_ns_per_op:.2f} ns/op ({dyn_mops:.2f} M ops/sec)")
