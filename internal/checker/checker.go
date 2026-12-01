// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package checker

import (
	"fmt"
	"regexp"
	"sort"
	"strconv"
	"strings"

	"github.com/MiloCasagrande/verba/internal/extractor"
	"github.com/MiloCasagrande/verba/internal/po"
)

// Severity represents the severity level of a contract issue.
type Severity string

const (
	// SeverityError indicates a breaking contract violation (e.g. undefined variable reference).
	SeverityError Severity = "ERROR"
	// SeverityWarning indicates a potential problem (e.g. declared variable unused in translation).
	SeverityWarning Severity = "WARNING"
)

// Issue describes a static contract violation between source call-sites and translation entries.
type Issue struct {
	File     string   `json:"file,omitempty"`
	Line     int      `json:"line,omitempty"`
	MsgCtxt  string   `json:"msgctxt,omitempty"`
	MsgID    string   `json:"msgid"`
	Variable string   `json:"variable,omitempty"`
	Message  string   `json:"message"`
	Severity Severity `json:"severity"`
}

var (
	// varRegex captures $var in MF2 statements like $count, {$name}, {$count :number}, etc.
	varRegex = regexp.MustCompile(`\$([a-zA-Z_][a-zA-Z0-9_]*)`)
	// inlineBraceRegex captures variables inside single braces in call-site message IDs.
	inlineBraceRegex = regexp.MustCompile(`\{[ \t]*\$?([a-zA-Z_][a-zA-Z0-9_]*)[^}]*\}`)
)

type callSiteData struct {
	file         string
	line         int
	declaredVars map[string]struct{}
}

// ExtractVariables extracts all MF2 variable references ($var) from the given text.
func ExtractVariables(text string) []string {
	matches := varRegex.FindAllStringSubmatch(text, -1)
	if len(matches) == 0 {
		return nil
	}
	seen := make(map[string]struct{}, len(matches))
	var vars []string
	for _, m := range matches {
		if len(m) > 1 && m[1] != "" {
			name := m[1]
			if _, exists := seen[name]; !exists {
				seen[name] = struct{}{}
				vars = append(vars, name)
			}
		}
	}
	sort.Strings(vars)
	return vars
}

// extractDeclaredVariables returns all variables declared for a call-site message.
func extractDeclaredVariables(msg extractor.Message) map[string]struct{} {
	declared := make(map[string]struct{})

	// Latent variables from comments or options
	for _, v := range msg.LatentVars {
		clean := strings.TrimPrefix(strings.TrimSpace(v), "$")
		if clean != "" {
			declared[clean] = struct{}{}
		}
	}

	// Variables inside the message ID itself
	for _, m := range varRegex.FindAllStringSubmatch(msg.ID, -1) {
		if len(m) > 1 && m[1] != "" {
			declared[m[1]] = struct{}{}
		}
	}
	for _, m := range inlineBraceRegex.FindAllStringSubmatch(msg.ID, -1) {
		if len(m) > 1 && m[1] != "" {
			declared[m[1]] = struct{}{}
		}
	}

	return declared
}

func makeKey(ctxt, id string) string {
	return ctxt + "\x00" + id
}

func parseReference(ref string) (string, int) {
	idx := strings.LastIndex(ref, ":")
	if idx == -1 {
		return ref, 0
	}
	file := ref[:idx]
	line, err := strconv.Atoi(ref[idx+1:])
	if err != nil {
		return ref, 0
	}
	return file, line
}

// ValidateContract validates that all variable references in PO entries match source call-sites.
func ValidateContract(callSites []extractor.Message, entries []po.Entry) []Issue {
	// Index call-sites by composite key
	csIndex := make(map[string]*callSiteData)
	for _, cs := range callSites {
		key := makeKey(cs.Context, cs.ID)
		vars := extractDeclaredVariables(cs)
		if existing, ok := csIndex[key]; ok {
			for v := range vars {
				existing.declaredVars[v] = struct{}{}
			}
			if existing.file == "" && cs.SourceFile != "" {
				existing.file = cs.SourceFile
				existing.line = cs.Line
			}
		} else {
			csIndex[key] = &callSiteData{
				file:         cs.SourceFile,
				line:         cs.Line,
				declaredVars: vars,
			}
		}
	}

	var issues []Issue

	for _, entry := range entries {
		// Skip header and obsolete messages
		if entry.IsObsolete || entry.MsgID == "" {
			continue
		}

		key := entry.Key()
		cs, hasCallSite := csIndex[key]

		// Resolve file and line
		file := ""
		line := 0
		if hasCallSite && cs.file != "" {
			file = cs.file
			line = cs.line
		} else if len(entry.References) > 0 {
			file, line = parseReference(entry.References[0])
		}

		// Extract all variable references from translated strings
		var allTexts []string
		if entry.MsgStr != "" {
			allTexts = append(allTexts, entry.MsgStr)
		}
		for _, pStr := range entry.MsgStrPlural {
			if pStr != "" {
				allTexts = append(allTexts, pStr)
			}
		}

		refSet := make(map[string]struct{})
		for _, text := range allTexts {
			for _, v := range ExtractVariables(text) {
				refSet[v] = struct{}{}
			}
		}

		var referencedVars []string
		for v := range refSet {
			referencedVars = append(referencedVars, v)
		}
		sort.Strings(referencedVars)

		declaredVars := make(map[string]struct{})
		if hasCallSite {
			for v := range cs.declaredVars {
				declaredVars[v] = struct{}{}
			}
		}

		// Check for undefined variables (references in PO not present in call-site)
		for _, refVar := range referencedVars {
			if _, exists := declaredVars[refVar]; !exists {
				issues = append(issues, Issue{
					File:     file,
					Line:     line,
					MsgCtxt:  entry.MsgCtxt,
					MsgID:    entry.MsgID,
					Variable: refVar,
					Message: fmt.Sprintf(
						"undefined variable %q referenced in translation for message %q (not declared at call-site)",
						"$"+refVar,
						entry.MsgID,
					),
					Severity: SeverityError,
				})
			}
		}

		// Check for unused variables (declared at call-site but not referenced in translation)
		// Only warn if the translation has actually been provided
		isTranslated := len(allTexts) > 0
		if hasCallSite && isTranslated {
			var sortedDeclared []string
			for v := range declaredVars {
				sortedDeclared = append(sortedDeclared, v)
			}
			sort.Strings(sortedDeclared)

			for _, declVar := range sortedDeclared {
				if _, exists := refSet[declVar]; !exists {
					issues = append(issues, Issue{
						File:     file,
						Line:     line,
						MsgCtxt:  entry.MsgCtxt,
						MsgID:    entry.MsgID,
						Variable: declVar,
						Message: fmt.Sprintf(
							"variable %q declared at call-site but unused in translation for message %q",
							"$"+declVar,
							entry.MsgID,
						),
						Severity: SeverityWarning,
					})
				}
			}
		}
	}

	// Sort issues deterministically: File -> Line -> MsgID -> Severity (Errors first) -> Variable
	sort.SliceStable(issues, func(i, j int) bool {
		if issues[i].File != issues[j].File {
			return issues[i].File < issues[j].File
		}
		if issues[i].Line != issues[j].Line {
			return issues[i].Line < issues[j].Line
		}
		if issues[i].MsgID != issues[j].MsgID {
			return issues[i].MsgID < issues[j].MsgID
		}
		if issues[i].Severity != issues[j].Severity {
			// SeverityError ("ERROR") < SeverityWarning ("WARNING")
			return issues[i].Severity < issues[j].Severity
		}
		return issues[i].Variable < issues[j].Variable
	})

	return issues
}

// ValidateCatalog runs ValidateContract for a parsed PO Catalog and optionally associates the PO file path.
func ValidateCatalog(callSites []extractor.Message, cat *po.Catalog, poPath string) []Issue {
	if cat == nil {
		return nil
	}
	entries := make([]po.Entry, 0, len(cat.Entries))
	for _, e := range cat.Entries {
		if e != nil {
			entries = append(entries, *e)
		}
	}
	issues := ValidateContract(callSites, entries)
	if poPath != "" {
		for i := range issues {
			if issues[i].File == "" {
				issues[i].File = poPath
			}
		}
	}
	return issues
}
