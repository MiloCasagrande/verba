// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba

import (
	"encoding/binary"
	"math"
	"strconv"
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

// DecodeInstruction decodes an 8-byte slice into an Instruction.
func DecodeInstruction(b []byte) Instruction {
	return Instruction{
		RuleType: b[0],
		Operand:  b[1],
		Modulus:  binary.LittleEndian.Uint16(b[2:4]),
		RangeMin: binary.LittleEndian.Uint16(b[4:6]),
		RangeMax: binary.LittleEndian.Uint16(b[6:8]),
	}
}

// CLDROperands represents the parsed operands of a number according to Unicode TR35.
type CLDROperands struct {
	N float64 // absolute value
	I uint64  // integer digits
	V uint8   // visible fraction count
	F uint64  // visible fraction digits with trailing zeros
	T uint64  // visible fraction digits without trailing zeros
	W uint8   // visible fraction digits count without trailing zeros
}

// ParseOperands extracts CLDR operands from an arbitrary numeric or string argument.
func ParseOperands(val any) (CLDROperands, bool) {
	if val == nil {
		return CLDROperands{}, false
	}

	switch v := val.(type) {
	case int:
		n := uint64(v)
		if v < 0 {
			n = uint64(-v)
		}
		return CLDROperands{N: float64(n), I: n}, true
	case int64:
		n := uint64(v)
		if v < 0 {
			n = uint64(-v)
		}
		return CLDROperands{N: float64(n), I: n}, true
	case int32:
		n := uint64(v)
		if v < 0 {
			n = uint64(-v)
		}
		return CLDROperands{N: float64(n), I: n}, true
	case int16:
		n := uint64(v)
		if v < 0 {
			n = uint64(-v)
		}
		return CLDROperands{N: float64(n), I: n}, true
	case int8:
		n := uint64(v)
		if v < 0 {
			n = uint64(-v)
		}
		return CLDROperands{N: float64(n), I: n}, true
	case uint:
		return CLDROperands{N: float64(v), I: uint64(v)}, true
	case uint64:
		return CLDROperands{N: float64(v), I: v}, true
	case uint32:
		return CLDROperands{N: float64(v), I: uint64(v)}, true
	case uint16:
		return CLDROperands{N: float64(v), I: uint64(v)}, true
	case uint8:
		return CLDROperands{N: float64(v), I: uint64(v)}, true
	case float64:
		return parseOperandsFloat(v)
	case float32:
		return parseOperandsFloat(float64(v))
	case string:
		return parseOperandsString(v)
	default:
		return CLDROperands{}, false
	}
}

func parseOperandsFloat(f float64) (CLDROperands, bool) {
	absF := math.Abs(f)
	s := strconv.FormatFloat(absF, 'f', -1, 64)
	return parseOperandsString(s)
}

func parseOperandsString(s string) (CLDROperands, bool) {
	s = strings.TrimSpace(s)
	if s == "" {
		return CLDROperands{}, false
	}
	if s[0] == '-' || s[0] == '+' {
		s = s[1:]
	}

	parts := strings.Split(s, ".")
	intPart := parts[0]
	iVal, err := strconv.ParseUint(intPart, 10, 64)
	if err != nil {
		return CLDROperands{}, false
	}

	var ops CLDROperands
	ops.I = iVal

	if len(parts) == 1 {
		ops.N = float64(iVal)
		return ops, true
	}

	fracPart := parts[1]
	ops.V = uint8(len(fracPart))

	fVal, _ := strconv.ParseUint(fracPart, 10, 64)
	ops.F = fVal

	trimmedFrac := strings.TrimRight(fracPart, "0")
	ops.W = uint8(len(trimmedFrac))
	if len(trimmedFrac) > 0 {
		tVal, _ := strconv.ParseUint(trimmedFrac, 10, 64)
		ops.T = tVal
	}

	nVal, err := strconv.ParseFloat(s, 64)
	if err == nil {
		ops.N = nVal
	} else {
		ops.N = float64(iVal)
	}

	return ops, true
}

// Match evaluates whether the instruction condition holds for the operands.
func (inst Instruction) Match(ops *CLDROperands) bool {
	var val uint64
	switch inst.Operand {
	case OperandN:
		val = uint64(ops.N)
	case OperandI:
		val = ops.I
	case OperandV:
		val = uint64(ops.V)
	case OperandF:
		val = ops.F
	case OperandT:
		val = ops.T
	case OperandW:
		val = uint64(ops.W)
	default:
		return false
	}

	if inst.Modulus > 0 {
		val = val % uint64(inst.Modulus)
	}

	return val >= uint64(inst.RangeMin) && val <= uint64(inst.RangeMax)
}

// EvaluateCategory determines the CLDR plural category for a value.
func EvaluateCategory(locale string, bytecode []byte, num any) uint8 {
	ops, ok := ParseOperands(num)
	if !ok {
		return CategoryOther
	}

	// Normalize locale language
	norm := strings.ToLower(strings.TrimSpace(locale))
	norm = strings.ReplaceAll(norm, "-", "_")
	lang := norm
	if idx := strings.IndexByte(norm, '_'); idx != -1 {
		lang = norm[:idx]
	}

	// 1. If embedded bytecode exists, decode and evaluate instructions
	numInst := len(bytecode) / 8
	if numInst > 0 {
		instructions := make([]Instruction, numInst)
		for i := 0; i < numInst; i++ {
			instructions[i] = DecodeInstruction(bytecode[i*8 : (i+1)*8])
		}

		switch lang {
		case "en", "de", "es", "it", "nl", "pt":
			// 2 instructions: one: i = 1 and v = 0
			if len(instructions) >= 2 && instructions[0].Match(&ops) && instructions[1].Match(&ops) {
				return CategoryOne
			}
			return CategoryOther

		case "fr":
			// 2 instructions: one: i in 0..1 and v = 0
			if len(instructions) >= 2 && instructions[0].Match(&ops) && instructions[1].Match(&ops) {
				return CategoryOne
			}
			return CategoryOther

		case "ru", "uk", "be":
			// Slavic rules:
			// one: v = 0 and i % 10 = 1 and i % 100 != 11
			// few: v = 0 and i % 10 in 2..4 and i % 100 not in 12..14
			// many: v = 0 and (i % 10 = 0 or i % 10 in 5..9 or i % 100 in 11..14)
			if ops.V == 0 {
				mod10 := ops.I % 10
				mod100 := ops.I % 100
				if mod10 == 1 && mod100 != 11 {
					return CategoryOne
				}
				if mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) {
					return CategoryFew
				}
				if mod10 == 0 || (mod10 >= 5 && mod10 <= 9) || (mod100 >= 11 && mod100 <= 14) {
					return CategoryMany
				}
			}
			return CategoryOther

		case "pl":
			// Polish rules:
			// one: i = 1 and v = 0
			// few: v = 0 and i % 10 in 2..4 and i % 100 not in 12..14
			// many: v = 0 and i != 1 and i % 10 in 0..1 or v = 0 and i % 10 in 5..9 or v = 0 and i % 100 in 12..14
			if ops.V == 0 {
				if ops.I == 1 {
					return CategoryOne
				}
				mod10 := ops.I % 10
				mod100 := ops.I % 100
				if mod10 >= 2 && mod10 <= 4 && (mod100 < 12 || mod100 > 14) {
					return CategoryFew
				}
				return CategoryMany
			}
			return CategoryOther

		case "ar":
			// Arabic rules:
			// zero: n = 0, one: n = 1, two: n = 2, few: n % 100 in 3..10, many: n % 100 in 11..99
			nInt := uint64(ops.N)
			if ops.N == 0 {
				return CategoryZero
			}
			if ops.N == 1 {
				return CategoryOne
			}
			if ops.N == 2 {
				return CategoryTwo
			}
			mod100 := nInt % 100
			if mod100 >= 3 && mod100 <= 10 {
				return CategoryFew
			}
			if mod100 >= 11 && mod100 <= 99 {
				return CategoryMany
			}
			return CategoryOther

		case "ja", "zh", "ko", "vi", "th":
			return CategoryOther

		default:
			// Fallback evaluation against bytecode instructions
			allMatch := true
			for _, inst := range instructions {
				if !inst.Match(&ops) {
					allMatch = false
					break
				}
			}
			if allMatch {
				return CategoryOne
			}
			return CategoryOther
		}
	}

	// 2. Default fallback if no bytecode in header
	if ops.I == 1 && ops.V == 0 {
		return CategoryOne
	}
	return CategoryOther
}
