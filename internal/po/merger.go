// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package po

import (
	"bufio"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/MiloCasagrande/verba/internal/extractor"
)

type parseTarget int

const (
	targetNone parseTarget = iota
	targetMsgCtxt
	targetMsgID
	targetMsgIDPlural
	targetMsgStr
	targetMsgStrPlural
)

// unescapeQuotedLiteral extracts and unescapes the content of "..."
func unescapeQuotedLiteral(s string) string {
	start := strings.IndexByte(s, '"')
	end := strings.LastIndexByte(s, '"')
	if start == -1 || end <= start {
		return ""
	}
	inner := s[start+1 : end]

	var sb strings.Builder
	for i := 0; i < len(inner); i++ {
		if inner[i] == '\\' && i+1 < len(inner) {
			switch inner[i+1] {
			case '\\':
				sb.WriteByte('\\')
				i++
			case '"':
				sb.WriteByte('"')
				i++
			case 'n':
				sb.WriteByte('\n')
				i++
			case 'r':
				sb.WriteByte('\r')
				i++
			case 't':
				sb.WriteByte('\t')
				i++
			default:
				sb.WriteByte(inner[i+1])
				i++
			}
		} else {
			sb.WriteByte(inner[i])
		}
	}
	return sb.String()
}

// Parse reads a PO/POT file content into a Catalog.
func Parse(content string) (*Catalog, error) {
	cat := &Catalog{
		Entries: make([]*Entry, 0),
	}

	scanner := bufio.NewScanner(strings.NewReader(content))
	var curEntry *Entry
	var target parseTarget
	var pluralIndex int
	inPrevMsgID := false // inside a "#| msgid" block, whose continuation lines start with "#| \""

	flushEntry := func() {
		if curEntry == nil {
			return
		}
		// Check if it's the header entry: msgid == "" && msgctxt == "" && header not yet parsed
		if curEntry.MsgID == "" && curEntry.MsgCtxt == "" && cat.Header == nil {
			cat.Header = parseHeader(curEntry.MsgStr)
		} else if curEntry.MsgID != "" || curEntry.MsgCtxt != "" {
			cat.Entries = append(cat.Entries, curEntry)
		}
		curEntry = nil
		target = targetNone
	}

	getOrCreateEntry := func() *Entry {
		if curEntry == nil {
			curEntry = &Entry{
				MsgStrPlural: make(map[int]string),
			}
		}
		return curEntry
	}

	for scanner.Scan() {
		line := strings.TrimRight(scanner.Text(), "\r\n")
		trimmed := strings.TrimSpace(line)

		if trimmed == "" {
			flushEntry()
			continue
		}

		isObsolete := false
		if strings.HasPrefix(trimmed, "#~") {
			isObsolete = true
			trimmed = strings.TrimSpace(trimmed[2:])
		}

		if !strings.HasPrefix(trimmed, "#|") {
			inPrevMsgID = false
		}

		// Comment lines
		if !isObsolete && strings.HasPrefix(trimmed, "#") {
			e := getOrCreateEntry()
			if strings.HasPrefix(trimmed, "#.") {
				comment := strings.TrimSpace(trimmed[2:])
				e.AddExtractedComment(comment)
			} else if strings.HasPrefix(trimmed, "#:") {
				refs := strings.Fields(strings.TrimSpace(trimmed[2:]))
				for _, r := range refs {
					e.AddReference(r)
				}
			} else if strings.HasPrefix(trimmed, "#,") {
				flags := strings.Split(trimmed[2:], ",")
				for _, f := range flags {
					e.AddFlag(strings.TrimSpace(f))
				}
			} else if strings.HasPrefix(trimmed, "#|") {
				prev := strings.TrimSpace(trimmed[2:])
				if strings.HasPrefix(prev, "msgid_plural") || strings.HasPrefix(prev, "msgctxt") {
					inPrevMsgID = false
				} else if strings.HasPrefix(prev, "msgid") {
					e.PreviousMsgID = unescapeQuotedLiteral(prev)
					inPrevMsgID = true
				} else if inPrevMsgID && strings.HasPrefix(prev, "\"") {
					e.PreviousMsgID += unescapeQuotedLiteral(prev)
				}
				continue
			} else {
				e.Comments = append(e.Comments, strings.TrimSpace(trimmed[1:]))
			}
			continue
		}

		// Directives
		if strings.HasPrefix(trimmed, "msgctxt") {
			e := getOrCreateEntry()
			if isObsolete {
				e.IsObsolete = true
			}
			e.MsgCtxt = unescapeQuotedLiteral(trimmed)
			target = targetMsgCtxt
		} else if strings.HasPrefix(trimmed, "msgid_plural") {
			e := getOrCreateEntry()
			if isObsolete {
				e.IsObsolete = true
			}
			e.MsgIDPlural = unescapeQuotedLiteral(trimmed)
			target = targetMsgIDPlural
		} else if strings.HasPrefix(trimmed, "msgid") {
			e := getOrCreateEntry()
			if isObsolete {
				e.IsObsolete = true
			}
			e.MsgID = unescapeQuotedLiteral(trimmed)
			target = targetMsgID
		} else if strings.HasPrefix(trimmed, "msgstr[") {
			e := getOrCreateEntry()
			if isObsolete {
				e.IsObsolete = true
			}
			idxClose := strings.IndexByte(trimmed, ']')
			if idxClose > 7 {
				idxNum, err := strconv.Atoi(trimmed[7:idxClose])
				if err == nil {
					pluralIndex = idxNum
					if e.MsgStrPlural == nil {
						e.MsgStrPlural = make(map[int]string)
					}
					e.MsgStrPlural[pluralIndex] = unescapeQuotedLiteral(trimmed[idxClose:])
					target = targetMsgStrPlural
				}
			}
		} else if strings.HasPrefix(trimmed, "msgstr") {
			e := getOrCreateEntry()
			if isObsolete {
				e.IsObsolete = true
			}
			e.MsgStr = unescapeQuotedLiteral(trimmed)
			target = targetMsgStr
		} else if strings.HasPrefix(trimmed, "\"") {
			// Continuation line
			e := getOrCreateEntry()
			lit := unescapeQuotedLiteral(trimmed)
			switch target {
			case targetMsgCtxt:
				e.MsgCtxt += lit
			case targetMsgID:
				e.MsgID += lit
			case targetMsgIDPlural:
				e.MsgIDPlural += lit
			case targetMsgStr:
				e.MsgStr += lit
			case targetMsgStrPlural:
				if e.MsgStrPlural == nil {
					e.MsgStrPlural = make(map[int]string)
				}
				e.MsgStrPlural[pluralIndex] += lit
			}
		}
	}

	flushEntry()

	if err := scanner.Err(); err != nil {
		return nil, fmt.Errorf("parsing PO: %w", err)
	}

	return cat, nil
}

// parseHeader parses a Gettext header block from msgstr of msgid "".
func parseHeader(msgstr string) *Header {
	h := &Header{
		Fields:     make(map[string]string),
		FieldOrder: make([]string, 0),
	}

	lines := strings.Split(msgstr, "\n")
	for _, line := range lines {
		line = strings.TrimSpace(line)
		if line == "" {
			continue
		}
		idx := strings.IndexByte(line, ':')
		if idx != -1 {
			k := strings.TrimSpace(line[:idx])
			v := strings.TrimSpace(line[idx+1:])
			h.Set(k, v)
		}
	}

	return h
}

// MergeCatalog merges extracted messages into an existing PO catalog string.
// Preserves existing translations, headers, and flags. locale sets the
// Language header when the catalog is new or has no header.
func MergeCatalog(existingPO string, newTemplate []extractor.Message, locale string) (string, error) {
	var cat *Catalog
	var err error

	if strings.TrimSpace(existingPO) == "" {
		cat = NewCatalog(locale)
	} else {
		cat, err = Parse(existingPO)
		if err != nil {
			return "", fmt.Errorf("parsing existing PO: %w", err)
		}
	}

	if cat.Header == nil {
		cat.Header = NewDefaultHeader(locale)
	} else {
		now := time.Now().UTC().Format("2006-01-02 15:04-0700")
		cat.Header.Set("PO-Revision-Date", now)
	}

	// Group new messages
	type templateEntry struct {
		Context    string
		ID         string
		References []string
		Comments   []string
		IsMF2      bool
	}

	entryMap := make(map[string]*templateEntry)
	orderedKeys := make([]string, 0)

	for _, msg := range newTemplate {
		key := msg.Context + "\x00" + msg.ID
		te, exists := entryMap[key]
		if !exists {
			te = &templateEntry{
				Context:    msg.Context,
				ID:         msg.ID,
				References: make([]string, 0),
				Comments:   make([]string, 0),
			}
			entryMap[key] = te
			orderedKeys = append(orderedKeys, key)
		}

		if msg.SourceFile != "" {
			ref := fmt.Sprintf("%s:%d", msg.SourceFile, msg.Line)
			te.References = append(te.References, ref)
		}
		if msg.Comment != "" {
			te.Comments = append(te.Comments, msg.Comment)
		}
		if len(msg.LatentVars) > 0 || isMF2String(msg.ID) {
			te.IsMF2 = true
		}
	}

	// Build existing map
	existingMap := make(map[string]*Entry)
	for _, e := range cat.Entries {
		existingMap[e.Key()] = e
	}

	mergedEntries := make([]*Entry, 0, len(orderedKeys))
	matchedExisting := make(map[string]bool)

	// Reconcile in order of newTemplate
	for _, key := range orderedKeys {
		te := entryMap[key]
		matchedExisting[key] = true

		if oldEntry, ok := existingMap[key]; ok {
			// Update existing entry
			oldEntry.References = te.References
			for _, c := range te.Comments {
				oldEntry.AddExtractedComment(c)
			}
			if te.IsMF2 {
				oldEntry.AddFlag("mf2-format")
			}
			oldEntry.IsObsolete = false
			mergedEntries = append(mergedEntries, oldEntry)
		} else {
			// Brand new entry
			newE := &Entry{
				MsgCtxt:           te.Context,
				MsgID:             te.ID,
				MsgStr:            "",
				References:        te.References,
				ExtractedComments: te.Comments,
			}
			if te.IsMF2 {
				newE.AddFlag("mf2-format")
			}
			mergedEntries = append(mergedEntries, newE)
		}
	}

	// Any existing entries not present in newTemplate: preserve as obsolete if translated
	for _, oldEntry := range cat.Entries {
		key := oldEntry.Key()
		if !matchedExisting[key] {
			oldEntry.IsObsolete = true
			mergedEntries = append(mergedEntries, oldEntry)
		}
	}

	cat.Entries = mergedEntries
	return cat.Serialize(), nil
}
