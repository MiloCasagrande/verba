// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba_test

import (
	"encoding/binary"
	"os"
	"path/filepath"
	"testing"

	verba "github.com/MiloCasagrande/verba/runtime/go"
)

func TestMinimalFixture(t *testing.T) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		t.Fatalf("failed to load minimal.smo: %v", err)
	}

	// Helper t conforming to spec
	tFunc := cat.T

	// 1. Static string: hello_world
	if got := tFunc("hello_world"); got != "Hello, World!" {
		t.Errorf("hello_world: got %q, expected %q", got, "Hello, World!")
	}

	// 2. Parameterized string: welcome_user
	if got := tFunc("welcome_user", verba.Args{"name": "Alice"}); got != "Welcome back, Alice!" {
		t.Errorf("welcome_user: got %q, expected %q", got, "Welcome back, Alice!")
	}

	// 3. Dynamic selector string (singular): items_count with context "cart"
	if got := tFunc("items_count", verba.Args{"count": 1}, verba.Context("cart")); got != "You have 1 item in your cart." {
		t.Errorf("items_count (count=1): got %q, expected %q", got, "You have 1 item in your cart.")
	}

	// 4. Dynamic selector string (plural): items_count with context "cart"
	if got := tFunc("items_count", verba.Args{"count": 5}, verba.Context("cart")); got != "You have 5 items in your cart." {
		t.Errorf("items_count (count=5): got %q, expected %q", got, "You have 5 items in your cart.")
	}
}

func TestLoadBytesAndRuntime(t *testing.T) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	data, err := os.ReadFile(smoPath)
	if err != nil {
		t.Fatalf("failed to read minimal.smo: %v", err)
	}

	cat, err := verba.LoadBytes(data)
	if err != nil {
		t.Fatalf("failed to LoadBytes: %v", err)
	}

	if got := cat.T("hello_world"); got != "Hello, World!" {
		t.Errorf("LoadBytes hello_world: got %q, expected %q", got, "Hello, World!")
	}

	rt := verba.NewRuntime()
	if err := rt.LoadCatalog(cat); err != nil {
		t.Fatalf("failed to LoadCatalog: %v", err)
	}

	if got := rt.T("welcome_user", verba.Args{"name": "Alice"}); got != "Welcome back, Alice!" {
		t.Errorf("Runtime T welcome_user: got %q, expected %q", got, "Welcome back, Alice!")
	}
}

func TestFallbacks(t *testing.T) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		t.Fatalf("failed to load minimal.smo: %v", err)
	}

	// Missing ID with no fallback option returns id itself
	if got := cat.T("nonexistent_id"); got != "nonexistent_id" {
		t.Errorf("expected 'nonexistent_id', got %q", got)
	}

	// Missing ID with Fallback option returns fallback
	if got := cat.T("nonexistent_id", verba.Fallback("Custom fallback")); got != "Custom fallback" {
		t.Errorf("expected 'Custom fallback', got %q", got)
	}
}

func TestHeaderValidationAndAlignment(t *testing.T) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	validData, err := os.ReadFile(smoPath)
	if err != nil {
		t.Fatalf("failed to read minimal.smo: %v", err)
	}

	// 1. Invalid Magic
	badMagic := append([]byte(nil), validData...)
	copy(badMagic[0:4], "BADM")
	if _, err := verba.LoadBytes(badMagic); err == nil {
		t.Errorf("expected error for bad magic, got nil")
	}

	// 2. Unsupported Version
	badVer := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint16(badVer[4:6], 2)
	if _, err := verba.LoadBytes(badVer); err == nil {
		t.Errorf("expected error for version 2, got nil")
	}

	// 3. Unaligned CLDR table offset
	unalignedCLDR := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint64(unalignedCLDR[16:24], 33) // not divisible by 8
	if _, err := verba.LoadBytes(unalignedCLDR); err == nil {
		t.Errorf("expected error for unaligned CLDR offset, got nil")
	}

	// 4. Unaligned Locale directory offset
	unalignedLocDir := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint64(unalignedLocDir[24:32], 49) // not divisible by 8
	if _, err := verba.LoadBytes(unalignedLocDir); err == nil {
		t.Errorf("expected error for unaligned Locale directory offset, got nil")
	}
}

func TestCLDREvaluator(t *testing.T) {
	// English rules (from minimal.smo bytecode):
	// inst 0: i == 1
	// inst 1: v == 0
	bytecode := []byte{
		0x01, 1, 0, 0, 1, 0, 1, 0, // RuleType Cardinal, Operand I, mod 0, min 1, max 1
		0x01, 2, 0, 0, 0, 0, 0, 0, // RuleType Cardinal, Operand V, mod 0, min 0, max 0
	}

	if cat := verba.EvaluateCategory("en_US", bytecode, 1); cat != verba.CategoryOne {
		t.Errorf("expected CategoryOne for 1 in en_US, got %d", cat)
	}
	if cat := verba.EvaluateCategory("en_US", bytecode, 0); cat != verba.CategoryOther {
		t.Errorf("expected CategoryOther for 0 in en_US, got %d", cat)
	}
	if cat := verba.EvaluateCategory("en_US", bytecode, 2); cat != verba.CategoryOther {
		t.Errorf("expected CategoryOther for 2 in en_US, got %d", cat)
	}
	if cat := verba.EvaluateCategory("en_US", bytecode, 1.0); cat != verba.CategoryOne {
		t.Errorf("expected CategoryOne for 1.0 in en_US, got %d", cat)
	}

	// Polish tests
	if cat := verba.EvaluateCategory("pl", bytecode, 1); cat != verba.CategoryOne {
		t.Errorf("expected CategoryOne for 1 in pl, got %d", cat)
	}
	if cat := verba.EvaluateCategory("pl", bytecode, 2); cat != verba.CategoryFew {
		t.Errorf("expected CategoryFew for 2 in pl, got %d", cat)
	}
	if cat := verba.EvaluateCategory("pl", bytecode, 5); cat != verba.CategoryMany {
		t.Errorf("expected CategoryMany for 5 in pl, got %d", cat)
	}

	// Arabic tests
	if cat := verba.EvaluateCategory("ar", bytecode, 0); cat != verba.CategoryZero {
		t.Errorf("expected CategoryZero for 0 in ar, got %d", cat)
	}
	if cat := verba.EvaluateCategory("ar", bytecode, 1); cat != verba.CategoryOne {
		t.Errorf("expected CategoryOne for 1 in ar, got %d", cat)
	}
	if cat := verba.EvaluateCategory("ar", bytecode, 2); cat != verba.CategoryTwo {
		t.Errorf("expected CategoryTwo for 2 in ar, got %d", cat)
	}
	if cat := verba.EvaluateCategory("ar", bytecode, 5); cat != verba.CategoryFew {
		t.Errorf("expected CategoryFew for 5 in ar, got %d", cat)
	}
	if cat := verba.EvaluateCategory("ar", bytecode, 50); cat != verba.CategoryMany {
		t.Errorf("expected CategoryMany for 50 in ar, got %d", cat)
	}
}

func TestBiDiParameterIsolation(t *testing.T) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	validData, err := os.ReadFile(smoPath)
	if err != nil {
		t.Fatalf("failed to read minimal.smo: %v", err)
	}

	// Set FlagBiDiAuto (Bit 2: 0x0004) in header
	rtlData := append([]byte(nil), validData...)
	flags := binary.LittleEndian.Uint16(rtlData[6:8])
	binary.LittleEndian.PutUint16(rtlData[6:8], flags|0x0004)

	cat, err := verba.LoadBytes(rtlData)
	if err != nil {
		t.Fatalf("failed to load rtl catalog: %v", err)
	}

	got := cat.T("welcome_user", verba.Args{"name": "Alice"})
	expected := "Welcome back, \u2068Alice\u2069!"
	if got != expected {
		t.Errorf("BiDi isolation: got %q, expected %q", got, expected)
	}
}

func TestCorruptedEntryAndStringOffsets(t *testing.T) {
	smoPath := filepath.Join("..", "..", "testdata", "fixtures", "minimal.smo")
	validData, err := os.ReadFile(smoPath)
	if err != nil {
		t.Fatalf("failed to read minimal.smo: %v", err)
	}

	locDirOff := binary.LittleEndian.Uint64(validData[24:32])
	msgCount := binary.LittleEndian.Uint32(validData[locDirOff+10 : locDirOff+14])
	idxOff := binary.LittleEndian.Uint64(validData[locDirOff+16 : locDirOff+24])

	var staticEntryOff uint32
	var firstIdxPos uint64 = idxOff
	for m := uint32(0); m < msgCount; m++ {
		pos := idxOff + uint64(m)*16
		if validData[pos+12] == verba.EntryTypeStatic {
			staticEntryOff = binary.LittleEndian.Uint32(validData[pos+8 : pos+12])
			break
		}
	}
	if staticEntryOff == 0 {
		t.Fatal("no static entry found in minimal.smo")
	}

	// 1. Out-of-bounds static str_offset (0xFFF0) must not panic in Lookup or T
	badStrData := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint16(badStrData[staticEntryOff+3:staticEntryOff+5], 0xFFF0)
	cat, err := verba.LoadBytes(badStrData)
	if err != nil {
		t.Fatalf("LoadBytes failed unexpectedly on bad str_offset: %v", err)
	}
	if _, ok := cat.Lookup("", "hello_world"); ok {
		t.Errorf("Lookup should return ok=false for out-of-bounds str_offset")
	}
	if got := cat.T("hello_world"); got != "" {
		t.Errorf("T should return empty string without panicking for out-of-bounds str_offset, got %q", got)
	}

	// 2. Entry offset at EOF (8-byte aligned, truncated) must be rejected by LoadBytes
	eofEntryData := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint32(eofEntryData[firstIdxPos+8:firstIdxPos+12], uint32(len(eofEntryData)))
	if _, err := verba.LoadBytes(eofEntryData); err == nil {
		t.Errorf("LoadBytes should reject entryOffset at EOF")
	}

	// 3. Unknown entry type must be rejected by LoadBytes
	badTypeData := append([]byte(nil), validData...)
	badTypeData[firstIdxPos+12] = 99
	if _, err := verba.LoadBytes(badTypeData); err == nil {
		t.Errorf("LoadBytes should reject unknown entryType")
	}

	// 4. Partial string-pool overrun (str_offset < len, str_offset + str_len > len)
	partialStrData := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint16(partialStrData[staticEntryOff+3:staticEntryOff+5], uint16(len(partialStrData)-2))
	binary.LittleEndian.PutUint16(partialStrData[staticEntryOff+5:staticEntryOff+7], 10)
	catPartial, err := verba.LoadBytes(partialStrData)
	if err != nil {
		t.Fatalf("LoadBytes failed on partial string overrun: %v", err)
	}
	if _, ok := catPartial.Lookup("", "hello_world"); ok {
		t.Errorf("Lookup should return ok=false on partial string overrun")
	}

	// 5. Truncated EntryTypeDynamic (entry_offset = len - 8, 8-byte aligned but < 12 bytes)
	truncDynData := append([]byte(nil), validData...)
	binary.LittleEndian.PutUint32(truncDynData[firstIdxPos+8:firstIdxPos+12], uint32(len(truncDynData)-8))
	truncDynData[firstIdxPos+12] = verba.EntryTypeDynamic
	if _, err := verba.LoadBytes(truncDynData); err == nil {
		t.Errorf("LoadBytes should reject truncated EntryTypeDynamic")
	}
}
