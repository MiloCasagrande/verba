// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba

import (
	"encoding/binary"
	"math"
	"strconv"
	"strings"
)

// Plural categories, in jump matrix slot order.
const (
	CategoryZero  uint8 = 0
	CategoryOne   uint8 = 1
	CategoryTwo   uint8 = 2
	CategoryFew   uint8 = 3
	CategoryMany  uint8 = 4
	CategoryOther uint8 = 5
)

// Plural bytecode opcodes and operands. See docs/specs/data_model_and_format.md.
const (
	opCategory uint8 = 0x01
	opOr       uint8 = 0x02
	opIn       uint8 = 0x03
	opNotIn    uint8 = 0x04
	opRange    uint8 = 0x05

	operandN uint8 = 0
	operandI uint8 = 1
	operandV uint8 = 2
	operandF uint8 = 3
	operandT uint8 = 4
	operandW uint8 = 5

	instructionSize = 16
)

// CLDROperands holds the Unicode TR35 plural operands of a number.
type CLDROperands struct {
	N        float64 // absolute value
	I        uint64  // integer digits
	V        uint64  // number of visible fraction digits, with trailing zeros
	F        uint64  // visible fraction digits, with trailing zeros
	T        uint64  // visible fraction digits, without trailing zeros
	W        uint64  // number of visible fraction digits, without trailing zeros
	Fraction bool    // N has a non-zero fractional part
}

// ParseOperands extracts CLDR operands from a numeric or string argument.
func ParseOperands(val any) (CLDROperands, bool) {
	switch v := val.(type) {
	case int:
		return intOperands(int64(v)), true
	case int64:
		return intOperands(v), true
	case int32:
		return intOperands(int64(v)), true
	case int16:
		return intOperands(int64(v)), true
	case int8:
		return intOperands(int64(v)), true
	case uint:
		return uintOperands(uint64(v)), true
	case uint64:
		return uintOperands(v), true
	case uint32:
		return uintOperands(uint64(v)), true
	case uint16:
		return uintOperands(uint64(v)), true
	case uint8:
		return uintOperands(uint64(v)), true
	case float64:
		return parseOperandsString(strconv.FormatFloat(math.Abs(v), 'f', -1, 64))
	case float32:
		return parseOperandsString(strconv.FormatFloat(math.Abs(float64(v)), 'f', -1, 32))
	case string:
		return parseOperandsString(v)
	default:
		return CLDROperands{}, false
	}
}

func intOperands(v int64) CLDROperands {
	if v < 0 {
		return uintOperands(uint64(-(v + 1)) + 1)
	}
	return uintOperands(uint64(v))
}

func uintOperands(v uint64) CLDROperands {
	return CLDROperands{N: float64(v), I: v}
}

func parseOperandsString(s string) (CLDROperands, bool) {
	s = strings.TrimSpace(s)
	if s != "" && (s[0] == '-' || s[0] == '+') {
		s = s[1:]
	}
	intPart, frac, _ := strings.Cut(s, ".")
	i, err := strconv.ParseUint(intPart, 10, 64)
	if err != nil {
		return CLDROperands{}, false
	}

	ops := CLDROperands{N: float64(i), I: i, V: uint64(len(frac))}
	if frac == "" {
		return ops, true
	}
	if ops.F, err = strconv.ParseUint(frac, 10, 64); err != nil {
		return CLDROperands{}, false
	}
	trimmed := strings.TrimRight(frac, "0")
	ops.W = uint64(len(trimmed))
	if trimmed != "" {
		ops.T, _ = strconv.ParseUint(trimmed, 10, 64)
		ops.Fraction = true
	}
	if n, err := strconv.ParseFloat(intPart+"."+frac, 64); err == nil {
		ops.N = n
	}
	return ops, true
}

// operandInRange reports whether the operand (modulo mod, when non-zero)
// lies in [min, max]. A non-integer n is never in an integer range.
func operandInRange(ops *CLDROperands, operand uint8, mod, min, max uint32) bool {
	var val uint64
	switch operand {
	case operandN:
		if ops.Fraction {
			return false
		}
		val = uint64(ops.N)
	case operandI:
		val = ops.I
	case operandV:
		val = ops.V
	case operandF:
		val = ops.F
	case operandT:
		val = ops.T
	case operandW:
		val = ops.W
	default: // e and c: compact exponent, always 0
		val = 0
	}
	if mod > 0 {
		val %= uint64(mod)
	}
	return val >= uint64(min) && val <= uint64(max)
}

// evaluatePlural runs the plural bytecode of a locale and returns the first
// category whose rule holds, or CategoryOther.
func evaluatePlural(bytecode []byte, ops *CLDROperands) uint8 {
	current := -1   // category of the rule being evaluated
	groupOK := true // all relations so far in the current AND group hold
	inRelation := false
	relIn, relNegate := false, false

	closeRelation := func() {
		if inRelation {
			groupOK = groupOK && relIn != relNegate
			inRelation = false
		}
	}
	// closeGroup reports whether the group that just ended matched
	closeGroup := func() bool {
		closeRelation()
		return current >= 0 && groupOK
	}

	for pos := 0; pos+instructionSize <= len(bytecode); pos += instructionSize {
		inst := bytecode[pos : pos+instructionSize]
		op, arg := inst[0], inst[1]
		mod := binary.LittleEndian.Uint32(inst[4:8])
		min := binary.LittleEndian.Uint32(inst[8:12])
		max := binary.LittleEndian.Uint32(inst[12:16])

		switch op {
		case opCategory:
			if closeGroup() {
				return uint8(current)
			}
			if arg > CategoryOther {
				return CategoryOther // corrupted bytecode
			}
			current = int(arg)
			groupOK = true
		case opOr:
			if closeGroup() {
				return uint8(current)
			}
			groupOK = true
		case opIn, opNotIn:
			closeRelation()
			inRelation = true
			relNegate = op == opNotIn
			relIn = operandInRange(ops, arg, mod, min, max)
		case opRange:
			relIn = relIn || operandInRange(ops, arg, mod, min, max)
		default:
			return CategoryOther
		}
	}

	if closeGroup() {
		return uint8(current)
	}
	return CategoryOther
}

// EvaluateCategory returns the plural category of num under the given plural
// bytecode. Values that are not numbers get CategoryOther.
func EvaluateCategory(bytecode []byte, num any) uint8 {
	ops, ok := ParseOperands(num)
	if !ok {
		return CategoryOther
	}
	return evaluatePlural(bytecode, &ops)
}
