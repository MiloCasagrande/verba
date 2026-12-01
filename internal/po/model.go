// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package po

import (
	"fmt"
	"strings"
	"time"
)

// Entry represents a single Gettext PO message entry.
type Entry struct {
	Comments          []string       // General translator/code comments (# ...)
	ExtractedComments []string       // Extracted translator comments (#. ...)
	References        []string       // Source code references (#: file:line)
	Flags             []string       // Format flags (#,, e.g. "fuzzy", "mf2-format")
	PreviousMsgID     string         // Previous msgid for fuzzy (#| msgid ...)
	MsgCtxt           string         // Disambiguating context (msgctxt "...")
	MsgID             string         // Original message identifier (msgid "...")
	MsgIDPlural       string         // Plural identifier for Mode A (msgid_plural "...")
	MsgStr            string         // Translated singular/Mode B string (msgstr "...")
	MsgStrPlural      map[int]string // Mode A translated plural forms (msgstr[N] "...")
	IsObsolete        bool           // Obsolete message marker (#~ ...)
}

// Key returns the composite unique identifier for an entry: msgctxt + "\x00" + msgid.
func (e *Entry) Key() string {
	return e.MsgCtxt + "\x00" + e.MsgID
}

// HasFlag checks if the entry has a specific flag.
func (e *Entry) HasFlag(flag string) bool {
	for _, f := range e.Flags {
		if strings.TrimSpace(f) == flag {
			return true
		}
	}
	return false
}

// AddFlag adds a flag if not already present.
func (e *Entry) AddFlag(flag string) {
	if !e.HasFlag(flag) {
		e.Flags = append(e.Flags, flag)
	}
}

// AddReference adds a source reference if not already present.
func (e *Entry) AddReference(ref string) {
	for _, r := range e.References {
		if r == ref {
			return
		}
	}
	e.References = append(e.References, ref)
}

// AddExtractedComment adds an extracted comment if not already present.
func (e *Entry) AddExtractedComment(c string) {
	c = strings.TrimSpace(c)
	if c == "" {
		return
	}
	for _, existing := range e.ExtractedComments {
		if existing == c {
			return
		}
	}
	e.ExtractedComments = append(e.ExtractedComments, c)
}

// Header represents the metadata header of a PO/POT file.
type Header struct {
	Fields     map[string]string
	FieldOrder []string
}

// NewDefaultHeader creates a standard PO/POT header.
func NewDefaultHeader(locale string) *Header {
	now := time.Now().UTC().Format("2006-01-02 15:04-0700")
	h := &Header{
		Fields: make(map[string]string),
	}

	order := []string{
		"Project-Id-Version",
		"Report-Msgid-Bugs-To",
		"POT-Creation-Date",
		"PO-Revision-Date",
		"Last-Translator",
		"Language-Team",
		"Language",
		"MIME-Version",
		"Content-Type",
		"Content-Transfer-Encoding",
	}

	h.FieldOrder = order
	h.Fields["Project-Id-Version"] = "Verba 1.0"
	h.Fields["Report-Msgid-Bugs-To"] = ""
	h.Fields["POT-Creation-Date"] = now
	h.Fields["PO-Revision-Date"] = now
	h.Fields["Last-Translator"] = ""
	h.Fields["Language-Team"] = ""
	h.Fields["Language"] = locale
	h.Fields["MIME-Version"] = "1.0"
	h.Fields["Content-Type"] = "text/plain; charset=UTF-8"
	h.Fields["Content-Transfer-Encoding"] = "8bit"

	return h
}

// Get returns the value of a header field.
func (h *Header) Get(key string) string {
	if h.Fields == nil {
		return ""
	}
	return h.Fields[key]
}

// Set sets a header field, recording order if new.
func (h *Header) Set(key, value string) {
	if h.Fields == nil {
		h.Fields = make(map[string]string)
	}
	if _, exists := h.Fields[key]; !exists {
		h.FieldOrder = append(h.FieldOrder, key)
	}
	h.Fields[key] = value
}

// String formats the header fields into a standard PO header string.
func (h *Header) String() string {
	var sb strings.Builder
	for _, key := range h.FieldOrder {
		sb.WriteString(fmt.Sprintf("%s: %s\\n\n", key, h.Fields[key]))
	}
	return sb.String()
}

// Catalog represents a complete PO/POT file catalog.
type Catalog struct {
	Header  *Header
	Entries []*Entry
}

// NewCatalog returns a new empty catalog.
func NewCatalog(locale string) *Catalog {
	return &Catalog{
		Header:  NewDefaultHeader(locale),
		Entries: make([]*Entry, 0),
	}
}

// FindEntry looks up an entry by context and msgid.
func (c *Catalog) FindEntry(msgctxt, msgid string) *Entry {
	key := msgctxt + "\x00" + msgid
	for _, e := range c.Entries {
		if e.Key() == key {
			return e
		}
	}
	return nil
}

// AddEntry appends an entry to the catalog.
func (c *Catalog) AddEntry(e *Entry) {
	c.Entries = append(c.Entries, e)
}
