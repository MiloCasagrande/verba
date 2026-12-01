// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

#define _POSIX_C_SOURCE 200809L /* strdup, clock_gettime */

#include "verba.h"

#include <ctype.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>

static void print_escaped_json(const char* s) {
    putchar('"');
    while (*s) {
        if (*s == '"') {
            printf("\\\"");
        } else if (*s == '\\') {
            printf("\\\\");
        } else if (*s == '\n') {
            printf("\\n");
        } else if (*s == '\r') {
            printf("\\r");
        } else if (*s == '\t') {
            printf("\\t");
        } else {
            putchar(*s);
        }
        s++;
    }
    putchar('"');
}

int main(int argc, char** argv) {
    if (argc < 3) {
        fprintf(stderr, "Usage: runner <smo_file> <cases_json>\n");
        return 1;
    }

    const char* smo_path = argv[1];
    const char* cases_arg = argv[2];

    char* cases_buf = NULL;
    FILE* fp = fopen(cases_arg, "rb");
    if (fp) {
        fseek(fp, 0, SEEK_END);
        long sz = ftell(fp);
        rewind(fp);
        cases_buf = (char*)malloc(sz + 1);
        if (cases_buf) {
            size_t nread = fread(cases_buf, 1, (size_t)sz, fp);
            cases_buf[nread] = '\0';
        }
        fclose(fp);
    } else {
        cases_buf = strdup(cases_arg);
    }

    if (!cases_buf) {
        fprintf(stderr, "Failed to load cases JSON\n");
        return 1;
    }

    verba_catalog_t* cat = verba_load_file(smo_path);
    if (!cat) {
        fprintf(stderr, "Failed to load sMO file %s\n", smo_path);
        free(cases_buf);
        return 1;
    }

    putchar('[');
    bool first = true;

    // Iterate through JSON array objects: { ... }
    char* cur = cases_buf;
    while ((cur = strchr(cur, '{')) != NULL) {
        char* end = strchr(cur, '}');
        if (!end) break;

        char id[128] = {0};
        char context[128] = {0};
        char args_str[256] = {0};

        // Extract "id": "..."
        char* id_key = strstr(cur, "\"id\"");
        if (id_key && id_key < end) {
            char* val_start = strchr(id_key + 4, '"');
            if (val_start && val_start < end) {
                val_start++;
                char* val_end = strchr(val_start, '"');
                if (val_end && val_end <= end) {
                    size_t len = val_end - val_start;
                    if (len >= sizeof(id)) len = sizeof(id) - 1;
                    memcpy(id, val_start, len);
                    id[len] = '\0';
                }
            }
        }

        // Extract "context": "..."
        char* ctx_key = strstr(cur, "\"context\"");
        if (ctx_key && ctx_key < end) {
            char* val_start = strchr(ctx_key + 9, '"');
            if (val_start && val_start < end) {
                val_start++;
                char* val_end = strchr(val_start, '"');
                if (val_end && val_end <= end) {
                    size_t len = val_end - val_start;
                    if (len >= sizeof(context)) len = sizeof(context) - 1;
                    memcpy(context, val_start, len);
                    context[len] = '\0';
                }
            }
        }

        // Extract "args": { ... }
        char* args_key = strstr(cur, "\"args\"");
        if (args_key && args_key < end) {
            char* args_obj_start = strchr(args_key + 6, '{');
            if (args_obj_start && args_obj_start < end) {
                char* args_obj_end = strchr(args_obj_start, '}');
                if (args_obj_end && args_obj_end <= end) {
                    // Parse simple "k": "v" or "k": 123 inside args_obj
                    char* p = args_obj_start + 1;
                    size_t args_written = 0;
                    while (p < args_obj_end) {
                        char* k_start = strchr(p, '"');
                        if (!k_start || k_start >= args_obj_end) break;
                        k_start++;
                        char* k_end = strchr(k_start, '"');
                        if (!k_end || k_end >= args_obj_end) break;
                        size_t k_len = k_end - k_start;

                        char* colon = strchr(k_end + 1, ':');
                        if (!colon || colon >= args_obj_end) break;
                        char* v_cur = colon + 1;
                        while (v_cur < args_obj_end && isspace((unsigned char)*v_cur)) v_cur++;

                        char v_val[128] = {0};
                        char* next_p = NULL;
                        if (*v_cur == '"') {
                            v_cur++;
                            char* v_end = strchr(v_cur, '"');
                            if (!v_end || v_end > args_obj_end) break;
                            size_t v_len = v_end - v_cur;
                            if (v_len >= sizeof(v_val)) v_len = sizeof(v_val) - 1;
                            memcpy(v_val, v_cur, v_len);
                            v_val[v_len] = '\0';
                            next_p = v_end + 1;
                        } else {
                            char* v_end = v_cur;
                            while (v_end < args_obj_end && *v_end != ',' && !isspace((unsigned char)*v_end)) v_end++;
                            size_t v_len = v_end - v_cur;
                            if (v_len >= sizeof(v_val)) v_len = sizeof(v_val) - 1;
                            memcpy(v_val, v_cur, v_len);
                            v_val[v_len] = '\0';
                            next_p = v_end;
                        }

                        if (args_written > 0 && args_written < sizeof(args_str) - 2) {
                            args_str[args_written++] = ',';
                        }
                        size_t chunk = snprintf(args_str + args_written, sizeof(args_str) - args_written,
                                                "%.*s=%s", (int)k_len, k_start, v_val);
                        args_written += chunk;
                        p = next_p;
                    }
                }
            }
        }

        const char* ctx_ptr = (context[0] != '\0') ? context : NULL;
        const char* res = verba_resolve(cat, id, ctx_ptr, args_str[0] ? args_str : NULL);

        if (!first) {
            printf(", ");
        }
        first = false;
        print_escaped_json(res ? res : "");

        cur = end + 1;
    }

    putchar(']');
    putchar('\n');

    verba_free(cat);
    free(cases_buf);
    return 0;
}
