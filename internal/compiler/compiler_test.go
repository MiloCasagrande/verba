// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler_test

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"

	"github.com/MiloCasagrande/verba/internal/compiler"
	"github.com/MiloCasagrande/verba/internal/po"
	verba "github.com/MiloCasagrande/verba/runtime/go"
)

func TestCompileMinimalSMO(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "output.smo")

	// Sample catalog for en_US matching minimal.smo fixture
	entries := []po.Entry{
		{
			MsgID:  "hello_world",
			MsgStr: "Hello, World!",
		},
		{
			MsgID:  "welcome_user",
			MsgStr: "Welcome back, {name}!",
		},
		{
			MsgCtxt: "cart",
			MsgID:   "items_count",
			Flags:   []string{"mf2-format"},
			MsgStr:  ".match $count\none {{You have 1 item in your cart.}}\n* {{You have {$count} items in your cart.}}",
		},
	}

	comp := compiler.NewCompiler("en_US")
	if err := comp.CompileEntries(entries, outPath); err != nil {
		t.Fatalf("CompileEntries failed: %v", err)
	}

	// Assert binary passes independent alignment verification script
	cmd := exec.Command("python3", "../../scripts/verify_smo_alignment.py", outPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("verify_smo_alignment failed on compiled binary:\n%s", string(output))
	}

	// Compare with minimal.smo golden fixture bytes
	goldenBytes, err := os.ReadFile("../../testdata/fixtures/minimal.smo")
	if err != nil {
		t.Fatalf("failed reading minimal.smo fixture: %v", err)
	}

	compiledBytes, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("failed reading compiled binary: %v", err)
	}

	if !bytes.Equal(compiledBytes, goldenBytes) {
		t.Errorf("compiled binary differs from golden minimal.smo vector (len: got %d, want %d)", len(compiledBytes), len(goldenBytes))
	}
}

func TestCompileModeAPlurals(t *testing.T) {
	tmpDir := t.TempDir()
	outPath := filepath.Join(tmpDir, "mode_a.smo")

	entries := []po.Entry{
		{
			MsgID:       "item",
			MsgIDPlural: "items",
			MsgStrPlural: map[int]string{
				0: "You have 1 item in your cart.",
				1: "You have {count} items in your cart.",
			},
		},
	}

	comp := compiler.NewCompiler("en")
	if err := comp.CompileEntries(entries, outPath); err != nil {
		t.Fatalf("CompileEntries failed: %v", err)
	}

	cmd := exec.Command("python3", "../../scripts/verify_smo_alignment.py", outPath)
	output, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("verify_smo_alignment failed on mode_a.smo:\n%s", string(output))
	}
}

func TestCompileVariousLocales(t *testing.T) {
	locales := []string{"fr", "de", "es", "pl", "ar", "ru", "ja", "zh"}
	entries := []po.Entry{
		{
			MsgID:  "simple",
			MsgStr: "Simple text",
		},
		{
			MsgID:  "greeting",
			MsgStr: "Hello, {0}!",
		},
	}

	for _, loc := range locales {
		t.Run(loc, func(t *testing.T) {
			tmpDir := t.TempDir()
			outPath := filepath.Join(tmpDir, loc+".smo")
			comp := compiler.NewCompiler(loc)
			if err := comp.CompileEntries(entries, outPath); err != nil {
				t.Fatalf("CompileEntries failed for %s: %v", loc, err)
			}

			cmd := exec.Command("python3", "../../scripts/verify_smo_alignment.py", outPath)
			output, err := cmd.CombinedOutput()
			if err != nil {
				t.Fatalf("verify_smo_alignment failed for %s:\n%s", loc, string(output))
			}
		})
	}
}

func BenchmarkHashStreaming(b *testing.B) {
	hasher := compiler.NewHasher(0)
	msgctxt := "cart"
	msgid := "items_count"

	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = hasher.HashStreaming(msgctxt, msgid)
	}
}

func TestCompileSkipsFuzzyEntries(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "it.smo")
	entries := []po.Entry{
		{MsgID: "Hello", MsgStr: "Ciao"},
		{MsgID: "Goodbye", MsgStr: "Arrivederci (unreviewed)", Flags: []string{"fuzzy"}},
	}
	if err := compiler.NewCompiler("it").CompileEntries(entries, outPath); err != nil {
		t.Fatalf("CompileEntries failed: %v", err)
	}

	cat, err := verba.LoadFile(outPath)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}
	if got := cat.T("Hello"); got != "Ciao" {
		t.Errorf("T(Hello) = %q, want %q", got, "Ciao")
	}
	if got := cat.T("Goodbye"); got != "Goodbye" {
		t.Errorf("fuzzy entry was compiled: T(Goodbye) = %q, want source text", got)
	}
}
