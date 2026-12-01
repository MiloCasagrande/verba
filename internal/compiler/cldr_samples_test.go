// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package compiler_test

import (
	"encoding/json"
	"os"
	"strings"
	"testing"

	"github.com/MiloCasagrande/verba/internal/cldr"
	verba "github.com/MiloCasagrande/verba/runtime/go"
)

// TestCLDRSamplesMatchEvaluators checks every CLDR locale: each @integer and
// @decimal sample listed for a category must evaluate to that category, both
// in the compiler's reference evaluator and in the runtime bytecode evaluator.
func TestCLDRSamplesMatchEvaluators(t *testing.T) {
	raw, err := os.ReadFile("../cldr/data/plurals.json")
	if err != nil {
		t.Fatal(err)
	}
	var doc struct {
		Supplemental struct {
			Cardinal map[string]map[string]string `json:"plurals-type-cardinal"`
		} `json:"supplemental"`
	}
	if err := json.Unmarshal(raw, &doc); err != nil {
		t.Fatal(err)
	}

	checked := 0
	for locale, rules := range doc.Supplemental.Cardinal {
		parsed, err := cldr.RulesForLocale(locale)
		if err != nil {
			t.Errorf("%s: %v", locale, err)
			continue
		}
		bytecode := cldr.Encode(parsed)

		for key, rule := range rules {
			catName := strings.TrimPrefix(key, "pluralRule-count-")
			want := cldr.CategoryNames[catName]
			for _, sample := range samples(rule) {
				ops, ok := cldr.OperandsFromString(sample)
				if !ok {
					t.Fatalf("%s: bad sample %q", locale, sample)
				}
				if got := cldr.Category(parsed, ops); got != want {
					t.Errorf("%s %s: reference evaluator gives %d, want %s", locale, sample, got, catName)
				}
				if got := verba.EvaluateCategory(bytecode, sample); got != want {
					t.Errorf("%s %s: runtime evaluator gives %d, want %s", locale, sample, got, catName)
				}
				checked++
			}
		}
	}
	if checked < 1000 {
		t.Errorf("only %d samples checked", checked)
	}
}

// samples extracts the plain numbers after @integer and @decimal, using both
// ends of "a~b" ranges and skipping compact forms such as 1c6.
func samples(rule string) []string {
	_, list, ok := strings.Cut(rule, "@")
	if !ok {
		return nil
	}
	var out []string
	for _, field := range strings.FieldsFunc(list, func(r rune) bool { return r == ',' || r == ' ' || r == '~' }) {
		if field == "integer" || field == "decimal" || field == "…" || field == "@decimal" || strings.ContainsAny(field, "ce") {
			continue
		}
		out = append(out, strings.TrimPrefix(field, "@"))
	}
	return out
}
