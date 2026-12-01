// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: MPL-2.0

package main

import (
	"encoding/json"
	"fmt"
	"os"

	verba "github.com/MiloCasagrande/verba/runtime/go"
)

type TestCase struct {
	ID      string         `json:"id"`
	Context string         `json:"context"`
	Args    map[string]any `json:"args"`
}

func main() {
	if len(os.Args) < 3 {
		fmt.Fprintf(os.Stderr, "Usage: testrunner <smo_file> <cases_json>\n")
		os.Exit(1)
	}

	smoPath := os.Args[1]
	casesArg := os.Args[2]

	var casesData []byte
	if fileData, err := os.ReadFile(casesArg); err == nil {
		casesData = fileData
	} else {
		casesData = []byte(casesArg)
	}

	var cases []TestCase
	if err := json.Unmarshal(casesData, &cases); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to unmarshal test cases: %v\n", err)
		os.Exit(1)
	}

	cat, err := verba.LoadFile(smoPath)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load catalog %s: %v\n", smoPath, err)
		os.Exit(1)
	}

	results := make([]string, len(cases))
	for i, c := range cases {
		var opts []any
		if c.Context != "" {
			opts = append(opts, verba.Context(c.Context))
		}
		if len(c.Args) > 0 {
			opts = append(opts, verba.Args(c.Args))
		}
		results[i] = cat.T(c.ID, opts...)
	}

	out, err := json.Marshal(results)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to marshal results: %v\n", err)
		os.Exit(1)
	}

	fmt.Println(string(out))
}
