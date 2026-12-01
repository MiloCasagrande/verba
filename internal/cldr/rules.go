// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package cldr

import (
	"encoding/binary"
	"strings"
)

const (
	RuleTypeCardinal uint8 = 0x01
	RuleTypeOrdinal  uint8 = 0x02

	OperandN uint8 = 0 // absolute value of the source number
	OperandI uint8 = 1 // integer digits of the source number
	OperandV uint8 = 2 // number of visible fraction digits
	OperandF uint8 = 3 // visible fraction digits
	OperandT uint8 = 4 // visible fraction digits without trailing zeros
	OperandW uint8 = 5 // count of visible fraction digits without trailing zeros

	CategoryZero  uint8 = 0
	CategoryOne   uint8 = 1
	CategoryTwo   uint8 = 2
	CategoryFew   uint8 = 3
	CategoryMany  uint8 = 4
	CategoryOther uint8 = 5
)

// Instruction represents a compact 8-byte CLDR modulo condition bytecode.
// Layout: [RuleType: 1B] [Operand: 1B] [Modulus: 2B] [RangeMin: 2B] [RangeMax: 2B]
type Instruction struct {
	RuleType uint8
	Operand  uint8
	Modulus  uint16
	RangeMin uint16
	RangeMax uint16
}

// Encode serializes the instruction into standard Little-Endian 8 bytes.
func (inst Instruction) Encode() []byte {
	b := make([]byte, 8)
	b[0] = inst.RuleType
	b[1] = inst.Operand
	binary.LittleEndian.PutUint16(b[2:4], inst.Modulus)
	binary.LittleEndian.PutUint16(b[4:6], inst.RangeMin)
	binary.LittleEndian.PutUint16(b[6:8], inst.RangeMax)
	return b
}

// RulesForLocale returns the canonical CLDR modulo bytecode instructions for a given locale.
func RulesForLocale(locale string) []Instruction {
	norm := strings.ToLower(strings.TrimSpace(locale))
	norm = strings.ReplaceAll(norm, "-", "_")
	lang := norm
	if idx := strings.IndexByte(norm, '_'); idx != -1 {
		lang = norm[:idx]
	}

	switch lang {
	case "en", "de", "es", "it", "nl", "pt":
		// one: i = 1 and v = 0
		return []Instruction{
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
			{RuleType: RuleTypeCardinal, Operand: OperandV, Modulus: 0, RangeMin: 0, RangeMax: 0},
		}

	case "fr":
		// one: i in 0..1 and v = 0
		return []Instruction{
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 0, RangeMin: 0, RangeMax: 1},
			{RuleType: RuleTypeCardinal, Operand: OperandV, Modulus: 0, RangeMin: 0, RangeMax: 0},
		}

	case "ru", "uk", "be":
		// Slavic rules:
		// one: v = 0 and i % 10 = 1 and i % 100 != 11
		// few: v = 0 and i % 10 in 2..4 and i % 100 not in 12..14
		return []Instruction{
			{RuleType: RuleTypeCardinal, Operand: OperandV, Modulus: 0, RangeMin: 0, RangeMax: 0},
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 10, RangeMin: 1, RangeMax: 1},
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 10, RangeMin: 2, RangeMax: 4},
		}

	case "pl":
		// Polish rules:
		// one: i = 1 and v = 0
		// few: v = 0 and i % 10 in 2..4 and i % 100 not in 12..14
		return []Instruction{
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
			{RuleType: RuleTypeCardinal, Operand: OperandV, Modulus: 0, RangeMin: 0, RangeMax: 0},
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 10, RangeMin: 2, RangeMax: 4},
		}

	case "ar":
		// Arabic rules:
		// zero: n = 0, one: n = 1, two: n = 2, few: n % 100 in 3..10, many: n % 100 in 11..99
		return []Instruction{
			{RuleType: RuleTypeCardinal, Operand: OperandN, Modulus: 0, RangeMin: 0, RangeMax: 0},
			{RuleType: RuleTypeCardinal, Operand: OperandN, Modulus: 0, RangeMin: 1, RangeMax: 1},
			{RuleType: RuleTypeCardinal, Operand: OperandN, Modulus: 0, RangeMin: 2, RangeMax: 2},
			{RuleType: RuleTypeCardinal, Operand: OperandN, Modulus: 100, RangeMin: 3, RangeMax: 10},
			{RuleType: RuleTypeCardinal, Operand: OperandN, Modulus: 100, RangeMin: 11, RangeMax: 99},
		}

	case "ja", "zh", "ko", "vi", "th":
		// Asian languages: only other category
		return []Instruction{}

	default:
		// Default to en rules
		return []Instruction{
			{RuleType: RuleTypeCardinal, Operand: OperandI, Modulus: 0, RangeMin: 1, RangeMax: 1},
			{RuleType: RuleTypeCardinal, Operand: OperandV, Modulus: 0, RangeMin: 0, RangeMax: 0},
		}
	}
}

// EncodeBytecode encodes instructions for a locale into an 8-byte aligned byte slice.
func EncodeBytecode(locale string) []byte {
	instructions := RulesForLocale(locale)
	buf := make([]byte, 0, len(instructions)*8)
	for _, inst := range instructions {
		buf = append(buf, inst.Encode()...)
	}
	// Guarantee 8-byte alignment
	rem := len(buf) % 8
	if rem != 0 {
		buf = append(buf, make([]byte, 8-rem)...)
	}
	return buf
}
