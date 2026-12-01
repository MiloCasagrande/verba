// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package checker_test

import (
	"strings"
	"testing"

	"github.com/MiloCasagrande/verba/internal/checker"
	"github.com/MiloCasagrande/verba/internal/extractor"
	"github.com/MiloCasagrande/verba/internal/po"
)

func TestCheckerDetectsMissingVariable(t *testing.T) {
	callSites := []extractor.Message{
		{
			ID:         "welcome_msg",
			LatentVars: []string{"name"},
		},
	}

	entries := []po.Entry{
		{
			MsgID:  "welcome_msg",
			Flags:  []string{"mf2-format"},
			MsgStr: "Welcome back, {$nonexistent}!",
		},
	}

	issues := checker.ValidateContract(callSites, entries)
	if len(issues) == 0 {
		t.Fatalf("expected contract violation for undefined variable, got 0 issues")
	}

	if issues[0].Severity != checker.SeverityError {
		t.Errorf("expected error severity, got %v", issues[0].Severity)
	}

	if !strings.Contains(issues[0].Message, "nonexistent") {
		t.Errorf("expected issue message to mention 'nonexistent', got %q", issues[0].Message)
	}
}

func TestCheckerPassesValidContract(t *testing.T) {
	callSites := []extractor.Message{
		{
			ID:         "items_count",
			LatentVars: []string{"count"},
		},
	}

	entries := []po.Entry{
		{
			MsgID:  "items_count",
			Flags:  []string{"mf2-format"},
			MsgStr: ".match $count\none {{1 item}}\n* {{{$count} items}}",
		},
	}

	issues := checker.ValidateContract(callSites, entries)
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues for valid contract, got %d: %v", len(issues), issues)
	}
}

func TestCheckerWarnsUnusedVariable(t *testing.T) {
	callSites := []extractor.Message{
		{
			ID:         "welcome_user",
			LatentVars: []string{"name", "role"},
		},
	}

	entries := []po.Entry{
		{
			MsgID:  "welcome_user",
			Flags:  []string{"mf2-format"},
			MsgStr: "Welcome back, {$name}!",
		},
	}

	issues := checker.ValidateContract(callSites, entries)
	if len(issues) == 0 {
		t.Fatalf("expected warning for unused variable, got 0 issues")
	}

	found := false
	for _, iss := range issues {
		if iss.Severity == checker.SeverityWarning && strings.Contains(iss.Message, "role") {
			found = true
			break
		}
	}
	if !found {
		t.Errorf("expected warning mentioning 'role', got %v", issues)
	}
}

func TestCheckerMultipleVariablesAndContexts(t *testing.T) {
	callSites := []extractor.Message{
		{
			ID:         "nav_link",
			Context:    "sidebar",
			LatentVars: []string{"dest"},
		},
		{
			ID:         "nav_link",
			Context:    "header",
			LatentVars: []string{"dest", "shortcut"},
		},
	}

	entries := []po.Entry{
		{
			MsgCtxt: "sidebar",
			MsgID:   "nav_link",
			Flags:   []string{"mf2-format"},
			MsgStr:  "Go to {$dest}",
		},
		{
			MsgCtxt: "header",
			MsgID:   "nav_link",
			Flags:   []string{"mf2-format"},
			MsgStr:  "Go to {$dest} ({$shortcut})",
		},
	}

	issues := checker.ValidateContract(callSites, entries)
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues for valid contextual contracts, got %d: %v", len(issues), issues)
	}
}

func TestCheckerIgnoresObsoleteAndEmptyEntries(t *testing.T) {
	callSites := []extractor.Message{
		{
			ID:         "untranslated_msg",
			LatentVars: []string{"user"},
		},
	}

	entries := []po.Entry{
		{
			MsgID:      "", // Header entry
			MsgStr:     "Language: fr\n",
			IsObsolete: false,
		},
		{
			MsgID:      "obsolete_msg",
			MsgStr:     "Obs {$invalid_var}",
			IsObsolete: true,
		},
		{
			MsgID:      "untranslated_msg",
			MsgStr:     "", // Empty / untranslated: should not warn about unused vars
			IsObsolete: false,
		},
	}

	issues := checker.ValidateContract(callSites, entries)
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues for header, obsolete, and untranslated entries, got %d: %v", len(issues), issues)
	}
}

func TestCheckerExtractsInlineVariablesFromMessageID(t *testing.T) {
	callSites := []extractor.Message{
		{
			ID: "Hello, {$name}! You have {$count} messages.",
		},
	}

	entries := []po.Entry{
		{
			MsgID:  "Hello, {$name}! You have {$count} messages.",
			Flags:  []string{"mf2-format"},
			MsgStr: "Bonjour, {$name}! Vous avez {$count} messages.",
		},
	}

	issues := checker.ValidateContract(callSites, entries)
	if len(issues) != 0 {
		t.Fatalf("expected 0 issues for matching inline parameters, got %d: %v", len(issues), issues)
	}
}
