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

/* sMO v2 layout (docs/specs/data_model_and_format.md) */
#define HEADER_SIZE         32
#define LOCALE_ENTRY_SIZE   40
#define LOCALE_ID_SIZE      16
#define INDEX_ENTRY_SIZE    16
#define VARIANT_HEADER_SIZE 4
#define SEGMENT_SIZE        12
#define MATRIX_HEADER_SIZE  40
#define EXACT_ENTRY_SIZE    16
#define INSTRUCTION_SIZE    16
#define NO_FALLBACK         0xFFFF

#define SEG_LITERAL  0x00
#define SEG_VARIABLE 0x01

/* Plural bytecode opcodes and operands */
#define OP_CATEGORY 0x01
#define OP_OR       0x02
#define OP_IN       0x03
#define OP_NOT_IN   0x04
#define OP_RANGE    0x05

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
    char id[LOCALE_ID_SIZE + 1];
    uint16_t fallback_idx;
    uint32_t message_count;
    uint64_t index_table_offset;
    uint32_t plural_offset;
    uint32_t plural_size;
    bool is_rtl;
} verba_locale_entry_t;

struct verba_catalog {
    const uint8_t* data;
    size_t size;
    bool owns_data;
    uint16_t flags;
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
    if (header_size != HEADER_SIZE) {
        return NULL;
    }

    uint64_t plural_section = read_u64_le(data + 16);
    if ((plural_section % 8 != 0) || (plural_section > len)) {
        return NULL;
    }

    uint64_t locale_dir_offset = read_u64_le(data + 24);
    if ((locale_dir_offset % 8 != 0) || (locale_dir_offset > len)) {
        return NULL;
    }

    /* 2. Locale Directory Validation */
    if (locale_dir_offset + (uint64_t)locale_count * LOCALE_ENTRY_SIZE > len) {
        return NULL;
    }

    verba_locale_entry_t* locales = (verba_locale_entry_t*)calloc(locale_count, sizeof(verba_locale_entry_t));
    if (!locales) {
        return NULL;
    }

    for (uint16_t i = 0; i < locale_count; i++) {
        const uint8_t* p = data + locale_dir_offset + (uint64_t)i * LOCALE_ENTRY_SIZE;
        verba_locale_entry_t* loc = &locales[i];
        memcpy(loc->id, p, LOCALE_ID_SIZE);
        loc->id[LOCALE_ID_SIZE] = '\0';
        loc->fallback_idx = read_u16_le(p + 16);
        loc->message_count = read_u32_le(p + 20);
        loc->index_table_offset = read_u64_le(p + 24);
        loc->plural_offset = read_u32_le(p + 32);
        loc->plural_size = read_u32_le(p + 36);
        loc->is_rtl = is_rtl_locale(loc->id);

        uint64_t idx_offset = loc->index_table_offset;
        if ((idx_offset % 8 != 0) || (idx_offset > len) ||
            idx_offset + (uint64_t)loc->message_count * INDEX_ENTRY_SIZE > len) {
            free(locales);
            return NULL;
        }
        if ((loc->plural_offset % 8 != 0) || (loc->plural_size % INSTRUCTION_SIZE != 0) ||
            (uint64_t)loc->plural_offset + loc->plural_size > len) {
            free(locales);
            return NULL;
        }

        /* Verify 8-byte alignment, type, and minimum size of every indexed entry */
        for (uint32_t m = 0; m < loc->message_count; m++) {
            const uint8_t* msg_p = data + idx_offset + (uint64_t)m * INDEX_ENTRY_SIZE;
            uint64_t entry_offset = read_u32_le(msg_p + 8);
            uint64_t min_size = 0;
            switch (msg_p[12]) {
                case VERBA_ENTRY_STATIC:
                case VERBA_ENTRY_PARAMETERIZED:
                    min_size = VARIANT_HEADER_SIZE;
                    break;
                case VERBA_ENTRY_DYNAMIC:
                    min_size = MATRIX_HEADER_SIZE;
                    break;
                default:
                    free(locales);
                    return NULL;
            }
            if ((entry_offset % 8 != 0) || entry_offset + min_size > (uint64_t)len) {
                free(locales);
                return NULL;
            }
        }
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

/* Returns a static variant's text in place: no segments or one literal segment. */
static const char* static_string(const verba_catalog_t* cat, uint32_t var_offset, size_t* out_len) {
    uint64_t base = var_offset;
    if (base + VARIANT_HEADER_SIZE > cat->size) {
        return NULL;
    }
    uint16_t count = read_u16_le(cat->data + base);
    if (count == 0) {
        if (out_len) *out_len = 0;
        return "";
    }
    const uint8_t* seg = cat->data + base + VARIANT_HEADER_SIZE;
    if (count != 1 || base + VARIANT_HEADER_SIZE + SEGMENT_SIZE > cat->size || seg[0] != SEG_LITERAL) {
        return NULL;
    }
    uint64_t off = read_u32_le(seg + 4);
    uint64_t n = read_u32_le(seg + 8);
    if (off + n > cat->size) {
        return NULL;
    }
    if (out_len) *out_len = (size_t)n;
    return (const char*)(cat->data + off);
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
    return static_string(cat, entry_offset, out_len);
}

/* CLDR Operands & Evaluation */
typedef struct {
    double n;
    uint64_t i, v, f, t, w;
    bool fraction; /* n has a non-zero fractional part */
} cldr_operands_t;

static bool parse_cldr_operands(const char* str, cldr_operands_t* ops) {
    memset(ops, 0, sizeof(*ops));
    if (!str) return false;
    while (isspace((unsigned char)*str)) str++;
    if (*str == '+' || *str == '-') str++;
    if (!isdigit((unsigned char)*str)) return false;

    const char* p = str;
    while (isdigit((unsigned char)*p)) {
        ops->i = ops->i * 10 + (uint64_t)(*p - '0');
        p++;
    }
    ops->n = (double)ops->i;
    if (*p != '.') {
        return *p == '\0' || isspace((unsigned char)*p);
    }
    p++;

    const char* frac = p;
    size_t trimmed = 0; /* digits up to the last non-zero */
    while (isdigit((unsigned char)*p)) {
        ops->f = ops->f * 10 + (uint64_t)(*p - '0');
        ops->v++;
        if (*p != '0') trimmed = (size_t)(p - frac) + 1;
        p++;
    }
    if (*p != '\0' && !isspace((unsigned char)*p)) return false;
    ops->w = trimmed;
    for (size_t k = 0; k < trimmed; k++) {
        ops->t = ops->t * 10 + (uint64_t)(frac[k] - '0');
    }
    ops->fraction = trimmed > 0;
    ops->n = strtod(str, NULL);
    return true;
}

/* Whether the operand, modulo mod when non-zero, lies in [min, max].
 * A non-integer n is never in an integer range. */
static bool operand_in_range(const cldr_operands_t* ops, uint8_t operand, uint32_t mod, uint32_t min, uint32_t max) {
    uint64_t val = 0;
    switch (operand) {
        case 0:
            if (ops->fraction) return false;
            val = (uint64_t)ops->n;
            break;
        case 1: val = ops->i; break;
        case 2: val = ops->v; break;
        case 3: val = ops->f; break;
        case 4: val = ops->t; break;
        case 5: val = ops->w; break;
        default: val = 0; break; /* e, c: compact exponent, always 0 */
    }
    if (mod > 0) {
        val %= mod;
    }
    return val >= min && val <= max;
}

/* Runs a locale's plural bytecode and returns the first category whose
 * rule holds, or CATEGORY_OTHER. */
static uint8_t evaluate_plural(const uint8_t* bc, size_t len, const cldr_operands_t* ops) {
    int current = -1;
    bool group_ok = true, in_relation = false, rel_in = false, rel_negate = false;

    for (size_t pos = 0; pos + INSTRUCTION_SIZE <= len; pos += INSTRUCTION_SIZE) {
        const uint8_t* inst = bc + pos;
        uint8_t op = inst[0], arg = inst[1];
        uint32_t mod = read_u32_le(inst + 4), min = read_u32_le(inst + 8), max = read_u32_le(inst + 12);

        if (op == OP_IN || op == OP_NOT_IN || op == OP_CATEGORY || op == OP_OR) {
            if (in_relation) {
                group_ok = group_ok && (rel_in != rel_negate);
                in_relation = false;
            }
        }
        switch (op) {
            case OP_CATEGORY:
            case OP_OR:
                if (current >= 0 && group_ok) return (uint8_t)current;
                if (op == OP_CATEGORY) {
                    if (arg > CATEGORY_OTHER) return CATEGORY_OTHER; /* corrupted bytecode */
                    current = arg;
                }
                group_ok = true;
                break;
            case OP_IN:
            case OP_NOT_IN:
                in_relation = true;
                rel_negate = op == OP_NOT_IN;
                rel_in = operand_in_range(ops, arg, mod, min, max);
                break;
            case OP_RANGE:
                rel_in = rel_in || operand_in_range(ops, arg, mod, min, max);
                break;
            default:
                return CATEGORY_OTHER;
        }
    }
    if (in_relation) {
        group_ok = group_ok && (rel_in != rel_negate);
    }
    return (current >= 0 && group_ok) ? (uint8_t)current : CATEGORY_OTHER;
}

/* Argument Resolution & Interpolation */
static const char* find_arg_value(const uint8_t* name, size_t name_len, const verba_arg_t* args, size_t num_args) {
    for (size_t i = 0; args && i < num_args; i++) {
        if (args[i].key && strlen(args[i].key) == name_len && memcmp(args[i].key, name, name_len) == 0) {
            return args[i].value;
        }
    }
    return NULL;
}

/* Appends n bytes to out_buf, truncating to fit and keeping it NUL-terminated. */
static void append_bytes(char* out_buf, size_t out_buf_size, size_t* written, const void* src, size_t n) {
    if (*written + 1 >= out_buf_size) return;
    size_t room = out_buf_size - *written - 1;
    if (n > room) n = room;
    memcpy(out_buf + *written, src, n);
    *written += n;
    out_buf[*written] = '\0';
}

static size_t interpolate_variant(const verba_catalog_t* cat,
                                  uint32_t var_offset,
                                  const verba_arg_t* args,
                                  size_t num_args,
                                  bool is_rtl,
                                  char* out_buf,
                                  size_t out_buf_size) {
    if (!cat || !out_buf || out_buf_size == 0) {
        return 0;
    }
    size_t written = 0;
    out_buf[0] = '\0';

    uint64_t base = var_offset;
    if (base + VARIANT_HEADER_SIZE > cat->size) {
        return 0;
    }
    uint16_t count = read_u16_le(cat->data + base);

    for (uint16_t k = 0; k < count; k++) {
        uint64_t pos = base + VARIANT_HEADER_SIZE + (uint64_t)k * SEGMENT_SIZE;
        if (pos + SEGMENT_SIZE > cat->size) break;
        uint8_t seg_type = cat->data[pos];
        uint64_t off = read_u32_le(cat->data + pos + 4);
        uint64_t n = read_u32_le(cat->data + pos + 8);
        if (off + n > cat->size) continue;
        const uint8_t* text = cat->data + off;

        if (seg_type == SEG_LITERAL) {
            append_bytes(out_buf, out_buf_size, &written, text, (size_t)n);
        } else if (seg_type == SEG_VARIABLE) {
            const char* val = find_arg_value(text, (size_t)n, args, num_args);
            if (is_rtl) append_bytes(out_buf, out_buf_size, &written, BIDI_FSI, strlen(BIDI_FSI));
            if (val) {
                append_bytes(out_buf, out_buf_size, &written, val, strlen(val));
            } else {
                append_bytes(out_buf, out_buf_size, &written, "{", 1);
                append_bytes(out_buf, out_buf_size, &written, text, (size_t)n);
                append_bytes(out_buf, out_buf_size, &written, "}", 1);
            }
            if (is_rtl) append_bytes(out_buf, out_buf_size, &written, BIDI_PDI, strlen(BIDI_PDI));
        }
    }
    return written;
}

/* Picks the variant of a jump matrix for the selector argument: an exact
 * integer match first, then the plural category. */
static bool select_variant(const verba_catalog_t* cat,
                           const verba_locale_entry_t* loc,
                           uint64_t base,
                           const verba_arg_t* args,
                           size_t num_args,
                           uint32_t* out_offset) {
    if (base + MATRIX_HEADER_SIZE > cat->size) return false;
    uint64_t exact_count = read_u32_le(cat->data + base + 32);
    if (base + MATRIX_HEADER_SIZE + exact_count * EXACT_ENTRY_SIZE > cat->size) return false;

    uint8_t category = CATEGORY_OTHER;
    uint64_t sel_off = read_u32_le(cat->data + base);
    uint64_t sel_len = read_u32_le(cat->data + base + 4);
    const char* val = NULL;
    if (sel_off + sel_len <= cat->size) {
        val = find_arg_value(cat->data + sel_off, (size_t)sel_len, args, num_args);
    }

    cldr_operands_t ops;
    if (val && parse_cldr_operands(val, &ops)) {
        if (!ops.fraction && ops.v == 0) {
            for (uint64_t k = 0; k < exact_count; k++) {
                const uint8_t* ex = cat->data + base + MATRIX_HEADER_SIZE + k * EXACT_ENTRY_SIZE;
                if (read_u64_le(ex) == ops.i) {
                    *out_offset = read_u32_le(ex + 8);
                    return true;
                }
            }
        }
        category = evaluate_plural(cat->data + loc->plural_offset, loc->plural_size, &ops);
    }
    *out_offset = read_u32_le(cat->data + base + 8 + (uint64_t)category * 4);
    return true;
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
        case VERBA_ENTRY_STATIC:
        case VERBA_ENTRY_PARAMETERIZED:
            return interpolate_variant(cat, entry_offset, args, num_args, is_rtl, out_buf, out_buf_size);
        case VERBA_ENTRY_DYNAMIC: {
            uint32_t var_offset = 0;
            if (select_variant(cat, loc, entry_offset, args, num_args, &var_offset)) {
                return interpolate_variant(cat, var_offset, args, num_args, is_rtl, out_buf, out_buf_size);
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
