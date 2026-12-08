// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestSubcommandsRegistered(t *testing.T) {
	commands := []string{"extract", "init", "merge", "check", "compile"}
	for _, name := range commands {
		cmd, _, err := rootCmd.Find([]string{name})
		if err != nil || cmd == nil || cmd.Name() != name {
			t.Errorf("expected subcommand %q to be registered", name)
		}
	}
}

func TestExtractCommand(t *testing.T) {
	tempDir := t.TempDir()
	// create a dummy config and Go file
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "app.go"), []byte(`package app
func Run() {
	//. Greeting message
	msg := t("Hello CLI")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"extract"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("rootCmd.Execute extract failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "verba: extracted 1 messages across 1 files") {
		t.Errorf("unexpected output: %q", output)
	}

	potPath := filepath.Join(tempDir, "locales", "messages.pot")
	if _, err := os.Stat(potPath); os.IsNotExist(err) {
		t.Errorf("expected master POT file to be created at %s", potPath)
	}
}

// A re-extract with unchanged messages must not touch the POT, even when
// its header dates are older: otherwise the CI template-sync check fails.
func TestExtractKeepsUnchangedPOT(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "app.go"), []byte(`package app
func Run() {
	msg := t("Hello CLI")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetOut(&bytes.Buffer{})
	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("first extract failed: %v", err)
	}

	potPath := filepath.Join(tempDir, "locales", "messages.pot")
	data, err := os.ReadFile(potPath)
	if err != nil {
		t.Fatal(err)
	}

	var lines []string
	for _, line := range strings.Split(string(data), "\n") {
		if strings.HasPrefix(line, `"POT-Creation-Date:`) || strings.HasPrefix(line, `"PO-Revision-Date:`) {
			line = line[:strings.Index(line, ":")+1] + ` 2000-01-01 00:00+0000\n"`
		}
		lines = append(lines, line)
	}
	committed := strings.Join(lines, "\n")
	if err := os.WriteFile(potPath, []byte(committed), 0644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("second extract failed: %v", err)
	}

	got, err := os.ReadFile(potPath)
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != committed {
		t.Errorf("POT rewritten with no message changes:\n%s", got)
	}
}

func TestInitCommand(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(`package main
func main() {
	_ = t("Welcome!")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"init", "fr"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("init command failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "verba: initialized locale fr") {
		t.Errorf("unexpected output: %q", output)
	}

	poPath := filepath.Join(tempDir, "locales", "fr.po")
	data, err := os.ReadFile(poPath)
	if err != nil {
		t.Fatalf("reading initialized PO file: %v", err)
	}

	poContent := string(data)
	if !strings.Contains(poContent, "Language: fr") {
		t.Errorf("expected Language: fr in PO header, got: %s", poContent)
	}
	if !strings.Contains(poContent, "msgid \"Welcome!\"") {
		t.Errorf("expected msgid in PO file, got: %s", poContent)
	}
}

func TestMergeCommand(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(`package main
func main() {
	_ = t("Hello")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	// First init "it"
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"init", "it"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// Manually add a translation to it.po
	poPath := filepath.Join(tempDir, "locales", "it.po")
	poData, err := os.ReadFile(poPath)
	if err != nil {
		t.Fatal(err)
	}
	updatedPO := strings.Replace(string(poData), "msgid \"Hello\"\nmsgstr \"\"", "msgid \"Hello\"\nmsgstr \"Ciao\"", 1)
	if err := os.WriteFile(poPath, []byte(updatedPO), 0644); err != nil {
		t.Fatal(err)
	}

	// Now add a new message to the code
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(`package main
func main() {
	_ = t("Hello")
	_ = t("Goodbye")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	// Run merge
	buf.Reset()
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"merge"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	// Check it.po
	mergedData, err := os.ReadFile(poPath)
	if err != nil {
		t.Fatal(err)
	}
	mergedContent := string(mergedData)

	if !strings.Contains(mergedContent, "msgstr \"Ciao\"") {
		t.Errorf("existing translation was overwritten during merge: %s", mergedContent)
	}
	if !strings.Contains(mergedContent, "msgid \"Goodbye\"") {
		t.Errorf("new message not added during merge: %s", mergedContent)
	}
}

func TestMergeCommandNewLocale(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "main.go"), []byte(`package main
func main() {
	_ = t("Hello")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"merge", "it"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("merge failed: %v", err)
	}

	poData, err := os.ReadFile(filepath.Join(tempDir, "locales", "it.po"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(poData), "\"Language: it\\n\"") {
		t.Errorf("new locale PO has wrong Language header:\n%s", poData)
	}
}

func TestInvalidConfigIsReported(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": [`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	for _, sub := range []string{"extract", "init", "merge", "check", "compile"} {
		args := []string{sub}
		if sub == "init" {
			args = append(args, "it")
		}
		var buf bytes.Buffer
		rootCmd.SetOut(&buf)
		rootCmd.SetArgs(args)
		err := rootCmd.Execute()
		if err == nil || !strings.Contains(err.Error(), "verba.config.json") {
			t.Errorf("%s with invalid config: err = %v, want a config parse error", sub, err)
		}
	}
}

func TestCompileCommand(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(`package main
func main() {
	_ = t("Hello")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	// Initialize en_US
	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"init", "en_US"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}

	// Run compile
	buf.Reset()
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"compile"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("compile failed: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "verba: compiled 1 locale(s)") {
		t.Errorf("unexpected output: %q", output)
	}

	smoPath := filepath.Join(tempDir, "locales", "en_US.smo")
	if _, err := os.Stat(smoPath); os.IsNotExist(err) {
		t.Fatalf("expected compiled binary at %s", smoPath)
	}
}

func TestCheckCommand(t *testing.T) {
	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(`package main
func main() {
	//. verba:vars: count
	_ = t("items_count")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	localesDir := filepath.Join(tempDir, "locales")
	if err := os.MkdirAll(localesDir, 0755); err != nil {
		t.Fatal(err)
	}

	// Valid PO file
	validPO := `msgid ""
msgstr ""
"Language: it\n"
"Content-Type: text/plain; charset=UTF-8\n"

#, mf2-format
msgid "items_count"
msgstr ".match $count\none {{1 elemento}}\n* {{{$count} elementi}}"
`
	poPath := filepath.Join(localesDir, "it.po")
	if err := os.WriteFile(poPath, []byte(validPO), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)

	if err := os.Chdir(tempDir); err != nil {
		t.Fatal(err)
	}

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"check"})

	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("expected check command to succeed, got: %v", err)
	}

	output := buf.String()
	if !strings.Contains(output, "verba: contract check passed") {
		t.Errorf("expected clean pass output, got: %q", output)
	}

	// Invalid PO file referencing undefined variable
	buf.Reset()
	invalidPO := `msgid ""
msgstr ""
"Language: it\n"
"Content-Type: text/plain; charset=UTF-8\n"

#, mf2-format
msgid "items_count"
msgstr "Hai {$undefined_variable} elementi"
`
	if err := os.WriteFile(poPath, []byte(invalidPO), 0644); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"check"})
	err = rootCmd.Execute()
	if err == nil {
		t.Fatalf("expected check command to fail on undefined variable")
	}

	failOutput := buf.String()
	if !strings.Contains(failOutput, "undefined variable") {
		t.Errorf("expected output to report undefined variable, got: %q", failOutput)
	}
}
