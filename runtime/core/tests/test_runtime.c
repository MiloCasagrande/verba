// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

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

    // Named arguments are matched by name, whatever their order
    verba_arg_t named[] = {{"count", "3"}, {"name", "Eve"}};
    char named_buf[64];
    verba_resolve_args(cat, named_buf, sizeof(named_buf), "welcome_user", NULL, named, 2);
    TEST_ASSERT(strcmp(named_buf, "Welcome back, Eve!") == 0, "welcome_user picks the name argument");
    verba_resolve_args(cat, named_buf, sizeof(named_buf), "welcome_user", NULL, NULL, 0);
    TEST_ASSERT(strcmp(named_buf, "Welcome back, {name}!") == 0, "missing argument renders as {name}");

    // Truncation keeps the output NUL-terminated
    char tiny[6];
    verba_resolve_args(cat, tiny, sizeof(tiny), "hello_world", NULL, NULL, 0);
    TEST_ASSERT(strcmp(tiny, "Hello") == 0, "output truncated to buffer size");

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
    uint8_t bad_magic[32] = {'B', 'A', 'D', '!', 2, 0, 0, 0, 1, 0, 0, 0, 32, 0, 0, 0};
    verba_catalog_t* cat2 = verba_load_bytes(bad_magic, sizeof(bad_magic));
    TEST_ASSERT(cat2 == NULL, "invalid magic rejected");

    // 3. Unaligned CLDR table offset (e.g. offset 33 instead of 32)
    uint8_t unaligned[32] = {
        'V', 'E', 'R', 'B', // magic
        2, 0,               // version 2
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

static int test_corrupted_offsets(const char* smo_path) {
    FILE* f = fopen(smo_path, "rb");
    TEST_ASSERT(f != NULL, "open minimal.smo for corruption test");
    fseek(f, 0, SEEK_END);
    long sz = ftell(f);
    fseek(f, 0, SEEK_SET);
    TEST_ASSERT(sz > 32, "minimal.smo size > 32");

    uint8_t* buf = (uint8_t*)malloc((size_t)sz);
    TEST_ASSERT(buf != NULL, "malloc buffer");
    size_t nread = fread(buf, 1, (size_t)sz, f);
    fclose(f);
    TEST_ASSERT(nread == (size_t)sz, "read minimal.smo bytes");

    uint64_t loc_dir_off = (uint64_t)buf[24] | ((uint64_t)buf[25] << 8) |
                           ((uint64_t)buf[26] << 16) | ((uint64_t)buf[27] << 24);
    uint32_t msg_count = (uint32_t)buf[loc_dir_off + 20] | ((uint32_t)buf[loc_dir_off + 21] << 8) |
                         ((uint32_t)buf[loc_dir_off + 22] << 16) | ((uint32_t)buf[loc_dir_off + 23] << 24);
    uint64_t idx_off = (uint64_t)buf[loc_dir_off + 24] | ((uint64_t)buf[loc_dir_off + 25] << 8) |
                       ((uint64_t)buf[loc_dir_off + 26] << 16) | ((uint64_t)buf[loc_dir_off + 27] << 24);

    uint32_t static_entry_off = 0;
    for (uint32_t m = 0; m < msg_count; m++) {
        size_t pos = (size_t)(idx_off + (uint64_t)m * 16);
        if (buf[pos + 12] == 0) {
            static_entry_off = (uint32_t)buf[pos + 8] | ((uint32_t)buf[pos + 9] << 8) |
                               ((uint32_t)buf[pos + 10] << 16) | ((uint32_t)buf[pos + 11] << 24);
            break;
        }
    }
    TEST_ASSERT(static_entry_off > 0, "found static entry in minimal.smo");

    /* 1. Mutate the static segment's str_offset (variant + 8) to 0xFFFFFFF0 (out of bounds) */
    uint8_t* bad_str = (uint8_t*)malloc((size_t)sz);
    TEST_ASSERT(bad_str != NULL, "malloc bad_str");
    memcpy(bad_str, buf, (size_t)sz);
    bad_str[static_entry_off + 8] = 0xF0;
    bad_str[static_entry_off + 9] = 0xFF;
    bad_str[static_entry_off + 10] = 0xFF;
    bad_str[static_entry_off + 11] = 0xFF;

    verba_catalog_t* cat = verba_load_bytes(bad_str, (size_t)sz);
    TEST_ASSERT(cat != NULL, "load catalog with out-of-bounds str_offset");

    size_t out_len = 0;
    const char* lk = verba_lookup(cat, NULL, "hello_world", &out_len);
    TEST_ASSERT(lk == NULL, "verba_lookup returns NULL on out-of-bounds str_offset");

    const char* rs = verba_resolve(cat, "hello_world", NULL, NULL);
    TEST_ASSERT(rs != NULL && strcmp(rs, "") == 0, "verba_resolve skips the out-of-bounds segment");
    verba_free(cat);
    free(bad_str);

    /* 2. Entry offset at EOF must be rejected at load time */
    uint8_t* eof_entry = (uint8_t*)malloc((size_t)sz);
    TEST_ASSERT(eof_entry != NULL, "malloc eof_entry");
    memcpy(eof_entry, buf, (size_t)sz);
    uint32_t eof_val = (uint32_t)sz;
    eof_entry[idx_off + 8] = (uint8_t)(eof_val & 0xFF);
    eof_entry[idx_off + 9] = (uint8_t)((eof_val >> 8) & 0xFF);
    eof_entry[idx_off + 10] = (uint8_t)((eof_val >> 16) & 0xFF);
    eof_entry[idx_off + 11] = (uint8_t)((eof_val >> 24) & 0xFF);
    TEST_ASSERT(verba_load_bytes(eof_entry, (size_t)sz) == NULL, "entry_offset at EOF rejected");
    free(eof_entry);

    /* 3. Unknown entry_type must be rejected at load time */
    uint8_t* bad_type = (uint8_t*)malloc((size_t)sz);
    TEST_ASSERT(bad_type != NULL, "malloc bad_type");
    memcpy(bad_type, buf, (size_t)sz);
    bad_type[idx_off + 12] = 99;
    TEST_ASSERT(verba_load_bytes(bad_type, (size_t)sz) == NULL, "unknown entry_type rejected");
    free(bad_type);

    /* 4. Cyclic fallback_idx (0 -> 0) must terminate immediately */
    uint8_t* cyclic = (uint8_t*)malloc((size_t)sz);
    TEST_ASSERT(cyclic != NULL, "malloc cyclic");
    memcpy(cyclic, buf, (size_t)sz);
    cyclic[loc_dir_off + 16] = 0x00;
    cyclic[loc_dir_off + 17] = 0x00;
    verba_catalog_t* cyclic_cat = verba_load_bytes(cyclic, (size_t)sz);
    TEST_ASSERT(cyclic_cat != NULL, "load cyclic fallback catalog");
    const char* cyc_res = verba_resolve(cyclic_cat, "missing_key", NULL, NULL);
    TEST_ASSERT(cyc_res != NULL && strcmp(cyc_res, "missing_key") == 0, "cyclic fallback returns missing_key without hanging");
    verba_free(cyclic_cat);
    free(cyclic);

    /* 5. Parent locale inheritance: locale 0 (0 msgs, fallback_idx=1) -> locale 1 */
    size_t ext_sz = (size_t)sz + 80;
    uint8_t* two_loc = (uint8_t*)calloc(1, ext_sz);
    TEST_ASSERT(two_loc != NULL, "calloc two_loc 80");
    memcpy(two_loc, buf, (size_t)sz);
    two_loc[8] = 2;
    two_loc[9] = 0;
    two_loc[24] = (uint8_t)(sz & 0xFF);
    two_loc[25] = (uint8_t)((sz >> 8) & 0xFF);
    two_loc[26] = (uint8_t)((sz >> 16) & 0xFF);
    two_loc[27] = (uint8_t)((sz >> 24) & 0xFF);
    memcpy(two_loc + sz, "en_GB", 5);
    two_loc[sz + 16] = 1;
    two_loc[sz + 17] = 0;
    memcpy(two_loc + sz + 40, buf + loc_dir_off, 40);

    verba_catalog_t* inh_cat = verba_load_bytes(two_loc, ext_sz);
    TEST_ASSERT(inh_cat != NULL, "load 2-locale inheritance catalog");
    size_t inh_len = 0;
    const char* inh_lk = verba_lookup(inh_cat, NULL, "hello_world", &inh_len);
    TEST_ASSERT(inh_lk != NULL && inh_len == 13 && strncmp(inh_lk, "Hello, World!", 13) == 0, "verba_lookup traverses fallback_idx");
    const char* inh_rs = verba_resolve(inh_cat, "hello_world", NULL, NULL);
    TEST_ASSERT(inh_rs != NULL && strcmp(inh_rs, "Hello, World!") == 0, "verba_resolve traverses fallback_idx");
    verba_free(inh_cat);
    free(two_loc);

    free(buf);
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
    if (test_corrupted_offsets(smo_path) != 0) return 1;

    printf("PASS: All %d assertions passed successfully!\n", g_tests_passed);
    return 0;
}
