// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package po

import (
	"fmt"
	"sort"
	"strings"

	"github.com/MiloCasagrande/verba/internal/extractor"
)

// escapePO escapes characters for PO string literals.
func escapePO(s string) string {
	var sb strings.Builder
	for i := 0; i < len(s); i++ {
		b := s[i]
		switch b {
		case '\\':
			sb.WriteString(`\\`)
		case '"':
			sb.WriteString(`\"`)
		case '\n':
			sb.WriteString(`\n`)
		case '\r':
			sb.WriteString(`\r`)
		case '\t':
			sb.WriteString(`\t`)
		default:
			sb.WriteByte(b)
		}
	}
	return sb.String()
}

// formatPOString formats a string into a Gettext PO quoted string (single or multi-line).
func formatPOString(s string) string {
	if s == "" {
		return `""`
	}
	if !strings.Contains(s, "\n") {
		return `"` + escapePO(s) + `"`
	}

	var sb strings.Builder
	sb.WriteString(`""` + "\n")
	lines := strings.SplitAfter(s, "\n")
	for i, line := range lines {
		if line == "" {
			continue
		}
		sb.WriteString(`"` + escapePO(line) + `"`)
		if i < len(lines)-1 && lines[i+1] != "" {
			sb.WriteString("\n")
		}
	}
	return sb.String()
}

// isMF2String checks if a string contains Unicode MF2 syntax indicators.
func isMF2String(s string) bool {
	return strings.Contains(s, "{$") ||
		strings.Contains(s, "{ $") ||
		strings.Contains(s, "{|") ||
		strings.Contains(s, "{ |") ||
		strings.Contains(s, ".match") ||
		strings.Contains(s, "{{")
}

// Serialize formats the catalog into standard GNU gettext PO/POT text.
func (c *Catalog) Serialize() string {
	var sb strings.Builder

	// Header entry
	if c.Header != nil {
		sb.WriteString("msgid \"\"\n")
		sb.WriteString("msgstr \"\"\n")
		for _, key := range c.Header.FieldOrder {
			val := c.Header.Fields[key]
			sb.WriteString(fmt.Sprintf("\"%s: %s\\n\"\n", key, escapePO(val)))
		}
		sb.WriteString("\n")
	}

	for i, entry := range c.Entries {
		if i > 0 || c.Header != nil {
			// entries separated by newline
		}

		if entry.IsObsolete {
			serializeObsoleteEntry(&sb, entry)
		} else {
			serializeActiveEntry(&sb, entry)
		}

		sb.WriteString("\n")
	}

	return sb.String()
}

func serializeActiveEntry(sb *strings.Builder, e *Entry) {
	// 1. Comments
	for _, c := range e.Comments {
		sb.WriteString(fmt.Sprintf("# %s\n", c))
	}

	// 2. Extracted comments (#.)
	for _, c := range e.ExtractedComments {
		sb.WriteString(fmt.Sprintf("#. %s\n", c))
	}

	// 3. References (#:)
	if len(e.References) > 0 {
		sb.WriteString(fmt.Sprintf("#: %s\n", strings.Join(e.References, " ")))
	}

	// 4. Flags (#,)
	if len(e.Flags) > 0 {
		sb.WriteString(fmt.Sprintf("#, %s\n", strings.Join(e.Flags, ", ")))
	}

	// 5. Previous msgid if present
	if e.PreviousMsgID != "" {
		// Every line of a multi-line string needs the "#| " prefix.
		prev := strings.ReplaceAll(formatPOString(e.PreviousMsgID), "\n", "\n#| ")
		sb.WriteString(fmt.Sprintf("#| msgid %s\n", prev))
	}

	// 6. Context
	if e.MsgCtxt != "" {
		sb.WriteString(fmt.Sprintf("msgctxt %s\n", formatPOString(e.MsgCtxt)))
	}

	// 7. MsgID
	sb.WriteString(fmt.Sprintf("msgid %s\n", formatPOString(e.MsgID)))

	// 8. Plural / Singular
	if e.MsgIDPlural != "" {
		sb.WriteString(fmt.Sprintf("msgid_plural %s\n", formatPOString(e.MsgIDPlural)))
		indices := make([]int, 0, len(e.MsgStrPlural))
		for idx := range e.MsgStrPlural {
			indices = append(indices, idx)
		}
		sort.Ints(indices)
		if len(indices) == 0 {
			sb.WriteString("msgstr[0] \"\"\n")
			sb.WriteString("msgstr[1] \"\"\n")
		} else {
			for _, idx := range indices {
				sb.WriteString(fmt.Sprintf("msgstr[%d] %s\n", idx, formatPOString(e.MsgStrPlural[idx])))
			}
		}
	} else {
		// INVARIANT: Never emit msgstr[0] without msgid_plural!
		sb.WriteString(fmt.Sprintf("msgstr %s\n", formatPOString(e.MsgStr)))
	}
}

func serializeObsoleteEntry(sb *strings.Builder, e *Entry) {
	if e.MsgCtxt != "" {
		sb.WriteString(fmt.Sprintf("#~ msgctxt %s\n", formatPOString(e.MsgCtxt)))
	}
	sb.WriteString(fmt.Sprintf("#~ msgid %s\n", formatPOString(e.MsgID)))
	if e.MsgIDPlural != "" {
		sb.WriteString(fmt.Sprintf("#~ msgid_plural %s\n", formatPOString(e.MsgIDPlural)))
		indices := make([]int, 0, len(e.MsgStrPlural))
		for idx := range e.MsgStrPlural {
			indices = append(indices, idx)
		}
		sort.Ints(indices)
		for _, idx := range indices {
			sb.WriteString(fmt.Sprintf("#~ msgstr[%d] %s\n", idx, formatPOString(e.MsgStrPlural[idx])))
		}
	} else {
		sb.WriteString(fmt.Sprintf("#~ msgstr %s\n", formatPOString(e.MsgStr)))
	}
}

// GeneratePOT generates a standard POT template string from extracted messages.
func GeneratePOT(messages []extractor.Message, sourceLocale string) (string, error) {
	cat := NewCatalog(sourceLocale)

	// Keep deterministic order while deduplicating by (Context, ID)
	entryMap := make(map[string]*Entry)
	orderedKeys := make([]string, 0)

	for _, msg := range messages {
		key := msg.Context + "\x00" + msg.ID
		e, exists := entryMap[key]
		if !exists {
			e = &Entry{
				MsgCtxt: msg.Context,
				MsgID:   msg.ID,
				MsgStr:  "",
			}
			entryMap[key] = e
			orderedKeys = append(orderedKeys, key)
		}

		if msg.SourceFile != "" {
			ref := fmt.Sprintf("%s:%d", msg.SourceFile, msg.Line)
			e.AddReference(ref)
		}
		if msg.Comment != "" {
			e.AddExtractedComment(msg.Comment)
		}

		if len(msg.LatentVars) > 0 || isMF2String(msg.ID) {
			e.AddFlag("mf2-format")
		}
	}

	for _, key := range orderedKeys {
		cat.AddEntry(entryMap[key])
	}

	return cat.Serialize(), nil
}
