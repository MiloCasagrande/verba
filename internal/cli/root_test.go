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
}
