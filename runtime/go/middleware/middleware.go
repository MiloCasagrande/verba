// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package middleware

import (
	"context"
	"net/http"
	"strconv"
	"strings"

	verba "github.com/MiloCasagrande/verba/runtime/go"
)

type contextKey int

const (
	catalogKey contextKey = iota
	localeKey
)

// WithCatalog attaches a Verba catalog to a context.
func WithCatalog(ctx context.Context, cat *verba.Catalog) context.Context {
	return context.WithValue(ctx, catalogKey, cat)
}

// CatalogFromContext retrieves the Verba catalog from a context, or nil if not present.
func CatalogFromContext(ctx context.Context) *verba.Catalog {
	if val := ctx.Value(catalogKey); val != nil {
		if cat, ok := val.(*verba.Catalog); ok {
			return cat
		}
	}
	return nil
}

// WithLocale attaches the active locale string to a context.
func WithLocale(ctx context.Context, locale string) context.Context {
	return context.WithValue(ctx, localeKey, locale)
}

// LocaleFromContext retrieves the active locale from a context, or empty string if not present.
func LocaleFromContext(ctx context.Context) string {
	if val := ctx.Value(localeKey); val != nil {
		if loc, ok := val.(string); ok {
			return loc
		}
	}
	return ""
}

// LocaleFromRequest negotiates the active locale from URL query params, cookies, or Accept-Language headers.
func LocaleFromRequest(r *http.Request, supported []string, defaultLocale string) string {
	// 1. Query parameter: ?lang=xx or ?locale=xx
	if q := r.URL.Query().Get("lang"); q != "" {
		if match := matchLocale(q, supported); match != "" {
			return match
		}
	}
	if q := r.URL.Query().Get("locale"); q != "" {
		if match := matchLocale(q, supported); match != "" {
			return match
		}
	}

	// 2. Cookie: lang or locale
	if cookie, err := r.Cookie("lang"); err == nil && cookie.Value != "" {
		if match := matchLocale(cookie.Value, supported); match != "" {
			return match
		}
	}
	if cookie, err := r.Cookie("locale"); err == nil && cookie.Value != "" {
		if match := matchLocale(cookie.Value, supported); match != "" {
			return match
		}
	}

	// 3. Accept-Language header
	if accept := r.Header.Get("Accept-Language"); accept != "" {
		for _, tag := range parseAcceptLanguage(accept) {
			if match := matchLocale(tag, supported); match != "" {
				return match
			}
		}
	}

	return defaultLocale
}

func matchLocale(target string, supported []string) string {
	targetNorm := normalizeLocale(target)
	if targetNorm == "" {
		return ""
	}

	// 1. Exact match
	for _, s := range supported {
		if normalizeLocale(s) == targetNorm {
			return s
		}
	}

	// 2. Language prefix match (e.g. "it" matches "it_IT")
	targetLang := strings.Split(targetNorm, "_")[0]
	for _, s := range supported {
		sNorm := normalizeLocale(s)
		sLang := strings.Split(sNorm, "_")[0]
		if sLang == targetLang {
			return s
		}
	}

	return ""
}

func normalizeLocale(loc string) string {
	s := strings.TrimSpace(loc)
	s = strings.ReplaceAll(s, "-", "_")
	return strings.ToLower(s)
}

type langQuality struct {
	lang string
	q    float64
}

func parseAcceptLanguage(header string) []string {
	parts := strings.Split(header, ",")
	tags := make([]langQuality, 0, len(parts))

	for _, p := range parts {
		p = strings.TrimSpace(p)
		if p == "" {
			continue
		}
		itemParts := strings.Split(p, ";")
		tag := strings.TrimSpace(itemParts[0])
		q := 1.0
		if len(itemParts) > 1 {
			for _, opt := range itemParts[1:] {
				opt = strings.TrimSpace(opt)
				if strings.HasPrefix(opt, "q=") {
					if parsedQ, err := strconv.ParseFloat(opt[2:], 64); err == nil {
						q = parsedQ
					}
				}
			}
		}
		tags = append(tags, langQuality{lang: tag, q: q})
	}

	// Simple bubble sort or stable sort by q descending
	for i := 0; i < len(tags)-1; i++ {
		for j := i + 1; j < len(tags); j++ {
			if tags[j].q > tags[i].q {
				tags[i], tags[j] = tags[j], tags[i]
			}
		}
	}

	result := make([]string, len(tags))
	for i, t := range tags {
		result[i] = t.lang
	}
	return result
}
