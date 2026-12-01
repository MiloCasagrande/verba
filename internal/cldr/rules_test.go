// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package cldr_test

import (
	"encoding/binary"
	"testing"

	"github.com/MiloCasagrande/verba/internal/cldr"
)

func TestRulesForLocaleAndEncodeBytecode(t *testing.T) {
	// ponytail: table-driven test covering every locale family and alignment invariant in rules.go
	cases := []struct {
		locale    string
		wantCount int
		wantFirst *cldr.Instruction
	}{
		{
			locale:    "en",
			wantCount: 2,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
		},
		{
			locale:    "en-US",
			wantCount: 2,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
		},
		{
			locale:    "fr_FR",
			wantCount: 2,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandI, Modulus: 0, RangeMin: 0, RangeMax: 1},
		},
		{
			locale:    "ru",
			wantCount: 3,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandV, Modulus: 0, RangeMin: 0, RangeMax: 0},
		},
		{
			locale:    "pl",
			wantCount: 3,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
		},
		{
			locale:    "ar",
			wantCount: 5,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandN, Modulus: 0, RangeMin: 0, RangeMax: 0},
		},
		{
			locale:    "ja",
			wantCount: 0,
			wantFirst: nil,
		},
		{
			locale:    "sv", // fallback to default (en) rules
			wantCount: 2,
			wantFirst: &cldr.Instruction{RuleType: cldr.RuleTypeCardinal, Operand: cldr.OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
		},
	}

	for _, tc := range cases {
		t.Run(tc.locale, func(t *testing.T) {
			rules := cldr.RulesForLocale(tc.locale)
			if len(rules) != tc.wantCount {
				t.Fatalf("RulesForLocale(%q) count = %d, want %d", tc.locale, len(rules), tc.wantCount)
			}

			encoded := cldr.EncodeBytecode(tc.locale)
			if len(encoded)%8 != 0 {
				t.Fatalf("EncodeBytecode(%q) len = %d, not 8-byte aligned", tc.locale, len(encoded))
			}
			if len(encoded) != len(rules)*8 {
				t.Fatalf("EncodeBytecode(%q) len = %d, want %d", tc.locale, len(encoded), len(rules)*8)
			}

			if tc.wantFirst != nil {
				gotFirst := cldr.Instruction{
					RuleType: encoded[0],
					Operand:  encoded[1],
					Modulus:  binary.LittleEndian.Uint16(encoded[2:4]),
					RangeMin: binary.LittleEndian.Uint16(encoded[4:6]),
					RangeMax: binary.LittleEndian.Uint16(encoded[6:8]),
				}
				if gotFirst != *tc.wantFirst {
					t.Errorf("first decoded instruction = %+v, want %+v", gotFirst, *tc.wantFirst)
				}
			}

			for i, want := range rules {
				offset := i * 8
				got := cldr.Instruction{
					RuleType: encoded[offset],
					Operand:  encoded[offset+1],
					Modulus:  binary.LittleEndian.Uint16(encoded[offset+2 : offset+4]),
					RangeMin: binary.LittleEndian.Uint16(encoded[offset+4 : offset+6]),
					RangeMax: binary.LittleEndian.Uint16(encoded[offset+6 : offset+8]),
				}
				if got != want {
					t.Errorf("decoded instruction[%d] = %+v, want %+v", i, got, want)
				}
			}
		})
	}
}
