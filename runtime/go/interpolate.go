// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba

import (
	"encoding/binary"
	"fmt"
	"strconv"
	"strings"
	"unsafe"
)

const (
	// BiDi Isolates
	bidiFSI = "\u2068" // First Strong Isolate
	bidiPDI = "\u2069" // Pop Directional Isolate
)

// isRTLLocale checks if a locale identifier represents a right-to-left language.
func isRTLLocale(locale string) bool {
	norm := strings.ToLower(strings.TrimSpace(locale))
	norm = strings.ReplaceAll(norm, "-", "_")
	lang := norm
	if idx := strings.IndexByte(norm, '_'); idx != -1 {
		lang = norm[:idx]
	}

	switch lang {
	case "ar", "he", "fa", "ur", "yi", "ps", "sd", "ug":
		return true
	default:
		return false
	}
}

// formatArgValue formats an argument into a string.
func formatArgValue(val any) string {
	if val == nil {
		return ""
	}
	switch v := val.(type) {
	case string:
		return v
	case int:
		return strconv.Itoa(v)
	case int64:
		return strconv.FormatInt(v, 10)
	case int32:
		return strconv.FormatInt(int64(v), 10)
	case int16:
		return strconv.FormatInt(int64(v), 10)
	case int8:
		return strconv.FormatInt(int64(v), 10)
	case uint:
		return strconv.FormatUint(uint64(v), 10)
	case uint64:
		return strconv.FormatUint(v, 10)
	case uint32:
		return strconv.FormatUint(uint64(v), 10)
	case uint16:
		return strconv.FormatUint(uint64(v), 10)
	case uint8:
		return strconv.FormatUint(uint64(v), 10)
	case float64:
		return strconv.FormatFloat(v, 'f', -1, 64)
	case float32:
		return strconv.FormatFloat(float64(v), 'f', -1, 32)
	case bool:
		if v {
			return "true"
		}
		return "false"
	default:
		return fmt.Sprint(v)
	}
}

// interpolateVariant assembles a variant's segments into the output string.
// Variable segments name their argument; a missing argument renders as {name}.
func (c *Catalog) interpolateVariant(varOffset uint32, args Args, isRTL bool) string {
	data := c.data
	base := uint64(varOffset)
	if base+variantHeaderSize > uint64(len(data)) {
		return ""
	}
	count := uint64(binary.LittleEndian.Uint16(data[base : base+2]))

	var sb strings.Builder
	for i := uint64(0); i < count; i++ {
		pos := base + variantHeaderSize + i*segmentSize
		if pos+segmentSize > uint64(len(data)) {
			break
		}
		segType := data[pos]
		off := uint64(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		n := uint64(binary.LittleEndian.Uint32(data[pos+8 : pos+12]))
		if off+n > uint64(len(data)) {
			continue
		}
		text := data[off : off+n]

		switch segType {
		case segLiteral:
			sb.Write(text)
		case segVariable:
			val, ok := args[string(text)]
			if isRTL {
				sb.WriteString(bidiFSI)
			}
			if ok {
				sb.WriteString(formatArgValue(val))
			} else {
				sb.WriteByte('{')
				sb.Write(text)
				sb.WriteByte('}')
			}
			if isRTL {
				sb.WriteString(bidiPDI)
			}
		}
	}

	return sb.String()
}

// staticString returns a static entry's text without allocating: a variant
// with no segments or a single literal segment.
func (c *Catalog) staticString(varOffset uint32) (string, bool) {
	data := c.data
	base := uint64(varOffset)
	if base+variantHeaderSize > uint64(len(data)) {
		return "", false
	}
	switch binary.LittleEndian.Uint16(data[base : base+2]) {
	case 0:
		return "", true
	case 1:
		pos := base + variantHeaderSize
		if pos+segmentSize > uint64(len(data)) || data[pos] != segLiteral {
			return "", false
		}
		off := uint64(binary.LittleEndian.Uint32(data[pos+4 : pos+8]))
		n := uint64(binary.LittleEndian.Uint32(data[pos+8 : pos+12]))
		if off+n > uint64(len(data)) {
			return "", false
		}
		if n == 0 {
			return "", true
		}
		return unsafe.String(&data[off], int(n)), true
	default:
		return "", false
	}
}
