// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestSSRServerRendering(t *testing.T) {
	handler, err := SetupServer()
	if err != nil {
		t.Fatalf("SetupServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}

	body := rec.Body.String()

	// Assert server-rendered translated strings are present
	expectedStrings := []string{
		`id="greeting">Hello, World!</h1>`,
		`id="welcome">Welcome back, Alice!</p>`,
		`id="cart">You have 5 items in your cart.</p>`,
		`id="verba-catalog"`,
	}

	for _, s := range expectedStrings {
		if !strings.Contains(body, s) {
			t.Errorf("rendered HTML missing expected translated content %q", s)
		}
	}
}

func TestHealthCheck(t *testing.T) {
	handler, err := SetupServer()
	if err != nil {
		t.Fatalf("SetupServer failed: %v", err)
	}

	req := httptest.NewRequest(http.MethodGet, "/healthz", nil)
	rec := httptest.NewRecorder()

	handler.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	if rec.Body.String() != "ok" {
		t.Fatalf("expected 'ok', got %q", rec.Body.String())
	}
}
