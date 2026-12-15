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

func clearRootFlags() {
	for _, name := range []string{"config", "locales-dir", "source-locale"} {
		if f := rootCmd.PersistentFlags().Lookup(name); f != nil {
			_ = f.Value.Set("")
			f.Changed = false
		}
	}
	rootCmd.SetArgs(nil)
	rootCmd.SetOut(nil)
	rootCmd.SetErr(nil)
}

func resetRootFlags(t *testing.T) {
	t.Helper()
	t.Setenv("VERBA_LOCALES_DIR", "")
	t.Setenv("VERBA_SOURCE_LOCALE", "")
	clearRootFlags()
	t.Cleanup(clearRootFlags)
}

func TestRejectPathTraversalLocale(t *testing.T) {
	resetRootFlags(t)

	parentDir := t.TempDir()
	projDir := filepath.Join(parentDir, "project")
	if err := os.MkdirAll(filepath.Join(projDir, "locales"), 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hi\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}

	badLocales := []string{"../evil", "a/b", `a\b`}
	for _, loc := range badLocales {
		for _, sub := range []string{"init", "merge", "compile"} {
			var buf bytes.Buffer
			rootCmd.SetOut(&buf)
			rootCmd.SetErr(&buf)
			rootCmd.SetArgs([]string{sub, loc})
			err := rootCmd.Execute()
			if err == nil {
				t.Errorf("%s %q unexpectedly succeeded", sub, loc)
			} else if !strings.Contains(err.Error(), "invalid locale identifier") {
				t.Errorf("%s %q: expected locale validation error, got: %v", sub, loc, err)
			}
		}
	}

	for _, escaped := range []string{
		filepath.Join(parentDir, "evil.po"),
		filepath.Join(projDir, "evil.po"),
	} {
		if _, err := os.Stat(escaped); !os.IsNotExist(err) {
			t.Fatalf("path traversal created file outside locales dir: %s", escaped)
		}
	}

	// Reject escaping localesDir in config across all 5 subcommands.
	for _, badDir := range []string{"../../evil", "/tmp/evil"} {
		if err := os.WriteFile(filepath.Join(projDir, "verba.config.json"), []byte(`{"markers": ["t"], "localesDir": "`+badDir+`"}`), 0644); err != nil {
			t.Fatal(err)
		}
		for _, sub := range []string{"extract", "init", "merge", "check", "compile"} {
			args := []string{sub}
			if sub == "init" {
				args = append(args, "fr")
			}
			var buf bytes.Buffer
			rootCmd.SetOut(&buf)
			rootCmd.SetErr(&buf)
			rootCmd.SetArgs(args)
			if err := rootCmd.Execute(); err == nil {
				t.Errorf("%s with localesDir=%q unexpectedly succeeded", sub, badDir)
			}
		}
	}

	// Reject symlink locales -> outside directory.
	outsideDir := t.TempDir()
	symlinkProj := t.TempDir()
	if err := os.WriteFile(filepath.Join(symlinkProj, "verba.config.json"), []byte(`{"markers": ["t"], "localesDir": "locales"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(outsideDir, filepath.Join(symlinkProj, "locales")); err != nil {
		t.Fatal(err)
	}
	if _, err := resolveLocalesDir(symlinkProj, "locales"); err == nil {
		t.Errorf("expected symlink escaping project root to be rejected")
	}

	// Non-existent root under symlinked OS temp dir should still accept valid relative localesDir.
	nonExistentRoot := filepath.Join(t.TempDir(), "future-root")
	if _, err := resolveLocalesDir(nonExistentRoot, "locales"); err != nil {
		t.Errorf("expected valid relative localesDir under non-existent root, got: %v", err)
	}
}

func TestRejectSymlinkedCatalogFiles(t *testing.T) {
	resetRootFlags(t)

	outsideDir := t.TempDir()
	outsideFile := filepath.Join(outsideDir, "secret.po")
	if err := os.WriteFile(outsideFile, []byte("original"), 0644); err != nil {
		t.Fatal(err)
	}

	projDir := t.TempDir()
	localesDir := filepath.Join(projDir, "locales")
	if err := os.MkdirAll(localesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hi\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}

	// Dangling symlink for messages.pot must fail extract.
	potSymlink := filepath.Join(localesDir, "messages.pot")
	if err := os.Symlink(filepath.Join(outsideDir, "dangling.pot"), potSymlink); err != nil {
		t.Fatal(err)
	}
	rootCmd.SetOut(&bytes.Buffer{})
	rootCmd.SetErr(&bytes.Buffer{})
	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatalf("expected extract to reject symlinked messages.pot")
	}
	if _, err := os.Stat(filepath.Join(outsideDir, "dangling.pot")); !os.IsNotExist(err) {
		t.Fatalf("extract wrote through dangling messages.pot symlink")
	}
	_ = os.Remove(potSymlink)

	// Dangling symlink for fr.po must fail init without writing outside.
	frSymlink := filepath.Join(localesDir, "fr.po")
	danglingPO := filepath.Join(outsideDir, "dangling.po")
	if err := os.Symlink(danglingPO, frSymlink); err != nil {
		t.Fatal(err)
	}
	rootCmd.SetArgs([]string{"init", "fr"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatalf("expected init to reject dangling fr.po symlink")
	}
	if _, err := os.Stat(danglingPO); !os.IsNotExist(err) {
		t.Fatalf("init wrote through dangling fr.po symlink")
	}
	_ = os.Remove(frSymlink)

	// Live symlink it.po -> outsideFile must fail merge, check, and compile without modifying outsideFile.
	itSymlink := filepath.Join(localesDir, "it.po")
	if err := os.Symlink(outsideFile, itSymlink); err != nil {
		t.Fatal(err)
	}
	for _, args := range [][]string{{"merge"}, {"merge", "it"}, {"check"}, {"compile"}, {"compile", "it"}} {
		rootCmd.SetArgs(args)
		if err := rootCmd.Execute(); err == nil {
			t.Errorf("%v unexpectedly succeeded with symlinked it.po", args)
		}
	}
	data, err := os.ReadFile(outsideFile)
	if err != nil || string(data) != "original" {
		t.Fatalf("outsideFile was modified: %q, err=%v", string(data), err)
	}
}

func TestCLIFlagsOverrideConfig(t *testing.T) {
	resetRootFlags(t)

	projDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projDir, "verba.config.json"), []byte(`{
  "sourceLocale": "fr",
  "localesDir": "cfg_locales",
  "markers": ["t"]
}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Bonjour\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}

	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}

	// 1. Env overrides config file.
	t.Setenv("VERBA_LOCALES_DIR", "env_locales")
	t.Setenv("VERBA_SOURCE_LOCALE", "de")

	var buf bytes.Buffer
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("extract with env overrides failed: %v", err)
	}
	envPOT, err := os.ReadFile(filepath.Join(projDir, "env_locales", "messages.pot"))
	if err != nil {
		t.Fatalf("expected POT in env_locales: %v", err)
	}
	if !strings.Contains(string(envPOT), `"Language: de\n"`) {
		t.Errorf("expected source locale 'de' from env, got:\n%s", envPOT)
	}

	// 2. CLI flags override both env and config file.
	buf.Reset()
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"extract", "--locales-dir", "cli_locales", "--source-locale", "es"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("extract with CLI flags failed: %v", err)
	}
	cliPOT, err := os.ReadFile(filepath.Join(projDir, "cli_locales", "messages.pot"))
	if err != nil {
		t.Fatalf("expected POT in cli_locales: %v", err)
	}
	if !strings.Contains(string(cliPOT), `"Language: es\n"`) {
		t.Errorf("expected source locale 'es' from CLI flag, got:\n%s", cliPOT)
	}

	// 3. Explicit --config from an unrelated directory uses config's parent as root.
	otherDir := t.TempDir()
	if err := os.Chdir(otherDir); err != nil {
		t.Fatal(err)
	}
	clearRootFlags()
	t.Setenv("VERBA_LOCALES_DIR", "")
	t.Setenv("VERBA_SOURCE_LOCALE", "")

	buf.Reset()
	rootCmd.SetOut(&buf)
	rootCmd.SetArgs([]string{"extract", "--config", filepath.Join(projDir, "verba.config.json")})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("extract with explicit --config failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(projDir, "cfg_locales", "messages.pot")); err != nil {
		t.Errorf("expected POT in cfg_locales via explicit --config: %v", err)
	}

	// 4. Explicit --config pointing to a missing or empty file must return an error.
	for _, badCfg := range []string{filepath.Join(projDir, "missing.json"), ""} {
		clearRootFlags()
		buf.Reset()
		rootCmd.SetOut(&buf)
		rootCmd.SetErr(&buf)
		rootCmd.SetArgs([]string{"extract", "--config", badCfg})
		if err := rootCmd.Execute(); err == nil {
			t.Errorf("expected error for --config=%q, got nil", badCfg)
		}
	}

	// 5. Invalid --source-locale and stray positional args must be rejected.
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}
	for _, badSrc := range []string{"", "   ", "../evil"} {
		clearRootFlags()
		rootCmd.SetOut(&buf)
		rootCmd.SetErr(&buf)
		rootCmd.SetArgs([]string{"extract", "--source-locale", badSrc})
		if err := rootCmd.Execute(); err == nil {
			t.Errorf("expected error for --source-locale=%q, got nil", badSrc)
		}
	}
	for _, sub := range []string{"extract", "check"} {
		clearRootFlags()
		rootCmd.SetOut(&buf)
		rootCmd.SetErr(&buf)
		rootCmd.SetArgs([]string{sub, "extra-arg"})
		if err := rootCmd.Execute(); err == nil {
			t.Errorf("expected %s to reject stray positional argument", sub)
		}
	}
}

func TestExtractPropagatesWriteError(t *testing.T) {
	resetRootFlags(t)

	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hello\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// Block locales directory creation with a regular file.
	if err := os.WriteFile(filepath.Join(tempDir, "locales"), []byte("not a dir"), 0644); err != nil {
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
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatalf("expected extract to fail when locales path is a regular file")
	}
}

func TestMergePropagatesReadError(t *testing.T) {
	resetRootFlags(t)

	tempDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(tempDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hello\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	// Make it.po a directory so os.ReadFile fails with a non-ErrNotExist error.
	badPOPath := filepath.Join(tempDir, "locales", "it.po")
	if err := os.MkdirAll(badPOPath, 0755); err != nil {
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
	rootCmd.SetErr(&buf)
	rootCmd.SetArgs([]string{"merge", "it"})
	if err := rootCmd.Execute(); err == nil {
		t.Fatalf("expected merge to fail when reading existing PO fails")
	}
	info, err := os.Stat(badPOPath)
	if err != nil || !info.IsDir() {
		t.Fatalf("expected %s to remain an untouched directory", badPOPath)
	}
}

func TestValidateLocaleTagAcceptsModifiers(t *testing.T) {
	for _, ok := range []string{"en", "pt_BR", "zh-Hant", "sr@latin", "ca@valencia", "be@tarask"} {
		if err := validateLocaleTag(ok); err != nil {
			t.Errorf("validateLocaleTag(%q) rejected: %v", ok, err)
		}
	}
	for _, bad := range []string{"../x", "a/b", `a\b`, "sr@", "sr@a/b", "@latin", "en\nx"} {
		if err := validateLocaleTag(bad); err == nil {
			t.Errorf("validateLocaleTag(%q) unexpectedly accepted", bad)
		}
	}
}

func TestSourceLocaleValidatedFromEnvAndConfig(t *testing.T) {
	resetRootFlags(t)

	projDir := t.TempDir()
	if err := os.WriteFile(filepath.Join(projDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hi\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}

	cfgPath := filepath.Join(projDir, "verba.config.json")
	if err := os.WriteFile(cfgPath, []byte(`{"markers": ["t"], "sourceLocale": "../evil"}`), 0644); err != nil {
		t.Fatal(err)
	}
	rootCmd.SetOut(&bytes.Buffer{})
	rootCmd.SetErr(&bytes.Buffer{})
	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err == nil {
		t.Errorf("expected extract to reject invalid sourceLocale from config")
	}

	if err := os.WriteFile(cfgPath, []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("VERBA_SOURCE_LOCALE", "../evil")
	rootCmd.SetArgs([]string{"extract"})
	if err := rootCmd.Execute(); err == nil {
		t.Errorf("expected extract to reject invalid VERBA_SOURCE_LOCALE")
	}
}

func TestCompileFlatPOUnderLCMessagesDir(t *testing.T) {
	resetRootFlags(t)

	projDir := t.TempDir()
	localesDir := filepath.Join(projDir, "po", "LC_MESSAGES")
	if err := os.MkdirAll(localesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "verba.config.json"), []byte(`{"markers": ["t"], "localesDir": "po/LC_MESSAGES"}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hi\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}

	rootCmd.SetOut(&bytes.Buffer{})
	rootCmd.SetErr(&bytes.Buffer{})
	rootCmd.SetArgs([]string{"init", "fr"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("init failed: %v", err)
	}
	rootCmd.SetArgs([]string{"compile", "fr"})
	if err := rootCmd.Execute(); err != nil {
		t.Fatalf("compile fr failed: %v", err)
	}
	if _, err := os.Stat(filepath.Join(localesDir, "fr.smo")); err != nil {
		t.Fatalf("expected fr.smo: %v", err)
	}
}

func TestRejectSymlinkedLocaleDir(t *testing.T) {
	resetRootFlags(t)

	sharedDir := t.TempDir()
	if err := os.MkdirAll(filepath.Join(sharedDir, "LC_MESSAGES"), 0755); err != nil {
		t.Fatal(err)
	}

	projDir := t.TempDir()
	localesDir := filepath.Join(projDir, "locales")
	if err := os.MkdirAll(localesDir, 0755); err != nil {
		t.Fatal(err)
	}
	if err := os.Symlink(sharedDir, filepath.Join(localesDir, "fr")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "verba.config.json"), []byte(`{"markers": ["t"]}`), 0644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(projDir, "main.go"), []byte("package main\nfunc main() { _ = t(\"Hi\") }\n"), 0644); err != nil {
		t.Fatal(err)
	}
	origDir, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	defer os.Chdir(origDir)
	if err := os.Chdir(projDir); err != nil {
		t.Fatal(err)
	}

	for _, args := range [][]string{{"check"}, {"compile"}, {"merge"}} {
		rootCmd.SetOut(&bytes.Buffer{})
		rootCmd.SetErr(&bytes.Buffer{})
		rootCmd.SetArgs(args)
		if err := rootCmd.Execute(); err == nil {
			t.Errorf("%v unexpectedly succeeded with symlinked locale dir", args)
		}
	}
}

func TestDiscoverPOFilesLocaleFromLayout(t *testing.T) {
	localesDir := filepath.Join(t.TempDir(), "LC_MESSAGES")
	nested := filepath.Join(localesDir, "de", "LC_MESSAGES")
	if err := os.MkdirAll(nested, 0755); err != nil {
		t.Fatal(err)
	}
	for _, p := range []string{
		filepath.Join(localesDir, "fr.po"),
		filepath.Join(localesDir, "messages.po"),
		filepath.Join(nested, "messages.po"),
	} {
		if err := os.WriteFile(p, []byte(""), 0644); err != nil {
			t.Fatal(err)
		}
	}

	catalogs, err := discoverPOFiles(localesDir)
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, c := range catalogs {
		rel, _ := filepath.Rel(localesDir, c.path)
		got[rel] = c.locale
	}
	want := map[string]string{
		"fr.po":       "fr",
		"messages.po": "messages",
		filepath.Join("de", "LC_MESSAGES", "messages.po"): "de",
	}
	if len(got) != len(want) {
		t.Fatalf("got %v, want %v", got, want)
	}
	for k, v := range want {
		if got[k] != v {
			t.Errorf("locale of %s = %q, want %q", k, got[k], v)
		}
	}
}
