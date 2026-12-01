// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package middleware_test

import (
	"bytes"
	"context"
	"html/template"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"testing"

	verba "github.com/MiloCasagrande/verba/runtime/go"
	"github.com/MiloCasagrande/verba/runtime/go/middleware"
)

func loadGoldenCatalog(t *testing.T) *verba.Catalog {
	t.Helper()
	smoPath := filepath.Join("..", "..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		t.Fatalf("failed loading fixture: %v", err)
	}
	return cat
}

func TestLocaleNegotiation(t *testing.T) {
	supported := []string{"en_US", "it", "fr"}

	// 1. Query parameter has highest priority
	req1 := httptest.NewRequest("GET", "/?lang=it", nil)
	req1.Header.Set("Accept-Language", "fr-FR,fr;q=0.9")
	if loc := middleware.LocaleFromRequest(req1, supported, "en_US"); loc != "it" {
		t.Errorf("expected 'it' from query param, got %q", loc)
	}

	// 2. Cookie priority over Accept-Language
	req2 := httptest.NewRequest("GET", "/", nil)
	req2.AddCookie(&http.Cookie{Name: "lang", Value: "fr"})
	req2.Header.Set("Accept-Language", "it-IT,it;q=0.9")
	if loc := middleware.LocaleFromRequest(req2, supported, "en_US"); loc != "fr" {
		t.Errorf("expected 'fr' from cookie, got %q", loc)
	}

	// 3. Accept-Language header
	req3 := httptest.NewRequest("GET", "/", nil)
	req3.Header.Set("Accept-Language", "it-IT,it;q=0.9,en;q=0.8")
	if loc := middleware.LocaleFromRequest(req3, supported, "en_US"); loc != "it" {
		t.Errorf("expected 'it' from Accept-Language, got %q", loc)
	}

	// 4. Default fallback when no match
	req4 := httptest.NewRequest("GET", "/", nil)
	req4.Header.Set("Accept-Language", "de-DE,de;q=0.9")
	if loc := middleware.LocaleFromRequest(req4, supported, "en_US"); loc != "en_US" {
		t.Errorf("expected default 'en_US', got %q", loc)
	}
}

func TestContextInjection(t *testing.T) {
	cat := loadGoldenCatalog(t)
	ctx := context.Background()

	// Should return nil before injection
	if got := middleware.CatalogFromContext(ctx); got != nil {
		t.Errorf("expected nil before injection, got %v", got)
	}

	ctx = middleware.WithCatalog(ctx, cat)
	if got := middleware.CatalogFromContext(ctx); got != cat {
		t.Errorf("expected catalog from context, got %v", got)
	}
}

func TestTemplateFuncMap(t *testing.T) {
	cat := loadGoldenCatalog(t)
	funcs := middleware.FuncMap(cat)

	tmplSrc := `
Static: {{ t "hello_world" }}
Param: {{ t "welcome_user" (dict "name" "Alice") }}
Plural 1: {{ tctx "cart" "items_count" (dict "count" 1) }}
Plural 5: {{ t "items_count" (dict "count" 5) (dict "context" "cart") }}
`
	tmpl, err := template.New("test").Funcs(funcs).Parse(tmplSrc)
	if err != nil {
		t.Fatalf("failed to parse template: %v", err)
	}

	var buf bytes.Buffer
	if err := tmpl.Execute(&buf, nil); err != nil {
		t.Fatalf("failed to execute template: %v", err)
	}

	out := buf.String()
	expectedSubstrings := []string{
		"Static: Hello, World!",
		"Param: Welcome back, Alice!",
		"Plural 1: You have 1 item in your cart.",
		"Plural 5: You have 5 items in your cart.",
	}

	for _, sub := range expectedSubstrings {
		if !bytes.Contains([]byte(out), []byte(sub)) {
			t.Errorf("rendered template missing expected substring %q\nFull output:\n%s", sub, out)
		}
	}
}
