// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

// Package cldr turns CLDR plural rules into the sMO plural bytecode that the
// runtimes evaluate without any locale-specific code.
package cldr

import (
	"encoding/binary"
	"fmt"
	"math"
	"strconv"
	"strings"
)

// Plural categories, in the order of the sMO jump matrix slots.
const (
	CategoryZero  uint8 = 0
	CategoryOne   uint8 = 1
	CategoryTwo   uint8 = 2
	CategoryFew   uint8 = 3
	CategoryMany  uint8 = 4
	CategoryOther uint8 = 5
)

// CategoryNames maps category names to their slot index.
var CategoryNames = map[string]uint8{
	"zero": CategoryZero, "one": CategoryOne, "two": CategoryTwo,
	"few": CategoryFew, "many": CategoryMany, "other": CategoryOther,
}

// Operands defined by Unicode TR35. The runtimes always use 0 for e and c,
// since they never format compact numbers.
const (
	OperandN uint8 = 0 // absolute value
	OperandI uint8 = 1 // integer digits
	OperandV uint8 = 2 // number of visible fraction digits, with trailing zeros
	OperandF uint8 = 3 // visible fraction digits, with trailing zeros
	OperandT uint8 = 4 // visible fraction digits, without trailing zeros
	OperandW uint8 = 5 // number of visible fraction digits, without trailing zeros
	OperandE uint8 = 6 // compact decimal exponent
	OperandC uint8 = 7 // synonym of e
)

var operandNames = map[string]uint8{
	"n": OperandN, "i": OperandI, "v": OperandV, "f": OperandF,
	"t": OperandT, "w": OperandW, "e": OperandE, "c": OperandC,
}

// Bytecode opcodes. A plural table is a sequence of 16-byte instructions:
//
//	[op u8][arg u8][reserved u16][modulus u32][min u32][max u32]
//
// OpCategory starts the rule of category arg. A rule is a disjunction of
// groups separated by OpOr; a group is a conjunction of relations. OpIn and
// OpNotIn start a relation on operand arg (value % modulus when modulus > 0)
// with one range; each following OpRange adds another range to it.
const (
	OpCategory uint8 = 0x01
	OpOr       uint8 = 0x02
	OpIn       uint8 = 0x03
	OpNotIn    uint8 = 0x04
	OpRange    uint8 = 0x05

	// InstructionSize is the size in bytes of one bytecode instruction.
	InstructionSize = 16
)

// Instruction is one decoded bytecode instruction.
type Instruction struct {
	Op      uint8
	Arg     uint8
	Modulus uint32
	Min     uint32
	Max     uint32
}

// Encode serializes the instruction as 16 little-endian bytes.
func (inst Instruction) Encode() []byte {
	b := make([]byte, InstructionSize)
	b[0] = inst.Op
	b[1] = inst.Arg
	binary.LittleEndian.PutUint32(b[4:8], inst.Modulus)
	binary.LittleEndian.PutUint32(b[8:12], inst.Min)
	binary.LittleEndian.PutUint32(b[12:16], inst.Max)
	return b
}

// pluralRules holds CLDR cardinal rules in CLDR syntax, keyed by locale.
// Categories absent from a locale fall back to "other".
var pluralRules = map[string][]string{
	"en": {"one: i = 1 and v = 0"},
	"de": {"one: i = 1 and v = 0"},
	"nl": {"one: i = 1 and v = 0"},
	"it": {
		"one: i = 1 and v = 0",
		"many: e = 0 and i != 0 and i % 1000000 = 0 and v = 0 or e != 0..5",
	},
	"es": {
		"one: n = 1",
		"many: e = 0 and i != 0 and i % 1000000 = 0 and v = 0 or e != 0..5",
	},
	"pt": {
		"one: i = 0..1",
		"many: e = 0 and i != 0 and i % 1000000 = 0 and v = 0 or e != 0..5",
	},
	"pt_PT": {
		"one: i = 1 and v = 0",
		"many: e = 0 and i != 0 and i % 1000000 = 0 and v = 0 or e != 0..5",
	},
	"fr": {
		"one: i = 0,1",
		"many: e = 0 and i != 0 and i % 1000000 = 0 and v = 0 or e != 0..5",
	},
	"ru": {
		"one: v = 0 and i % 10 = 1 and i % 100 != 11",
		"few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14",
		"many: v = 0 and i % 10 = 0 or v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 11..14",
	},
	"uk": {
		"one: v = 0 and i % 10 = 1 and i % 100 != 11",
		"few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14",
		"many: v = 0 and i % 10 = 0 or v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 11..14",
	},
	"be": {
		"one: n % 10 = 1 and n % 100 != 11",
		"few: n % 10 = 2..4 and n % 100 != 12..14",
		"many: n % 10 = 0 or n % 10 = 5..9 or n % 100 = 11..14",
	},
	"pl": {
		"one: i = 1 and v = 0",
		"few: v = 0 and i % 10 = 2..4 and i % 100 != 12..14",
		"many: v = 0 and i != 1 and i % 10 = 0..1 or v = 0 and i % 10 = 5..9 or v = 0 and i % 100 = 12..14",
	},
	"cs": {"one: i = 1 and v = 0", "few: i = 2..4 and v = 0", "many: v != 0"},
	"sk": {"one: i = 1 and v = 0", "few: i = 2..4 and v = 0", "many: v != 0"},
	"ar": {
		"zero: n = 0",
		"one: n = 1",
		"two: n = 2",
		"few: n % 100 = 3..10",
		"many: n % 100 = 11..99",
	},
	"he": {"one: i = 1 and v = 0 or i = 0 and v != 0", "two: i = 2 and v = 0"},
	"ja": {},
	"zh": {},
	"ko": {},
	"vi": {},
	"th": {},
}

// defaultRules applies to locales without an entry in pluralRules.
var defaultRules = []string{"one: i = 1 and v = 0"}

// Rule is one parsed plural rule.
type Rule struct {
	Category uint8
	Groups   [][]Relation // OR of AND groups
}

// Relation is one condition such as "i % 10 = 2..4".
type Relation struct {
	Operand uint8
	Modulus uint32
	Negate  bool
	Ranges  [][2]uint32
}

// normalizeLocale converts "pt-PT" to "pt_PT" and returns it with its language.
func normalizeLocale(locale string) (string, string) {
	norm := strings.ReplaceAll(strings.TrimSpace(locale), "-", "_")
	lang, rest, _ := strings.Cut(norm, "_")
	lang = strings.ToLower(lang)
	if rest == "" {
		return lang, lang
	}
	return lang + "_" + rest, lang
}

// RulesForLocale returns the parsed cardinal plural rules for a locale.
func RulesForLocale(locale string) ([]Rule, error) {
	full, lang := normalizeLocale(locale)
	src, ok := pluralRules[full]
	if !ok {
		src, ok = pluralRules[lang]
	}
	if !ok {
		src = defaultRules
	}

	rules := make([]Rule, 0, len(src))
	for _, line := range src {
		rule, err := ParseRule(line)
		if err != nil {
			return nil, fmt.Errorf("plural rule %q for locale %s: %w", line, locale, err)
		}
		rules = append(rules, rule)
	}
	return rules, nil
}

// ParseRule parses "category: condition" in CLDR plural rule syntax.
// Samples starting with '@' are ignored.
func ParseRule(line string) (Rule, error) {
	name, cond, ok := strings.Cut(line, ":")
	if !ok {
		return Rule{}, fmt.Errorf("missing ':'")
	}
	cat, ok := CategoryNames[strings.TrimSpace(name)]
	if !ok {
		return Rule{}, fmt.Errorf("unknown category %q", strings.TrimSpace(name))
	}
	if at := strings.IndexByte(cond, '@'); at != -1 {
		cond = cond[:at]
	}

	rule := Rule{Category: cat}
	for _, orPart := range strings.Split(cond, " or ") {
		var group []Relation
		for _, andPart := range strings.Split(orPart, " and ") {
			rel, err := parseRelation(strings.TrimSpace(andPart))
			if err != nil {
				return Rule{}, err
			}
			group = append(group, rel)
		}
		rule.Groups = append(rule.Groups, group)
	}
	return rule, nil
}

func parseRelation(s string) (Relation, error) {
	var rel Relation
	var lhs, rhs string
	switch {
	case strings.Contains(s, "!="):
		lhs, rhs, _ = strings.Cut(s, "!=")
		rel.Negate = true
	case strings.Contains(s, "="):
		lhs, rhs, _ = strings.Cut(s, "=")
	default:
		return rel, fmt.Errorf("unsupported relation %q", s)
	}

	expr := strings.Fields(lhs)
	op, ok := operandNames[expr[0]]
	if !ok {
		return rel, fmt.Errorf("unknown operand %q", expr[0])
	}
	rel.Operand = op
	if len(expr) == 3 && expr[1] == "%" {
		mod, err := strconv.ParseUint(expr[2], 10, 32)
		if err != nil {
			return rel, fmt.Errorf("bad modulus in %q", s)
		}
		rel.Modulus = uint32(mod)
	} else if len(expr) != 1 {
		return rel, fmt.Errorf("unsupported expression %q", lhs)
	}

	for _, item := range strings.Split(rhs, ",") {
		lo, hi, isRange := strings.Cut(strings.TrimSpace(item), "..")
		min, err := strconv.ParseUint(strings.TrimSpace(lo), 10, 32)
		if err != nil {
			return rel, fmt.Errorf("bad value in %q", s)
		}
		max := min
		if isRange {
			if max, err = strconv.ParseUint(strings.TrimSpace(hi), 10, 32); err != nil {
				return rel, fmt.Errorf("bad range in %q", s)
			}
		}
		rel.Ranges = append(rel.Ranges, [2]uint32{uint32(min), uint32(max)})
	}
	return rel, nil
}

// Encode returns the bytecode of a rule set.
func Encode(rules []Rule) []byte {
	var buf []byte
	for _, rule := range rules {
		buf = append(buf, Instruction{Op: OpCategory, Arg: rule.Category}.Encode()...)
		for g, group := range rule.Groups {
			if g > 0 {
				buf = append(buf, Instruction{Op: OpOr}.Encode()...)
			}
			for _, rel := range group {
				op := OpIn
				if rel.Negate {
					op = OpNotIn
				}
				for r, rng := range rel.Ranges {
					if r > 0 {
						op = OpRange
					}
					buf = append(buf, Instruction{Op: op, Arg: rel.Operand, Modulus: rel.Modulus, Min: rng[0], Max: rng[1]}.Encode()...)
				}
			}
		}
	}
	return buf
}

// EncodeBytecode returns the plural bytecode for a locale.
func EncodeBytecode(locale string) ([]byte, error) {
	rules, err := RulesForLocale(locale)
	if err != nil {
		return nil, err
	}
	return Encode(rules), nil
}

// Operands holds the TR35 plural operands of a number.
type Operands struct {
	N        float64
	I, F, T  uint64
	V, W     uint64
	Fraction bool // N has a non-zero fractional part
}

// OperandsFromString parses a decimal string such as "1.50".
func OperandsFromString(s string) (Operands, bool) {
	s = strings.TrimPrefix(strings.TrimPrefix(strings.TrimSpace(s), "-"), "+")
	intPart, frac, _ := strings.Cut(s, ".")
	i, err := strconv.ParseUint(intPart, 10, 64)
	if err != nil {
		return Operands{}, false
	}
	ops := Operands{I: i, N: float64(i), V: uint64(len(frac))}
	if frac != "" {
		f, err := strconv.ParseUint(frac, 10, 64)
		if err != nil {
			return Operands{}, false
		}
		ops.F = f
		trimmed := strings.TrimRight(frac, "0")
		ops.W = uint64(len(trimmed))
		if trimmed != "" {
			ops.T, _ = strconv.ParseUint(trimmed, 10, 64)
			ops.Fraction = true
		}
		ops.N, _ = strconv.ParseFloat(intPart+"."+frac, 64)
	}
	return ops, true
}

func (rel Relation) holds(ops Operands) bool {
	var val uint64
	switch rel.Operand {
	case OperandN:
		if ops.Fraction {
			// A non-integer n is never "in" a list of integer ranges.
			return rel.Negate
		}
		val = uint64(math.Trunc(ops.N))
	case OperandI:
		val = ops.I
	case OperandV:
		val = ops.V
	case OperandF:
		val = ops.F
	case OperandT:
		val = ops.T
	case OperandW:
		val = ops.W
	}
	if rel.Modulus > 0 {
		val %= uint64(rel.Modulus)
	}
	in := false
	for _, r := range rel.Ranges {
		if val >= uint64(r[0]) && val <= uint64(r[1]) {
			in = true
			break
		}
	}
	return in != rel.Negate
}

// Category returns the plural category of ops under rules. The runtimes
// implement the same evaluation over the encoded bytecode.
func Category(rules []Rule, ops Operands) uint8 {
	for _, rule := range rules {
		for _, group := range rule.Groups {
			all := true
			for _, rel := range group {
				if !rel.holds(ops) {
					all = false
					break
				}
			}
			if all {
				return rule.Category
			}
		}
	}
	return CategoryOther
}
