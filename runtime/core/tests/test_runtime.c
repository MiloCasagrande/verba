/**
 * @file test_runtime.c
 * @brief Test suite for Verba native C core runtime.
 */

#include "verba.h"

#include <assert.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static int g_tests_run = 0;
static int g_tests_passed = 0;

#define TEST_ASSERT(cond, msg) do { \
    g_tests_run++; \
    if (!(cond)) { \
        fprintf(stderr, "FAIL: %s (line %d): %s\n", __func__, __LINE__, msg); \
        return 1; \
    } else { \
        g_tests_passed++; \
    } \
} while (0)

static int test_xxhash64_canonical(void) {
    // "\x00hello_world"
    const char* key = "\0hello_world";
    uint64_t h = verba_xxhash64((const uint8_t*)key, 12, 0);
    // In minimal.smo: hash_hello = xxhash64(b"\x00hello_world")
    uint64_t expected = verba_hash_key(NULL, "hello_world");
    TEST_ASSERT(h == expected, "verba_hash_key matches xxhash64");
    TEST_ASSERT(h != 0, "hash must not be zero");

    uint64_t h_items = verba_hash_key("cart", "items_count");
    TEST_ASSERT(h_items != 0 && h_items != h, "contextual hash is unique");
    return 0;
}

static int test_golden_smo_minimal(const char* smo_path) {
    verba_catalog_t* cat = verba_load_file(smo_path);
    TEST_ASSERT(cat != NULL, "catalog loaded from minimal.smo");

    // Case 1: hello_world (static)
    const char* r1 = verba_resolve(cat, "hello_world", NULL, NULL);
    TEST_ASSERT(r1 != NULL, "r1 not null");
    TEST_ASSERT(strcmp(r1, "Hello, World!") == 0, "hello_world matches 'Hello, World!'");

    // Case 2: welcome_user (parameterized)
    const char* r2 = verba_resolve(cat, "welcome_user", NULL, "name=Alice");
    TEST_ASSERT(r2 != NULL, "r2 not null");
    TEST_ASSERT(strcmp(r2, "Welcome back, Alice!") == 0, "welcome_user matches 'Welcome back, Alice!'");

    // Case 3: items_count singular (dynamic selector plural=one)
    const char* r3 = verba_resolve(cat, "items_count", "cart", "count=1");
    TEST_ASSERT(r3 != NULL, "r3 not null");
    TEST_ASSERT(strcmp(r3, "You have 1 item in your cart.") == 0, "items_count=1 matches 'You have 1 item in your cart.'");

    // Case 4: items_count plural (dynamic selector plural=other)
    const char* r4 = verba_resolve(cat, "items_count", "cart", "count=5");
    TEST_ASSERT(r4 != NULL, "r4 not null");
    TEST_ASSERT(strcmp(r4, "You have 5 items in your cart.") == 0, "items_count=5 matches 'You have 5 items in your cart.'");

    // Zero-copy lookup
    size_t len = 0;
    const char* static_ptr = verba_lookup(cat, NULL, "hello_world", &len);
    TEST_ASSERT(static_ptr != NULL, "verba_lookup found static entry");
    TEST_ASSERT(len == 13, "verba_lookup length is 13");
    TEST_ASSERT(strncmp(static_ptr, "Hello, World!", 13) == 0, "static_ptr content matches");

    // Fallback on missing key
    const char* r_fallback = verba_resolve(cat, "unregistered_key", NULL, NULL);
    TEST_ASSERT(strcmp(r_fallback, "unregistered_key") == 0, "fallback returns msgid");

    // Resolve into caller buffer
    char out_buf[128];
    size_t written = verba_resolve_buf(cat, out_buf, sizeof(out_buf), "welcome_user", NULL, "name=Bob");
    TEST_ASSERT(written > 0, "verba_resolve_buf wrote bytes");
    TEST_ASSERT(strcmp(out_buf, "Welcome back, Bob!") == 0, "out_buf matches 'Welcome back, Bob!'");

    // Resolve allocated
    char* alloc_str = verba_resolve_alloc(cat, "items_count", "cart", "count=42");
    TEST_ASSERT(alloc_str != NULL, "verba_resolve_alloc returned string");
    TEST_ASSERT(strcmp(alloc_str, "You have 42 items in your cart.") == 0, "alloc_str matches 'You have 42 items in your cart.'");
    verba_free_str(alloc_str);

    verba_free(cat);
    return 0;
}

static int test_malformed_smo(void) {
    // 1. Buffer too short
    uint8_t short_buf[16] = {0};
    verba_catalog_t* cat1 = verba_load_bytes(short_buf, sizeof(short_buf));
    TEST_ASSERT(cat1 == NULL, "short buffer rejected");

    // 2. Invalid magic
    uint8_t bad_magic[32] = {'B', 'A', 'D', '!', 1, 0, 0, 0, 1, 0, 0, 0, 32, 0, 0, 0};
    verba_catalog_t* cat2 = verba_load_bytes(bad_magic, sizeof(bad_magic));
    TEST_ASSERT(cat2 == NULL, "invalid magic rejected");

    // 3. Unaligned CLDR table offset (e.g. offset 33 instead of 32)
    uint8_t unaligned[32] = {
        'V', 'E', 'R', 'B', // magic
        1, 0,               // version 1
        0, 0,               // flags 0
        1, 0,               // 1 locale
        0, 0,               // reserved
        32, 0, 0, 0,        // header size 32
        33, 0, 0, 0, 0, 0, 0, 0, // cldr offset 33 (unaligned!)
        48, 0, 0, 0, 0, 0, 0, 0  // locale dir offset 48
    };
    verba_catalog_t* cat3 = verba_load_bytes(unaligned, sizeof(unaligned));
    TEST_ASSERT(cat3 == NULL, "unaligned table offset rejected");

    return 0;
}

int main(int argc, char** argv) {
    const char* smo_path = "../../testdata/fixtures/minimal.smo";
    if (argc > 1) {
        smo_path = argv[1];
    }

    printf("=== Running Verba Native C Test Suite ===\n");

    if (test_xxhash64_canonical() != 0) return 1;
    if (test_golden_smo_minimal(smo_path) != 0) return 1;
    if (test_malformed_smo() != 0) return 1;

    printf("PASS: All %d assertions passed successfully!\n", g_tests_passed);
    return 0;
}
