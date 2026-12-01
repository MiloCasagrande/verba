// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package cldr_test

import (
	"testing"

	"github.com/MiloCasagrande/verba/internal/cldr"
)

func TestCategories(t *testing.T) {
	cases := []struct {
		locale string
		want   map[string]string // number -> category
	}{
		{"en", map[string]string{"0": "other", "1": "one", "1.0": "other", "2": "other"}},
		{"en_US", map[string]string{"1": "one", "5": "other"}},
		{"fr", map[string]string{"0": "one", "1": "one", "1.5": "one", "2": "other", "1000000": "many"}},
		{"pt", map[string]string{"0": "one", "1": "one", "2": "other"}},
		{"pt-PT", map[string]string{"0": "other", "1": "one"}},
		{"ru", map[string]string{"1": "one", "3": "few", "5": "many", "11": "many", "21": "one", "22": "few", "1.5": "other"}},
		{"pl", map[string]string{"1": "one", "3": "few", "5": "many", "12": "many", "22": "few", "1.5": "other"}},
		{"ar", map[string]string{"0": "zero", "1": "one", "2": "two", "3": "few", "11": "many", "100": "other", "3.5": "other"}},
		{"he", map[string]string{"1": "one", "2": "two", "0.5": "one", "3": "other"}},
		{"ja", map[string]string{"1": "other"}},
	}
	names := map[uint8]string{0: "zero", 1: "one", 2: "two", 3: "few", 4: "many", 5: "other"}

	for _, tc := range cases {
		rules, err := cldr.RulesForLocale(tc.locale)
		if err != nil {
			t.Fatalf("%s: %v", tc.locale, err)
		}
		for num, want := range tc.want {
			ops, ok := cldr.OperandsFromString(num)
			if !ok {
				t.Fatalf("bad number %q", num)
			}
			if got := names[cldr.Category(rules, ops)]; got != want {
				t.Errorf("%s %s: category %s, want %s", tc.locale, num, got, want)
			}
		}
	}
}

func TestEncodeLayout(t *testing.T) {
	rules, err := cldr.RulesForLocale("en")
	if err != nil {
		t.Fatal(err)
	}
	bc := cldr.Encode(rules)
	// CATEGORY(one), IN(i, 1..1), IN(v, 0..0)
	if len(bc) != 3*cldr.InstructionSize {
		t.Fatalf("len = %d, want %d", len(bc), 3*cldr.InstructionSize)
	}
	if bc[0] != cldr.OpCategory || bc[1] != cldr.CategoryOne {
		t.Errorf("first instruction = %v", bc[:16])
	}
	if bc[16] != cldr.OpIn || bc[17] != cldr.OperandI || bc[24] != 1 || bc[28] != 1 {
		t.Errorf("second instruction = %v", bc[16:32])
	}

	empty, err := cldr.EncodeBytecode("ja")
	if err != nil || len(empty) != 0 {
		t.Errorf("ja bytecode = %v, %v; want empty", empty, err)
	}
}

func TestParseRuleErrors(t *testing.T) {
	for _, line := range []string{"one i = 1", "single: i = 1", "one: x = 1", "one: i % y = 1", "one: i = a"} {
		if _, err := cldr.ParseRule(line); err == nil {
			t.Errorf("ParseRule(%q) succeeded, want error", line)
		}
	}
}

func TestUnknownLocaleIsAnError(t *testing.T) {
	if _, err := cldr.RulesForLocale("xx"); err == nil {
		t.Error("RulesForLocale(xx) succeeded, want error")
	}
	if _, err := cldr.RulesForLocale("sv_SE"); err != nil {
		t.Errorf("RulesForLocale(sv_SE): %v", err)
	}
}
