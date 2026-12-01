// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

/**
 * @file verba.c
 * @brief High-precision, zero-parser localization runtime for sMO binaries.
 */

#include "verba.h"

#include <ctype.h>
#include <errno.h>
#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

#if defined(__STDC_VERSION__) && __STDC_VERSION__ >= 201112L
  #define VERBA_THREAD_LOCAL _Thread_local
#elif defined(__GNUC__) || defined(__clang__)
  #define VERBA_THREAD_LOCAL __thread
#else
  #define VERBA_THREAD_LOCAL
#endif

/* BiDi Unicode Isolates (UTF-8) */
static const char BIDI_FSI[] = "\xE2\x81\xA8"; /* U+2068 First Strong Isolate */
static const char BIDI_PDI[] = "\xE2\x81\xA9"; /* U+2069 Pop Directional Isolate */

/* xxHash64 Constants */
static const uint64_t PRIME64_1 = 11400714785074694791ULL;
static const uint64_t PRIME64_2 = 14029467366897019727ULL;
static const uint64_t PRIME64_3 = 1609587929392839161ULL;
static const uint64_t PRIME64_4 = 9650029242287828579ULL;
static const uint64_t PRIME64_5 = 2870177450012600261ULL;

/* CLDR Plural Categories */
#define CATEGORY_ZERO  0
#define CATEGORY_ONE   1
#define CATEGORY_TWO   2
#define CATEGORY_FEW   3
#define CATEGORY_MANY  4
#define CATEGORY_OTHER 5

/* Little-Endian Byte Readers */
static inline uint16_t read_u16_le(const uint8_t* p) {
    return (uint16_t)((uint16_t)p[0] | ((uint16_t)p[1] << 8));
}

static inline uint32_t read_u32_le(const uint8_t* p) {
    return (uint32_t)((uint32_t)p[0] |
                      ((uint32_t)p[1] << 8) |
                      ((uint32_t)p[2] << 16) |
                      ((uint32_t)p[3] << 24));
}

static inline uint64_t read_u64_le(const uint8_t* p) {
    return (uint64_t)((uint64_t)p[0] |
                      ((uint64_t)p[1] << 8) |
                      ((uint64_t)p[2] << 16) |
                      ((uint64_t)p[3] << 24) |
                      ((uint64_t)p[4] << 32) |
                      ((uint64_t)p[5] << 40) |
                      ((uint64_t)p[6] << 48) |
                      ((uint64_t)p[7] << 56));
}

static inline uint64_t rol64(uint64_t x, int r) {
    return (x << r) | (x >> (64 - r));
}

static inline uint64_t round64(uint64_t acc, uint64_t val) {
    acc += val * PRIME64_2;
    acc = rol64(acc, 31);
    acc *= PRIME64_1;
    return acc;
}

static inline uint64_t merge_round64(uint64_t acc, uint64_t val) {
    val = round64(0, val);
    acc ^= val;
    acc = acc * PRIME64_1 + PRIME64_4;
    return acc;
}

uint64_t verba_xxhash64(const uint8_t* data, size_t len, uint64_t seed) {
    size_t idx = 0;
    uint64_t h64;

    if (len >= 32) {
        uint64_t v1 = seed + PRIME64_1 + PRIME64_2;
        uint64_t v2 = seed + PRIME64_2;
        uint64_t v3 = seed;
        uint64_t v4 = seed - PRIME64_1;

        size_t limit = len - 32;
        while (idx <= limit) {
            v1 = round64(v1, read_u64_le(data + idx));
            v2 = round64(v2, read_u64_le(data + idx + 8));
            v3 = round64(v3, read_u64_le(data + idx + 16));
            v4 = round64(v4, read_u64_le(data + idx + 24));
            idx += 32;
        }

        h64 = rol64(v1, 1) + rol64(v2, 7) + rol64(v3, 12) + rol64(v4, 18);
        h64 = merge_round64(h64, v1);
        h64 = merge_round64(h64, v2);
        h64 = merge_round64(h64, v3);
        h64 = merge_round64(h64, v4);
    } else {
        h64 = seed + PRIME64_5;
    }

    h64 += (uint64_t)len;

    while (idx + 8 <= len) {
        uint64_t k1 = round64(0, read_u64_le(data + idx));
        h64 ^= k1;
        h64 = rol64(h64, 27) * PRIME64_1 + PRIME64_4;
        idx += 8;
    }

    if (idx + 4 <= len) {
        uint64_t k1 = (uint64_t)read_u32_le(data + idx);
        h64 ^= k1 * PRIME64_1;
        h64 = rol64(h64, 23) * PRIME64_2 + PRIME64_3;
        idx += 4;
    }

    while (idx < len) {
        uint64_t k1 = (uint64_t)data[idx];
        h64 ^= k1 * PRIME64_5;
        h64 = rol64(h64, 11) * PRIME64_1;
        idx += 1;
    }

    h64 ^= h64 >> 33;
    h64 *= PRIME64_2;
    h64 ^= h64 >> 29;
    h64 *= PRIME64_3;
    h64 ^= h64 >> 32;

    return h64;
}

uint64_t verba_hash_key(const char* context, const char* msgid) {
    if (!msgid) return 0;
    size_t ctx_len = context ? strlen(context) : 0;
    size_t id_len = strlen(msgid);
    size_t total = ctx_len + 1 + id_len;

    uint8_t stack_buf[256];
    uint8_t* buf = stack_buf;
    if (total > sizeof(stack_buf)) {
        buf = (uint8_t*)malloc(total);
        if (!buf) return 0;
    }

    if (ctx_len > 0) {
        memcpy(buf, context, ctx_len);
    }
    buf[ctx_len] = '\0';
    memcpy(buf + ctx_len + 1, msgid, id_len);

    uint64_t h = verba_xxhash64(buf, total, 0);

    if (buf != stack_buf) {
        free(buf);
    }
    return h;
}

/* Locale Entry & Catalog Structure */
typedef struct {
    char id[16];
    uint16_t fallback_idx;
    uint32_t message_count;
    uint64_t index_table_offset;
    bool is_rtl;
} verba_locale_entry_t;

struct verba_catalog {
    const uint8_t* data;
    size_t size;
    bool owns_data;
    uint16_t flags;
    uint64_t cldr_table_offset;
    size_t cldr_table_size;
    uint16_t locale_count;
    verba_locale_entry_t* locales;
};

static bool is_rtl_locale(const char* locale) {
    if (!locale) return false;
    char lang[16] = {0};
    size_t i = 0;
    while (locale[i] && locale[i] != '_' && locale[i] != '-' && i < 15) {
        lang[i] = (char)tolower((unsigned char)locale[i]);
        i++;
    }
    lang[i] = '\0';

    static const char* rtl_langs[] = {
        "ar", "he", "fa", "ur", "yi", "ps", "sd", "ug", NULL
    };
    for (int k = 0; rtl_langs[k] != NULL; k++) {
        if (strcmp(lang, rtl_langs[k]) == 0) {
            return true;
        }
    }
    return false;
}

verba_catalog_t* verba_load_bytes_borrowed(const uint8_t* data, size_t len) {
    if (!data || len < 32) {
        return NULL;
    }

    /* 1. Header Validation (strictly 32 bytes) */
    if (memcmp(data, VERBA_SMO_MAGIC, VERBA_SMO_MAGIC_LEN) != 0) {
        return NULL;
    }

    uint16_t version = read_u16_le(data + 4);
    if (version != VERBA_VERSION_CURRENT) {
        return NULL;
    }

    uint16_t flags = read_u16_le(data + 6);
    uint16_t locale_count = read_u16_le(data + 8);
    if (locale_count == 0) {
        return NULL;
    }

    uint32_t header_size = read_u32_le(data + 12);
    if (header_size != 32) {
        return NULL;
    }

    uint64_t cldr_offset = read_u64_le(data + 16);
    if ((cldr_offset % 8 != 0) || (cldr_offset > len)) {
        return NULL;
    }

    uint64_t locale_dir_offset = read_u64_le(data + 24);
    if ((locale_dir_offset % 8 != 0) || (locale_dir_offset > len)) {
        return NULL;
    }

    size_t cldr_size = 0;
    if (locale_dir_offset >= cldr_offset) {
        cldr_size = (size_t)(locale_dir_offset - cldr_offset);
    }

    /* 2. Locale Directory Validation */
    size_t loc_entry_size = 24;
    if (locale_dir_offset + (uint64_t)locale_count * loc_entry_size > len) {
        return NULL;
    }

    verba_locale_entry_t* locales = (verba_locale_entry_t*)calloc(locale_count, sizeof(verba_locale_entry_t));
    if (!locales) {
        return NULL;
    }

    for (uint16_t i = 0; i < locale_count; i++) {
        const uint8_t* p = data + locale_dir_offset + (uint64_t)i * loc_entry_size;
        char id_buf[9] = {0};
        memcpy(id_buf, p, 8);
        id_buf[8] = '\0';

        /* Trim trailing nulls */
        for (int k = 7; k >= 0; k--) {
            if (id_buf[k] == '\0') continue;
            break;
        }

        uint16_t fallback_idx = read_u16_le(p + 8);
        uint32_t msg_count = read_u32_le(p + 10);
        uint64_t idx_offset = read_u64_le(p + 16);

        if ((idx_offset % 8 != 0) || (idx_offset > len)) {
            free(locales);
            return NULL;
        }

        uint64_t idx_table_size = (uint64_t)msg_count * 16;
        if (idx_offset + idx_table_size > len) {
            free(locales);
            return NULL;
        }

        /* Verify 8-byte alignment and bounds of entry offsets in the index table */
        for (uint32_t m = 0; m < msg_count; m++) {
            const uint8_t* msg_p = data + idx_offset + (uint64_t)m * 16;
            uint32_t entry_offset = read_u32_le(msg_p + 8);
            if ((entry_offset % 8 != 0) || ((uint64_t)entry_offset > (uint64_t)len)) {
                free(locales);
                return NULL;
            }
            uint8_t entry_type = msg_p[12];
            uint64_t min_size = 0;
            switch (entry_type) {
                case VERBA_ENTRY_STATIC:
                    min_size = 7;
                    break;
                case VERBA_ENTRY_PARAMETERIZED:
                    min_size = 2;
                    break;
                case VERBA_ENTRY_DYNAMIC:
                    min_size = 12;
                    break;
                default:
                    free(locales);
                    return NULL;
            }
            if ((uint64_t)entry_offset + min_size > (uint64_t)len) {
                free(locales);
                return NULL;
            }
        }

        strncpy(locales[i].id, id_buf, sizeof(locales[i].id) - 1);
        locales[i].fallback_idx = fallback_idx;
        locales[i].message_count = msg_count;
        locales[i].index_table_offset = idx_offset;
        locales[i].is_rtl = is_rtl_locale(locales[i].id);
    }

    verba_catalog_t* cat = (verba_catalog_t*)malloc(sizeof(verba_catalog_t));
    if (!cat) {
        free(locales);
        return NULL;
    }

    cat->data = data;
    cat->size = len;
    cat->owns_data = false;
    cat->flags = flags;
    cat->cldr_table_offset = cldr_offset;
    cat->cldr_table_size = cldr_size;
    cat->locale_count = locale_count;
    cat->locales = locales;

    return cat;
}

verba_catalog_t* verba_load_bytes(const uint8_t* data, size_t len) {
    if (!data || len == 0) return NULL;
    uint8_t* copy = (uint8_t*)malloc(len);
    if (!copy) return NULL;
    memcpy(copy, data, len);

    verba_catalog_t* cat = verba_load_bytes_borrowed(copy, len);
    if (!cat) {
        free(copy);
        return NULL;
    }
    cat->owns_data = true;
    return cat;
}

verba_catalog_t* verba_load_file(const char* filepath) {
    if (!filepath) return NULL;
    FILE* fp = fopen(filepath, "rb");
    if (!fp) return NULL;

    if (fseek(fp, 0, SEEK_END) != 0) {
        fclose(fp);
        return NULL;
    }
    long size = ftell(fp);
    if (size <= 0) {
        fclose(fp);
        return NULL;
    }
    rewind(fp);

    uint8_t* buf = (uint8_t*)malloc((size_t)size);
    if (!buf) {
        fclose(fp);
        return NULL;
    }

    size_t read_bytes = fread(buf, 1, (size_t)size, fp);
    fclose(fp);

    if (read_bytes != (size_t)size) {
        free(buf);
        return NULL;
    }

    verba_catalog_t* cat = verba_load_bytes_borrowed(buf, (size_t)size);
    if (!cat) {
        free(buf);
        return NULL;
    }
    cat->owns_data = true;
    return cat;
}

void verba_free(verba_catalog_t* cat) {
    if (!cat) return;
    if (cat->locales) {
        free(cat->locales);
        cat->locales = NULL;
    }
    if (cat->owns_data && cat->data) {
        free((void*)cat->data);
        cat->data = NULL;
    }
    free(cat);
}

/* Binary Search in Catalog */
static bool binary_search_entry(const verba_catalog_t* cat,
                                const verba_locale_entry_t* loc,
                                uint64_t target_hash,
                                uint32_t* out_entry_offset,
                                uint8_t* out_entry_type) {
    if (!loc || loc->message_count == 0) return false;
    int low = 0;
    int high = (int)loc->message_count - 1;

    while (low <= high) {
        int mid = low + (high - low) / 2;
        const uint8_t* pos = cat->data + loc->index_table_offset + (uint64_t)mid * 16;
        uint64_t entry_hash = read_u64_le(pos);

        if (entry_hash == target_hash) {
            *out_entry_offset = read_u32_le(pos + 8);
            *out_entry_type = pos[12];
            return true;
        }
        if (entry_hash < target_hash) {
            low = mid + 1;
        } else {
            high = mid - 1;
        }
    }
    return false;
}

const char* verba_lookup(const verba_catalog_t* cat, const char* context, const char* msgid, size_t* out_len) {
    if (!cat || !msgid || cat->locale_count == 0) return NULL;
    uint64_t h = verba_hash_key(context, msgid);

    uint32_t entry_offset = 0;
    uint8_t entry_type = 0;
    bool found = false;
    size_t current_idx = 0;

    for (size_t hops = 0; hops < cat->locale_count && current_idx < cat->locale_count; hops++) {
        const verba_locale_entry_t* loc = &cat->locales[current_idx];
        if (binary_search_entry(cat, loc, h, &entry_offset, &entry_type)) {
            found = true;
            break;
        }
        if (loc->fallback_idx == 0xFFFF ||
            loc->fallback_idx >= cat->locale_count ||
            loc->fallback_idx == current_idx) {
            break;
        }
        current_idx = loc->fallback_idx;
    }

    if (!found || entry_type != VERBA_ENTRY_STATIC) {
        return NULL;
    }

    if ((uint64_t)entry_offset + 7 > (uint64_t)cat->size) {
        return NULL;
    }

    uint16_t str_offset = read_u16_le(cat->data + entry_offset + 3);
    uint16_t str_len = read_u16_le(cat->data + entry_offset + 5);

    if ((size_t)str_offset + str_len > cat->size) {
        return NULL;
    }

    if (out_len) {
        *out_len = str_len;
    }
    return (const char*)(cat->data + str_offset);
}

/* CLDR Operands & Evaluation */
typedef struct {
    double n;
    uint64_t i;
    uint8_t v;
    uint64_t f;
    uint64_t t;
    uint8_t w;
} cldr_operands_t;

typedef struct {
    uint8_t rule_type;
    uint8_t operand;
    uint16_t modulus;
    uint16_t range_min;
    uint16_t range_max;
} cldr_instruction_t;

static bool parse_cldr_operands(const char* str, cldr_operands_t* ops) {
    if (!str || !ops) return false;
    while (isspace((unsigned char)*str)) str++;
    if (!*str) return false;
    if (*str == '+' || *str == '-') str++;

    char buf[64];
    strncpy(buf, str, sizeof(buf) - 1);
    buf[sizeof(buf) - 1] = '\0';

    char* dot = strchr(buf, '.');
    if (dot) {
        *dot = '\0';
        char* frac = dot + 1;
        ops->i = (uint64_t)strtoull(buf, NULL, 10);
        ops->v = (uint8_t)strlen(frac);
        ops->f = (uint64_t)strtoull(frac, NULL, 10);

        int t_len = (int)strlen(frac);
        while (t_len > 0 && frac[t_len - 1] == '0') {
            frac[t_len - 1] = '\0';
            t_len--;
        }
        ops->w = (uint8_t)t_len;
        ops->t = (t_len > 0) ? (uint64_t)strtoull(frac, NULL, 10) : 0;
        ops->n = fabs(atof(str));
    } else {
        ops->i = (uint64_t)strtoull(buf, NULL, 10);
        ops->v = 0;
        ops->f = 0;
        ops->t = 0;
        ops->w = 0;
        ops->n = (double)ops->i;
    }
    return true;
}

static bool match_cldr_instruction(const cldr_instruction_t* inst, const cldr_operands_t* ops) {
    uint64_t val = 0;
    switch (inst->operand) {
        case 0: val = (uint64_t)ops->n; break;
        case 1: val = ops->i; break;
        case 2: val = (uint64_t)ops->v; break;
        case 3: val = ops->f; break;
        case 4: val = ops->t; break;
        case 5: val = (uint64_t)ops->w; break;
        default: return false;
    }

    if (inst->modulus > 0) {
        val %= inst->modulus;
    }
    return (val >= inst->range_min && val <= inst->range_max);
}

static uint8_t evaluate_cldr_category(const char* locale,
                                      const uint8_t* bytecode,
                                      size_t bytecode_len,
                                      const cldr_operands_t* ops) {
    if (!ops) return CATEGORY_OTHER;

    char lang[16] = {0};
    size_t idx = 0;
    while (locale && locale[idx] && locale[idx] != '_' && locale[idx] != '-' && idx < 15) {
        lang[idx] = (char)tolower((unsigned char)locale[idx]);
        idx++;
    }
    lang[idx] = '\0';

    size_t num_inst = bytecode_len / 8;
    if (num_inst >= 2 && bytecode) {
        cldr_instruction_t inst0 = {
            bytecode[0], bytecode[1],
            read_u16_le(bytecode + 2),
            read_u16_le(bytecode + 4),
            read_u16_le(bytecode + 6)
        };
        cldr_instruction_t inst1 = {
            bytecode[8], bytecode[9],
            read_u16_le(bytecode + 10),
            read_u16_le(bytecode + 12),
            read_u16_le(bytecode + 14)
        };

        if (strcmp(lang, "en") == 0 || strcmp(lang, "de") == 0 ||
            strcmp(lang, "es") == 0 || strcmp(lang, "it") == 0 ||
            strcmp(lang, "nl") == 0 || strcmp(lang, "pt") == 0) {
            if (match_cldr_instruction(&inst0, ops) && match_cldr_instruction(&inst1, ops)) {
                return CATEGORY_ONE;
            }
            return CATEGORY_OTHER;
        }

        if (strcmp(lang, "fr") == 0) {
            if (match_cldr_instruction(&inst0, ops) && match_cldr_instruction(&inst1, ops)) {
                return CATEGORY_ONE;
            }
            return CATEGORY_OTHER;
        }
    }

    /* Fallback standard plural */
    if (ops->i == 1 && ops->v == 0) {
        return CATEGORY_ONE;
    }
    return CATEGORY_OTHER;
}

/* Argument Resolution & Interpolation */
static const char* find_arg_value(uint16_t var_idx, const verba_arg_t* args, size_t num_args) {
    if (!args || num_args == 0) return NULL;

    char idx_buf[16];
    snprintf(idx_buf, sizeof(idx_buf), "%u", (unsigned int)var_idx);

    /* 1. Direct index match */
    for (size_t i = 0; i < num_args; i++) {
        if (strcmp(args[i].key, idx_buf) == 0) {
            return args[i].value;
        }
    }

    /* 2. Exactly 1 argument and index 0 */
    if (num_args == 1 && var_idx == 0) {
        return args[0].value;
    }

    /* 3. Common semantic names for index 0 */
    if (var_idx == 0) {
        for (size_t i = 0; i < num_args; i++) {
            if (strcmp(args[i].key, "count") == 0 ||
                strcmp(args[i].key, "n") == 0 ||
                strcmp(args[i].key, "name") == 0) {
                return args[i].value;
            }
        }
    }

    /* 4. Alphabetically sorted key fallback */
    if (var_idx < num_args) {
        return args[var_idx].value;
    }

    return NULL;
}

static size_t interpolate_variant(const verba_catalog_t* cat,
                                  uint32_t var_offset,
                                  const verba_arg_t* args,
                                  size_t num_args,
                                  bool is_rtl,
                                  char* out_buf,
                                  size_t out_buf_size) {
    if (!cat || (uint64_t)var_offset + 2 > (uint64_t)cat->size || !out_buf || out_buf_size == 0) {
        return 0;
    }

    uint16_t segment_count = read_u16_le(cat->data + var_offset);
    uint64_t pos = (uint64_t)var_offset + 2;
    size_t written = 0;
    out_buf[0] = '\0';

    for (uint16_t i = 0; i < segment_count; i++) {
        if (pos + 5 > (uint64_t)cat->size) break;
        uint8_t seg_type = cat->data[pos];
        uint16_t str_offset = read_u16_le(cat->data + pos + 1);
        uint16_t str_len = read_u16_le(cat->data + pos + 3);
        pos += 5;

        switch (seg_type) {
            case 0x00: { /* Literal UTF-8 text */
                if ((size_t)str_offset + str_len <= cat->size) {
                    size_t to_copy = str_len;
                    if (written + to_copy >= out_buf_size) {
                        to_copy = (out_buf_size > written + 1) ? (out_buf_size - written - 1) : 0;
                    }
                    if (to_copy > 0) {
                        memcpy(out_buf + written, cat->data + str_offset, to_copy);
                        written += to_copy;
                        out_buf[written] = '\0';
                    }
                }
                break;
            }
            case 0x01:   /* Positional Variable */
            case 0x02: { /* Formatted Variable */
                const char* val = find_arg_value(str_offset, args, num_args);
                char fallback_val[16];
                if (!val) {
                    snprintf(fallback_val, sizeof(fallback_val), "{%u}", (unsigned int)str_offset);
                    val = fallback_val;
                }

                if (is_rtl) {
                    /* First Strong Isolate */
                    size_t fsi_len = strlen(BIDI_FSI);
                    if (written + fsi_len < out_buf_size) {
                        memcpy(out_buf + written, BIDI_FSI, fsi_len);
                        written += fsi_len;
                    }
                }

                size_t val_len = strlen(val);
                size_t to_copy = val_len;
                if (written + to_copy >= out_buf_size) {
                    to_copy = (out_buf_size > written + 1) ? (out_buf_size - written - 1) : 0;
                }
                if (to_copy > 0) {
                    memcpy(out_buf + written, val, to_copy);
                    written += to_copy;
                    out_buf[written] = '\0';
                }

                if (is_rtl) {
                    /* Pop Directional Isolate */
                    size_t pdi_len = strlen(BIDI_PDI);
                    if (written + pdi_len < out_buf_size) {
                        memcpy(out_buf + written, BIDI_PDI, pdi_len);
                        written += pdi_len;
                    }
                }
                break;
            }
            default:
                break;
        }
    }

    out_buf[written] = '\0';
    return written;
}

size_t verba_resolve_args(const verba_catalog_t* cat,
                          char* out_buf,
                          size_t out_buf_size,
                          const char* msgid,
                          const char* context,
                          const verba_arg_t* args,
                          size_t num_args) {
    if (!out_buf || out_buf_size == 0) return 0;
    out_buf[0] = '\0';

    if (!cat || !msgid || cat->locale_count == 0) {
        if (msgid) {
            strncpy(out_buf, msgid, out_buf_size - 1);
            out_buf[out_buf_size - 1] = '\0';
            return strlen(out_buf);
        }
        return 0;
    }

    uint64_t h = verba_hash_key(context, msgid);
    const verba_locale_entry_t* loc = NULL;
    uint32_t entry_offset = 0;
    uint8_t entry_type = 0;
    size_t current_idx = 0;

    for (size_t hops = 0; hops < cat->locale_count && current_idx < cat->locale_count; hops++) {
        const verba_locale_entry_t* cand = &cat->locales[current_idx];
        if (binary_search_entry(cat, cand, h, &entry_offset, &entry_type)) {
            loc = cand;
            break;
        }
        if (cand->fallback_idx == 0xFFFF ||
            cand->fallback_idx >= cat->locale_count ||
            cand->fallback_idx == current_idx) {
            break;
        }
        current_idx = cand->fallback_idx;
    }

    if (!loc) {
        strncpy(out_buf, msgid, out_buf_size - 1);
        out_buf[out_buf_size - 1] = '\0';
        return strlen(out_buf);
    }

    bool is_rtl = loc->is_rtl || ((cat->flags & VERBA_FLAG_BIDI_AUTO) != 0);

    switch (entry_type) {
        case VERBA_ENTRY_STATIC: {
            if ((uint64_t)entry_offset + 7 <= (uint64_t)cat->size) {
                uint16_t str_offset = read_u16_le(cat->data + entry_offset + 3);
                uint16_t str_len = read_u16_le(cat->data + entry_offset + 5);
                if ((size_t)str_offset + str_len <= cat->size) {
                    size_t to_copy = str_len;
                    if (to_copy >= out_buf_size) {
                        to_copy = out_buf_size - 1;
                    }
                    memcpy(out_buf, cat->data + str_offset, to_copy);
                    out_buf[to_copy] = '\0';
                    return to_copy;
                }
            }
            break;
        }
        case VERBA_ENTRY_PARAMETERIZED: {
            return interpolate_variant(cat, entry_offset, args, num_args, is_rtl, out_buf, out_buf_size);
        }
        case VERBA_ENTRY_DYNAMIC: {
            /* Find numeric selector in args */
            const char* num_str = NULL;
            for (size_t i = 0; i < num_args; i++) {
                if (strcmp(args[i].key, "count") == 0 ||
                    strcmp(args[i].key, "n") == 0 ||
                    strcmp(args[i].key, "num") == 0) {
                    num_str = args[i].value;
                    break;
                }
            }
            if (!num_str && num_args == 1) {
                num_str = args[0].value;
            }

            cldr_operands_t ops;
            memset(&ops, 0, sizeof(ops));
            if (num_str) {
                parse_cldr_operands(num_str, &ops);
            }

            const uint8_t* cldr_data = cat->data + cat->cldr_table_offset;
            uint8_t cat_idx = evaluate_cldr_category(loc->id, cldr_data, cat->cldr_table_size, &ops);

            uint64_t jump_slot = (uint64_t)entry_offset + (uint64_t)cat_idx * 2;
            if (jump_slot + 2 <= (uint64_t)cat->size) {
                uint16_t var_offset = read_u16_le(cat->data + jump_slot);
                return interpolate_variant(cat, (uint32_t)var_offset, args, num_args, is_rtl, out_buf, out_buf_size);
            }
            break;
        }
        default:
            break;
    }

    strncpy(out_buf, msgid, out_buf_size - 1);
    out_buf[out_buf_size - 1] = '\0';
    return strlen(out_buf);
}

/* Copies src into dst, truncating to fit; dst is always NUL-terminated. */
static void copy_truncated(char* dst, size_t dst_size, const char* src) {
    size_t len = strlen(src);
    if (len >= dst_size) {
        len = dst_size - 1;
    }

    memcpy(dst, src, len);
    dst[len] = '\0';
}

size_t verba_resolve_buf(const verba_catalog_t* cat,
                         char* out_buf,
                         size_t out_buf_size,
                         const char* msgid,
                         const char* context,
                         const char* args_str) {
    if (!out_buf || out_buf_size == 0) return 0;
    out_buf[0] = '\0';

    verba_arg_t parsed_args[16];
    char key_buf[16][32];
    char val_buf[16][128];
    size_t num_args = 0;

    if (args_str && *args_str) {
        char temp[512];
        strncpy(temp, args_str, sizeof(temp) - 1);
        temp[sizeof(temp) - 1] = '\0';

        char* p = temp;
        while (*p && num_args < 16) {
            while (*p && (isspace((unsigned char)*p) || *p == ',' || *p == ';')) p++;
            if (!*p) break;

            char* item_start = p;
            while (*p && *p != ',' && *p != ';') p++;
            if (*p) {
                *p = '\0';
                p++;
            }

            char* eq = strchr(item_start, '=');
            if (eq) {
                *eq = '\0';
                char* k = item_start;
                char* v = eq + 1;
                while (isspace((unsigned char)*k)) k++;
                char* k_end = k + strlen(k);
                while (k_end > k && isspace((unsigned char)*(k_end - 1))) {
                    *(k_end - 1) = '\0';
                    k_end--;
                }

                while (isspace((unsigned char)*v)) v++;
                char* v_end = v + strlen(v);
                while (v_end > v && isspace((unsigned char)*(v_end - 1))) {
                    *(v_end - 1) = '\0';
                    v_end--;
                }

                copy_truncated(key_buf[num_args], sizeof(key_buf[num_args]), k);

                copy_truncated(val_buf[num_args], sizeof(val_buf[num_args]), v);

                parsed_args[num_args].key = key_buf[num_args];
                parsed_args[num_args].value = val_buf[num_args];
                num_args++;
            } else {
                /* No '=': treat as value for key "0" or "count" if numeric */
                while (isspace((unsigned char)*item_start)) item_start++;
                char* end = item_start + strlen(item_start);
                while (end > item_start && isspace((unsigned char)*(end - 1))) {
                    *(end - 1) = '\0';
                    end--;
                }
                char* endptr = NULL;
                strtod(item_start, &endptr);
                if (endptr && *endptr == '\0' && endptr != item_start) {
                    strcpy(key_buf[num_args], "count");
                } else {
                    strcpy(key_buf[num_args], "0");
                }
                copy_truncated(val_buf[num_args], sizeof(val_buf[num_args]), item_start);
                parsed_args[num_args].key = key_buf[num_args];
                parsed_args[num_args].value = val_buf[num_args];
                num_args++;
            }
        }
    }

    return verba_resolve_args(cat, out_buf, out_buf_size, msgid, context, parsed_args, num_args);
}

const char* verba_resolve(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str) {
    static VERBA_THREAD_LOCAL char tl_buf[4096];
    verba_resolve_buf(cat, tl_buf, sizeof(tl_buf), msgid, context, args_str);
    return tl_buf;
}

char* verba_resolve_alloc(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str) {
    char stack_buf[1024];
    size_t written = verba_resolve_buf(cat, stack_buf, sizeof(stack_buf), msgid, context, args_str);
    char* result = (char*)malloc(written + 1);
    if (!result) return NULL;
    memcpy(result, stack_buf, written + 1);
    return result;
}

void verba_free_str(char* str) {
    if (str) {
        free(str);
    }
}
