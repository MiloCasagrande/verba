// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba_test

import (
	"path/filepath"
	"testing"

	verba "github.com/MiloCasagrande/verba/runtime/go"
)

func BenchmarkHashLookup(b *testing.B) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		b.Fatalf("failed to load minimal.smo: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, ok := cat.LookupHash("", "hello_world")
		if !ok {
			b.Fatal("lookup failed")
		}
	}
}

func BenchmarkStaticLookup(b *testing.B) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		b.Fatalf("failed to load minimal.smo: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		s, ok := cat.Lookup("", "hello_world")
		if !ok || s == "" {
			b.Fatal("lookup failed")
		}
	}
}

func BenchmarkStaticT(b *testing.B) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		b.Fatalf("failed to load minimal.smo: %v", err)
	}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		s := cat.T("hello_world")
		if s == "" {
			b.Fatal("lookup failed")
		}
	}
}

func BenchmarkDynamicT(b *testing.B) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		b.Fatalf("failed to load minimal.smo: %v", err)
	}

	ctx := verba.Context("cart")
	args := verba.Args{"count": 1}

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		s := cat.T("items_count", args, ctx)
		if s == "" {
			b.Fatal("lookup failed")
		}
	}
}
