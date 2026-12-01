// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package po_test

import (
	"strings"
	"testing"

	"github.com/MiloCasagrande/verba/internal/extractor"
	"github.com/MiloCasagrande/verba/internal/po"
)

func TestSerializePOTModeB(t *testing.T) {
	messages := []extractor.Message{
		{
			ID:         "items_count",
			Context:    "cart",
			SourceFile: "app.go",
			Line:       42,
			Comment:    "Cart item count",
			LatentVars: []string{"count"},
		},
	}

	potContent, err := po.GeneratePOT(messages, "en")
	if err != nil {
		t.Fatalf("GeneratePOT failed: %v", err)
	}

	// Invariant checks from ADR-001
	if !strings.Contains(potContent, "msgctxt \"cart\"") {
		t.Errorf("missing msgctxt in output: %s", potContent)
	}
	if !strings.Contains(potContent, "#, mf2-format") {
		t.Errorf("missing #, mf2-format flag in output: %s", potContent)
	}
	if strings.Contains(potContent, "msgstr[0]") {
		t.Errorf("violates invariant: msgstr[0] emitted without msgid_plural: %s", potContent)
	}
	if !strings.Contains(potContent, "#. Cart item count") {
		t.Errorf("missing translator comment: %s", potContent)
	}
}

func TestMergeCatalogPreservesTranslations(t *testing.T) {
	existingPO := `
msgid ""
msgstr "Content-Type: text/plain; charset=UTF-8\n"

msgid "Hello, world!"
msgstr "Ciao, mondo!"
`
	newTemplate := []extractor.Message{
		{ID: "Hello, world!", SourceFile: "main.go", Line: 10},
		{ID: "New message", SourceFile: "main.go", Line: 15},
	}

	merged, err := po.MergeCatalog(existingPO, newTemplate, "en")
	if err != nil {
		t.Fatalf("MergeCatalog failed: %v", err)
	}

	if !strings.Contains(merged, "msgstr \"Ciao, mondo!\"") {
		t.Errorf("translation was lost during merge: %s", merged)
	}
	if !strings.Contains(merged, "msgid \"New message\"") {
		t.Errorf("new string was not added during merge: %s", merged)
	}
}

func TestMergeCatalogContextDisambiguation(t *testing.T) {
	existingPO := `msgid ""
msgstr "Content-Type: text/plain; charset=UTF-8\n"

msgctxt "menu"
msgid "Open"
msgstr "Apri"

msgctxt "status"
msgid "Open"
msgstr "Aperto"
`
	newTemplate := []extractor.Message{
		{ID: "Open", Context: "menu", SourceFile: "menu.go", Line: 5},
		{ID: "Open", Context: "status", SourceFile: "status.go", Line: 8},
		{ID: "Open", Context: "door", SourceFile: "door.go", Line: 12},
	}

	merged, err := po.MergeCatalog(existingPO, newTemplate, "en")
	if err != nil {
		t.Fatalf("MergeCatalog failed: %v", err)
	}

	if !strings.Contains(merged, "msgstr \"Apri\"") {
		t.Errorf("menu translation lost: %s", merged)
	}
	if !strings.Contains(merged, "msgstr \"Aperto\"") {
		t.Errorf("status translation lost: %s", merged)
	}
	if !strings.Contains(merged, "msgctxt \"door\"") {
		t.Errorf("new door context not added: %s", merged)
	}
}

func TestNeverEmitMsgstrZeroWithoutPlural(t *testing.T) {
	entries := []*po.Entry{
		{
			MsgID:  "singular only",
			MsgStr: "solo singolare",
		},
		{
			MsgID:       "one item",
			MsgIDPlural: "%d items",
			MsgStrPlural: map[int]string{
				0: "un elemento",
				1: "%d elementi",
			},
		},
	}

	cat := &po.Catalog{
		Entries: entries,
	}

	serialized := cat.Serialize()
	if strings.Contains(serialized, "msgid \"singular only\"\nmsgstr[0]") {
		t.Errorf("invariant violated: msgstr[0] emitted for singular only entry: %s", serialized)
	}
	if !strings.Contains(serialized, "msgid \"one item\"\nmsgid_plural \"%d items\"\nmsgstr[0] \"un elemento\"\nmsgstr[1] \"%d elementi\"") {
		t.Errorf("missing standard Mode A plural forms: %s", serialized)
	}
}

func TestDeduplicationAndMultipleReferences(t *testing.T) {
	messages := []extractor.Message{
		{
			ID:         "Shared message",
			SourceFile: "pkg/a.go",
			Line:       10,
			Comment:    "Greeting in A",
		},
		{
			ID:         "Shared message",
			SourceFile: "pkg/b.go",
			Line:       25,
			Comment:    "Greeting in B",
		},
	}

	pot, err := po.GeneratePOT(messages, "en")
	if err != nil {
		t.Fatalf("GeneratePOT failed: %v", err)
	}

	// Should contain both references
	if !strings.Contains(pot, "#: pkg/a.go:10 pkg/b.go:25") {
		t.Errorf("expected joined references, got: %s", pot)
	}
	// Should contain comments
	if !strings.Contains(pot, "#. Greeting in A") || !strings.Contains(pot, "#. Greeting in B") {
		t.Errorf("missing extracted comments: %s", pot)
	}
}

func TestMergeCatalogMarksObsolete(t *testing.T) {
	existingPO := `msgid ""
msgstr "Content-Type: text/plain; charset=UTF-8\n"

msgid "Old message"
msgstr "Vecchio messaggio"
`
	newTemplate := []extractor.Message{
		{ID: "Brand new", SourceFile: "main.go", Line: 1},
	}

	merged, err := po.MergeCatalog(existingPO, newTemplate, "en")
	if err != nil {
		t.Fatalf("MergeCatalog failed: %v", err)
	}

	if !strings.Contains(merged, "#~ msgid \"Old message\"") {
		t.Errorf("removed message should be marked obsolete (#~): %s", merged)
	}
	if !strings.Contains(merged, "#~ msgstr \"Vecchio messaggio\"") {
		t.Errorf("obsolete translation should be preserved: %s", merged)
	}
	if !strings.Contains(merged, "msgid \"Brand new\"") {
		t.Errorf("new message missing: %s", merged)
	}
}

func TestParseMultilineAndEscapes(t *testing.T) {
	poData := `msgid ""
msgstr ""
"Project-Id-Version: Verba 1.0\n"
"Content-Type: text/plain; charset=UTF-8\n"

#. Translator note
#: main.go:42
#, fuzzy, mf2-format
msgctxt "editor"
msgid "Line 1\nLine 2 with \"quotes\" and \\slash"
msgstr "Riga 1\nRiga 2 con \"virgolette\" e \\barra"
`
	cat, err := po.Parse(poData)
	if err != nil {
		t.Fatalf("Parse failed: %v", err)
	}

	if cat.Header.Get("Project-Id-Version") != "Verba 1.0" {
		t.Errorf("unexpected header: %v", cat.Header.Fields)
	}

	if len(cat.Entries) != 1 {
		t.Fatalf("expected 1 entry, got %d", len(cat.Entries))
	}

	e := cat.Entries[0]
	if e.MsgCtxt != "editor" {
		t.Errorf("context mismatch: %q", e.MsgCtxt)
	}
	if e.MsgID != "Line 1\nLine 2 with \"quotes\" and \\slash" {
		t.Errorf("msgid mismatch: %q", e.MsgID)
	}
	if e.MsgStr != "Riga 1\nRiga 2 con \"virgolette\" e \\barra" {
		t.Errorf("msgstr mismatch: %q", e.MsgStr)
	}
	if !e.HasFlag("mf2-format") || !e.HasFlag("fuzzy") {
		t.Errorf("flags mismatch: %v", e.Flags)
	}
	if len(e.ExtractedComments) != 1 || e.ExtractedComments[0] != "Translator note" {
		t.Errorf("comments mismatch: %v", e.ExtractedComments)
	}

	// Reserializing should preserve content accurately
	reserialized := cat.Serialize()
	if !strings.Contains(reserialized, `#, fuzzy, mf2-format`) {
		t.Errorf("reserialized flags missing: %s", reserialized)
	}
	if !strings.Contains(reserialized, `msgctxt "editor"`) {
		t.Errorf("reserialized context missing: %s", reserialized)
	}
	if strings.Contains(reserialized, "msgstr[0]") {
		t.Errorf("invariant violated: msgstr[0] emitted: %s", reserialized)
	}
}

func TestPreviousMsgIDRoundTrip(t *testing.T) {
	input := `msgid ""
msgstr ""
"Language: it\n"

#, fuzzy
#| msgid "Helo"
msgid "Hello"
msgstr "Ciao"

#, fuzzy
#| msgid ""
#| "first line\n"
#| "second line"
msgid "Two lines"
msgstr "Due righe"
`
	cat, err := po.Parse(input)
	if err != nil {
		t.Fatal(err)
	}
	if got := cat.Entries[0].PreviousMsgID; got != "Helo" {
		t.Errorf("PreviousMsgID = %q, want %q", got, "Helo")
	}
	if got := cat.Entries[1].PreviousMsgID; got != "first line\nsecond line" {
		t.Errorf("multi-line PreviousMsgID = %q", got)
	}

	// Serializing and parsing again must not change anything.
	again, err := po.Parse(cat.Serialize())
	if err != nil {
		t.Fatal(err)
	}
	for i := range cat.Entries {
		if again.Entries[i].PreviousMsgID != cat.Entries[i].PreviousMsgID || again.Entries[i].MsgStr != cat.Entries[i].MsgStr {
			t.Errorf("entry %d changed after round trip: %+v", i, again.Entries[i])
		}
	}
}
