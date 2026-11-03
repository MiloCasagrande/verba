# Verba Go HTTP Middleware & Templates (`runtime/go/middleware`)

## Overview

`runtime/go/middleware` provides HTTP request locale negotiation, context injection, and `html/template` helper functions for integrating Verba catalogs into Go web applications and server-side rendering pipelines.

## Interface

- `func LocaleFromRequest(r *http.Request, supported []string, defaultLocale string) string`: Negotiates target locale from URL query parameters, cookies, and `Accept-Language` headers with quality weighting (`q=`).
- `func WithCatalog(ctx context.Context, cat *verba.Catalog) context.Context`: Injects active catalog into request context.
- `func CatalogFromContext(ctx context.Context) *verba.Catalog`: Extracts catalog from context.
- `func WithLocale(ctx context.Context, locale string) context.Context`: Injects active locale string into context.
- `func LocaleFromContext(ctx context.Context) string`: Extracts locale string from context.
- `func FuncMap(cat *verba.Catalog) template.FuncMap`: Generates template helper functions (`t`, `tctx`, `dict`) for Go `html/template`.
- `func Dict(values ...any) (map[string]any, error)`: Helper utility creating maps from alternating key-value pairs in templates.

## Invariants

- Locale negotiation strictly adheres to RFC 9110 language priority weighting with deterministic fallback.
- `FuncMap` methods are thread-safe and can be invoked concurrently across HTTP request handlers.
- Missing translations fallback gracefully to source message IDs.

## Side Effects

- Reads HTTP request headers (`Accept-Language`), URL query parameters (`?lang=`), and cookies.

## Verification

- Run: `go test -v ./runtime/go/middleware/...`
