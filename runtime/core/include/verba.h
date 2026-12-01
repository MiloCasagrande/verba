// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

/**
 * @file verba.h
 * @brief High-precision, zero-parser localization runtime for sMO binaries.
 *
 * Verba (Words, everywhere) provides zero-copy binary catalog resolution
 * with embedded CLDR modulo evaluation and zero runtime dependencies.
 */

#ifndef VERBA_H
#define VERBA_H

#include <stddef.h>
#include <stdint.h>
#include <stdbool.h>

#ifdef __cplusplus
extern "C" {
#endif

#define VERBA_SMO_MAGIC "VERB"
#define VERBA_SMO_MAGIC_LEN 4
#define VERBA_VERSION_CURRENT 1

#define VERBA_ENTRY_STATIC        0x00
#define VERBA_ENTRY_PARAMETERIZED 0x01
#define VERBA_ENTRY_DYNAMIC       0x02

#define VERBA_FLAG_LITTLE_ENDIAN  0x0001
#define VERBA_FLAG_COMPRESSED     0x0002
#define VERBA_FLAG_BIDI_AUTO      0x0004

/**
 * Opaque handle to a loaded Verba sMO catalog.
 */
typedef struct verba_catalog verba_catalog_t;

/**
 * Key-value argument pair for message interpolation.
 */
typedef struct {
    const char* key;
    const char* value;
} verba_arg_t;

/**
 * Loads and validates an sMO binary file from disk.
 *
 * Performs strict validation of the 32-byte header, version, and 8-byte
 * sub-table alignments (offset % 8 == 0).
 *
 * @param filepath Path to the .smo file.
 * @return Pointer to catalog on success, NULL on error.
 */
verba_catalog_t* verba_load_file(const char* filepath);

/**
 * Loads an sMO binary from an existing memory buffer by copying its bytes.
 *
 * @param data Pointer to raw sMO binary data.
 * @param len Length of the data in bytes.
 * @return Pointer to catalog on success, NULL on error.
 */
verba_catalog_t* verba_load_bytes(const uint8_t* data, size_t len);

/**
 * Loads an sMO binary from an existing memory buffer without copying (zero-copy view).
 * Caller must ensure data remains valid for the lifetime of the catalog.
 *
 * @param data Pointer to raw sMO binary data.
 * @param len Length of the data in bytes.
 * @return Pointer to catalog on success, NULL on error.
 */
verba_catalog_t* verba_load_bytes_borrowed(const uint8_t* data, size_t len);

/**
 * Releases all resources associated with a catalog.
 *
 * @param cat Pointer to catalog handle.
 */
void verba_free(verba_catalog_t* cat);

/**
 * Looks up a static string without heap allocation or copying.
 *
 * Returns a direct pointer into the catalog's string pool.
 * Only succeeds if the entry is static (no parameters or selectors).
 *
 * @param cat Catalog handle.
 * @param context Message context (e.g. "cart") or NULL / "" for default.
 * @param msgid Message identifier (e.g. "hello_world").
 * @param out_len Optional output pointer to receive string byte length.
 * @return Pointer to UTF-8 string data, or NULL if not found or non-static.
 */
const char* verba_lookup(const verba_catalog_t* cat, const char* context, const char* msgid, size_t* out_len);

/**
 * Resolves and interpolates a message string into a thread-local static buffer.
 *
 * Convenient for immediate logging, printing, or passing to UI widgets without
 * manual free(). For long-lived or concurrent strings, use verba_resolve_buf()
 * or verba_resolve_alloc().
 *
 * Arguments can be passed as a comma-separated key=value string:
 * e.g. "name=Alice", "count=5", or "count=5, name=Alice".
 *
 * @param cat Catalog handle.
 * @param msgid Message identifier.
 * @param context Message context (e.g. "cart") or NULL / "".
 * @param args_str Formatted arguments string (e.g. "count=5") or NULL / "".
 * @return Pointer to resolved null-terminated UTF-8 string. Returns msgid on fallback.
 */
const char* verba_resolve(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str);

/**
 * Resolves and interpolates a message into a caller-supplied buffer.
 *
 * Thread-safe and zero-allocation.
 *
 * @param cat Catalog handle.
 * @param out_buf Destination buffer.
 * @param out_buf_size Maximum bytes in destination buffer (including null terminator).
 * @param msgid Message identifier.
 * @param context Message context or NULL / "".
 * @param args_str Formatted arguments string or NULL / "".
 * @return Number of bytes written (excluding null terminator), or 0 on error.
 */
size_t verba_resolve_buf(const verba_catalog_t* cat,
                         char* out_buf,
                         size_t out_buf_size,
                         const char* msgid,
                         const char* context,
                         const char* args_str);

/**
 * Resolves and interpolates a message with an explicit array of key-value arguments.
 *
 * @param cat Catalog handle.
 * @param out_buf Destination buffer.
 * @param out_buf_size Destination buffer size.
 * @param msgid Message identifier.
 * @param context Message context or NULL.
 * @param args Array of key-value argument structs.
 * @param num_args Number of argument pairs.
 * @return Number of bytes written (excluding null terminator).
 */
size_t verba_resolve_args(const verba_catalog_t* cat,
                          char* out_buf,
                          size_t out_buf_size,
                          const char* msgid,
                          const char* context,
                          const verba_arg_t* args,
                          size_t num_args);

/**
 * Resolves a message returning a newly allocated heap string.
 * Caller must release with verba_free_str() or free().
 *
 * @param cat Catalog handle.
 * @param msgid Message identifier.
 * @param context Message context or NULL / "".
 * @param args_str Formatted arguments string or NULL / "".
 * @return Newly allocated string, or NULL on allocation failure.
 */
char* verba_resolve_alloc(const verba_catalog_t* cat, const char* msgid, const char* context, const char* args_str);

/**
 * Frees a string allocated by verba_resolve_alloc().
 *
 * @param str String pointer to free.
 */
void verba_free_str(char* str);

/**
 * Computes the canonical 64-bit composite hash for (msgctxt + "\x00" + msgid).
 *
 * @param context Message context or NULL / "".
 * @param msgid Message identifier.
 * @return 64-bit composite xxHash.
 */
uint64_t verba_hash_key(const char* context, const char* msgid);

/**
 * Computes standard 64-bit xxHash (XXH64).
 *
 * @param data Byte buffer.
 * @param len Buffer length.
 * @param seed Hash seed (normally 0).
 * @return 64-bit xxHash value.
 */
uint64_t verba_xxhash64(const uint8_t* data, size_t len, uint64_t seed);

#ifdef __cplusplus
}
#endif

#endif /* VERBA_H */
