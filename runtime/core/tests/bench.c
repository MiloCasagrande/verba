// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

#define _POSIX_C_SOURCE 200809L /* strdup, clock_gettime */

#include "verba.h"

#include <stdio.h>
#include <stdlib.h>
#include <time.h>

static double get_time_ns(void) {
    struct timespec ts;
    clock_gettime(CLOCK_MONOTONIC, &ts);
    return (double)ts.tv_sec * 1e9 + (double)ts.tv_nsec;
}

int main(int argc, char** argv) {
    const char* smo_path = "../../testdata/fixtures/minimal.smo";
    if (argc > 1) {
        smo_path = argv[1];
    }

    verba_catalog_t* cat = verba_load_file(smo_path);
    if (!cat) {
        fprintf(stderr, "Failed to load %s\n", smo_path);
        return 1;
    }

    // Warm-up
    for (int i = 0; i < 10000; i++) {
        verba_lookup(cat, NULL, "hello_world", NULL);
    }

    const int iterations = 10000000;
    double start = get_time_ns();
    for (int i = 0; i < iterations; i++) {
        const char* s = verba_lookup(cat, NULL, "hello_world", NULL);
        (void)s;
    }
    double elapsed = get_time_ns() - start;
    double ns_per_op = elapsed / iterations;
    double mops = (double)iterations / (elapsed / 1e9) / 1e6;

    printf("C Core Reader:\n");
    printf("  BenchmarkStaticLookup: %.2f ns/op (%.2f M ops/sec)\n", ns_per_op, mops);

    // Dynamic resolution benchmark
    const int dyn_iterations = 2000000;
    start = get_time_ns();
    for (int i = 0; i < dyn_iterations; i++) {
        const char* s = verba_resolve(cat, "items_count", "cart", "count=5");
        (void)s;
    }
    elapsed = get_time_ns() - start;
    double dyn_ns_per_op = elapsed / dyn_iterations;
    double dyn_mops = (double)dyn_iterations / (elapsed / 1e9) / 1e6;

    printf("  BenchmarkDynamicResolve: %.2f ns/op (%.2f M ops/sec)\n", dyn_ns_per_op, dyn_mops);

    verba_free(cat);
    return 0;
}
