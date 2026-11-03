# Plan 036: Make Go HTTP Middleware `FuncMap` Locale-Aware and Bound `Accept-Language` Header Parsing

> **Executor instructions**: Follow this plan step by step. Run every
> verification command and confirm the expected result before moving to the
> next step. If anything in the "STOP conditions" section occurs, stop and
> report — do not improvise. When done, update the status row for this plan
> in `docs/plans/README.md` — unless a reviewer dispatched you and told you
> they maintain the index.
>
> **Drift check (run first)**: `git diff --stat 1b71f23..HEAD -- runtime/go/middleware/`
> If any in-scope file changed since this plan was written, compare the
> "Current state" excerpts against the live code before proceeding; on a
> mismatch, treat it as a STOP condition.

## Status

- **Priority**: P2 (Go Web Middleware Correctness & DoS Hardening)
- **Effort**: S
- **Risk**: LOW
- **Depends on**: `docs/plans/028-locale-fallback-cycle-guard-and-c-rust-parity.md`
- **Category**: bug
- **Planned at**: commit `1b71f23`, 2026-11-03

## Why this matters

Two issues exist in `runtime/go/middleware`:

1. **`FuncMap` Ignores Negotiated Request Locale**: `middleware.LocaleFromRequest` and `middleware.WithLocale(ctx, locale)` (`runtime/go/middleware/middleware.go:34-85`) negotiate and store the active request locale, and `middleware.WithCatalog(ctx, cat)` stores the catalog. However, `middleware.FuncMap(cat *verba.Catalog)` (`runtime/go/middleware/template.go:11-30`) has no way to bind a negotiated locale or read from a `context.Context`. Unless every template call manually passes `(dict "locale" .Locale)`, multi-locale catalogs always render in `defaultLocaleIdx` (`0`). Furthermore, `extractTemplateOptions` (`template.go:54-65`) extracts `"context"` from a `dict` map, but does _not_ extract `"locale"` or `"fallback"` from a `dict` map!
2. **Unbounded $O(N^2)$ `Accept-Language` Parsing**: `parseAcceptLanguage` (`runtime/go/middleware/middleware.go:124-156`) splits an untrusted `Accept-Language` HTTP header on `,` without any length or tag-count limit and sorts the slice with a manual $O(N^2)$ bubble sort. A malicious client sending an `Accept-Language` header with thousands of comma-separated tags triggers quadratic CPU work on every HTTP request.

## Current state

- `runtime/go/middleware/template.go` (lines 48–65):

  ```go
  func extractTemplateOptions(options []any) []any {
   var opts []any
   mergedArgs := make(verba.Args)

   for _, opt := range options {
    switch o := opt.(type) {
    case map[string]any:
     // Check if map contains explicit "context" key
     if ctxVal, hasCtx := o["context"]; hasCtx {
      if ctxStr, ok := ctxVal.(string); ok && ctxStr != "" {
       opts = append(opts, verba.Context(ctxStr))
      }
     }
     for k, v := range o {
      if k != "context" {
       mergedArgs[k] = v
      }
     }
  ```

- `runtime/go/middleware/middleware.go` (lines 124–156):

  ```go
  func parseAcceptLanguage(header string) []string {
   parts := strings.Split(header, ",")
  ...
   // Simple bubble sort or stable sort by q descending
   for i := 0; i < len(tags)-1; i++ {
    for j := i + 1; j < len(tags); j++ {
     if tags[j].q > tags[i].q {
      tags[i], tags[j] = tags[j], tags[i]
     }
    }
   }
  ```

## Commands you will need

| Purpose            | Command                                        | Expected on success |
| :----------------- | :--------------------------------------------- | :------------------ |
| Test Go middleware | `go test -v -race ./runtime/go/middleware/...` | exit 0              |
| Full Go test suite | `go test -v -race ./...`                       | exit 0              |
| Lint Markdown      | `npm run lint:md`                              | exit 0              |

## Scope

**In scope** (the only files you should modify):

- `runtime/go/middleware/middleware.go`
- `runtime/go/middleware/template.go`
- `runtime/go/middleware/middleware_test.go`
- `docs/plans/README.md`

**Out of scope** (do NOT touch):

- `internal/**`, `runtime/js/**`, `runtime/python/**`, `runtime/rust/**`, `runtime/core/**`

## Git workflow

- Branch: `advisor/036-go-middleware-locale-and-dos-guard`
- Commit message style: conventional commits (`fix(middleware): add locale-aware FuncMap helpers and bound Accept-Language parsing`)
- Do NOT push or open a PR unless instructed.

## Steps

### Step 1: Bound `parseAcceptLanguage` and Replace Bubble Sort with `sort.SliceStable` in `runtime/go/middleware/middleware.go`

In `runtime/go/middleware/middleware.go`:

1. Truncate `header` if `len(header) > 1024` (`header = header[:1024]`).
2. Cap the number of parsed comma-separated language tags to `maxAcceptLangTags = 32` (breaking out of the loop once `len(tags) >= 32`).
3. Replace the nested `for` bubble sort (lines 150–156) with `sort.SliceStable(tags, func(i, j int) bool { return tags[i].q > tags[j].q })`.
4. Also add a standard `http.Handler` middleware wrapper `Handler(cat *verba.Catalog, supported []string, defaultLocale string) func(http.Handler) http.Handler` that negotiates the locale via `LocaleFromRequest`, attaches both `WithCatalog` and `WithLocale` to `r.Context()`, and calls `next.ServeHTTP`.

**Verify**: `go test -v ./runtime/go/middleware/...` $\rightarrow$ exits 0.

### Step 2: Add `FuncMapWithLocale`, `FuncMapFromContext`, and `"locale"` / `"fallback"` Dict Option Extraction in `runtime/go/middleware/template.go`

In `runtime/go/middleware/template.go`:

1. Add `FuncMapWithLocale(cat *verba.Catalog, locale string) template.FuncMap` and `FuncMapFromContext(ctx context.Context) template.FuncMap` (which retrieves `CatalogFromContext(ctx)` and `LocaleFromContext(ctx)` and binds `verba.Locale(locale)` automatically before applying call-specific options).
2. Keep `FuncMap(cat *verba.Catalog)` calling `FuncMapWithLocale(cat, "")` for 100% backward compatibility.
3. In `extractTemplateOptions`, in addition to `"context"`, also check `"locale"` (`verba.Locale(locStr)`) and `"fallback"` (`verba.Fallback(fbStr)`).

**Verify**: `go test -v ./runtime/go/middleware/...` $\rightarrow$ exits 0.

### Step 3: Add Unit Tests for Locale-Bound `FuncMap`, HTTP Middleware `Handler`, and Oversized `Accept-Language` Headers

In `runtime/go/middleware/middleware_test.go`:

1. Add `TestFuncMapFromContextAndLocaleDict` verifying that `FuncMapFromContext(ctx)` and `(dict "locale" "fr")` pass the target locale option to `Catalog.T`.
2. Add `TestMiddlewareHandler` verifying `Handler` injects both catalog and negotiated locale into `r.Context()`.
3. Add `TestAcceptLanguageOversizedHeader` passing a 5,000-tag `Accept-Language` header and verifying it completes in microseconds and returns at most 32 negotiated tags.

**Verify**: `go test -v -race ./runtime/go/middleware/...` $\rightarrow$ exits 0.

## Test plan

- `TestFuncMapFromContextAndLocaleDict` in `runtime/go/middleware/middleware_test.go`
- `TestMiddlewareHandler` in `runtime/go/middleware/middleware_test.go`
- `TestAcceptLanguageOversizedHeader` in `runtime/go/middleware/middleware_test.go`

## Done criteria

- [ ] `go test -v -race ./runtime/go/middleware/...` exits 0
- [ ] `parseAcceptLanguage` uses `sort.SliceStable` and caps parsed tags at 32
- [ ] `FuncMapWithLocale` and `FuncMapFromContext` exist and pass tests
- [ ] `npm run format:md && npm run lint:md` exits 0
- [ ] `docs/plans/README.md` status row updated

## STOP conditions

- Stop and report if existing tests in `examples/fullstack-ssr/server_test.go` fail.

## Maintenance notes

- SSR handlers rendering per-request templates can clone their base `*template.Template` (`tmpl.Clone()`) and bind `middleware.FuncMapFromContext(r.Context())` so every `{{ t "key" }}` call uses the request's negotiated locale automatically.
