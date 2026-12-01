// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package verba

import (
	"fmt"
	"sort"
	"strconv"
	"strings"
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

// resolveVariable extracts the argument for a given variable index.
func resolveVariable(varIdx uint16, args Args) (any, bool) {
	if len(args) == 0 {
		return nil, false
	}

	// 1. Direct index lookup by string key "0", "1", etc.
	idxStr := strconv.Itoa(int(varIdx))
	if val, ok := args[idxStr]; ok {
		return val, true
	}
	if val, ok := args["$"+idxStr]; ok {
		return val, true
	}

	// 2. If exactly 1 argument is present, index 0 resolves to it
	if len(args) == 1 && varIdx == 0 {
		for _, v := range args {
			return v, true
		}
	}

	// 3. Common semantic names for index 0
	if varIdx == 0 {
		if val, ok := args["count"]; ok {
			return val, true
		}
		if val, ok := args["n"]; ok {
			return val, true
		}
		if val, ok := args["name"]; ok {
			return val, true
		}
	}

	// 4. Deterministic sorted key fallback
	keys := make([]string, 0, len(args))
	for k := range args {
		keys = append(keys, k)
	}
	sort.Strings(keys)

	if int(varIdx) < len(keys) {
		return args[keys[varIdx]], true
	}

	return nil, false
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

// interpolateVariant assembles template segments into an output string.
func (c *Catalog) interpolateVariant(varOffset uint32, args Args, isRTL bool) string {
	data := c.data
	if uint64(varOffset)+2 > uint64(len(data)) {
		return ""
	}

	segmentCount := int(c.readUint16(uint64(varOffset)))
	pos := uint64(varOffset) + 2

	var sb strings.Builder

	for i := 0; i < segmentCount; i++ {
		if pos+5 > uint64(len(data)) {
			break
		}
		segType := data[pos]
		strOffset := c.readUint16(pos + 1)
		strLen := c.readUint16(pos + 3)
		pos += 5

		switch segType {
		case 0x00: // Literal UTF-8 text slice
			start := int(strOffset)
			end := start + int(strLen)
			if start <= len(data) && end <= len(data) {
				sb.Write(data[start:end])
			}

		case 0x01, 0x02: // Parameter variable (0x01 positional, 0x02 formatted)
			val, ok := resolveVariable(strOffset, args)
			var paramStr string
			if ok {
				paramStr = formatArgValue(val)
			} else {
				paramStr = "{" + strconv.Itoa(int(strOffset)) + "}"
			}

			if isRTL {
				sb.WriteString(bidiFSI)
				sb.WriteString(paramStr)
				sb.WriteString(bidiPDI)
			} else {
				sb.WriteString(paramStr)
			}
		}
	}

	return sb.String()
}
