// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package extractor_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/MiloCasagrande/verba/internal/config"
	"github.com/MiloCasagrande/verba/internal/extractor"
)

func TestExtractGoSource(t *testing.T) {
	source := `package main
import "fmt"

func main() {
	//. This is a translator comment
	msg := t("Hello, world!")
	//. Context disambiguation
	btn := t("Open", "action")
	// Unrelated function call
	other := fmt.Sprintf("skip me")
	fmt.Println(msg, btn, other)
}
`
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("main.go", []byte(source))
	if err != nil {
		t.Fatalf("ExtractSource failed: %v", err)
	}

	if len(messages) != 2 {
		t.Fatalf("expected 2 extracted messages, got %d", len(messages))
	}

	if messages[0].ID != "Hello, world!" || messages[0].Comment != "This is a translator comment" {
		t.Errorf("unexpected message 0: %+v", messages[0])
	}
	if messages[0].SourceFile != "main.go" || messages[0].Line != 6 {
		t.Errorf("unexpected message 0 location: file=%s, line=%d", messages[0].SourceFile, messages[0].Line)
	}

	if messages[1].ID != "Open" || messages[1].Context != "action" {
		t.Errorf("unexpected message 1: %+v", messages[1])
	}
	if messages[1].Comment != "Context disambiguation" {
		t.Errorf("unexpected message 1 comment: %q", messages[1].Comment)
	}
}

func TestExtractTypeScriptSource(t *testing.T) {
	source := `
import { t } from 'verba';

//. Welcome header
const title = t("Welcome back, {name}!");
// Latent variables declared
// verba:vars count, user
const cart = t("cart_status");

/// Action button with object context
const action = t("Delete", { context: "danger_zone" });
`
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("app.tsx", []byte(source))
	if err != nil {
		t.Fatalf("ExtractSource failed: %v", err)
	}

	if len(messages) != 3 {
		t.Fatalf("expected 3 extracted messages, got %d", len(messages))
	}

	if messages[0].ID != "Welcome back, {name}!" || messages[0].Comment != "Welcome header" {
		t.Errorf("unexpected message 0: %+v", messages[0])
	}

	if messages[1].ID != "cart_status" {
		t.Errorf("unexpected message 1 ID: %q", messages[1].ID)
	}
	if len(messages[1].LatentVars) != 2 || messages[1].LatentVars[0] != "count" || messages[1].LatentVars[1] != "user" {
		t.Errorf("unexpected latent vars on message 1: %v", messages[1].LatentVars)
	}

	if messages[2].ID != "Delete" || messages[2].Context != "danger_zone" {
		t.Errorf("unexpected message 2: %+v", messages[2])
	}
	if messages[2].Comment != "Action button with object context" {
		t.Errorf("unexpected message 2 comment: %q", messages[2].Comment)
	}
}

func TestExtractPythonSource(t *testing.T) {
	source := `
# Simple translation
# . Python translator comment
msg = t("Python greeting")

# verba:vars count
cart = t("Items in cart", context="checkout")
`
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("service.py", []byte(source))
	if err != nil {
		t.Fatalf("ExtractSource failed: %v", err)
	}

	if len(messages) != 2 {
		t.Fatalf("expected 2 extracted messages, got %d", len(messages))
	}

	if messages[0].ID != "Python greeting" || messages[0].Comment != "Python translator comment" {
		t.Errorf("unexpected message 0: %+v", messages[0])
	}

	if messages[1].ID != "Items in cart" || messages[1].Context != "checkout" {
		t.Errorf("unexpected message 1: %+v", messages[1])
	}
	if len(messages[1].LatentVars) != 1 || messages[1].LatentVars[0] != "count" {
		t.Errorf("unexpected latent vars on message 1: %v", messages[1].LatentVars)
	}
}

func TestExtractProject(t *testing.T) {
	tempDir := t.TempDir()

	// Write config
	configContent := `{
		"sourceLocale": "en",
		"markers": ["t"],
		"include": ["**/*.go", "**/*.ts"],
		"ignore": ["vendor/**", "node_modules/**"]
	}`
	if err := os.WriteFile(filepath.Join(tempDir, "verba.config.json"), []byte(configContent), 0644); err != nil {
		t.Fatal(err)
	}

	// Create src and vendor dirs
	srcDir := filepath.Join(tempDir, "src")
	if err := os.MkdirAll(srcDir, 0755); err != nil {
		t.Fatal(err)
	}
	vendorDir := filepath.Join(tempDir, "vendor")
	if err := os.MkdirAll(vendorDir, 0755); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(srcDir, "main.go"), []byte(`package main
func f() {
	t("Hello from project")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	if err := os.WriteFile(filepath.Join(vendorDir, "vendor.go"), []byte(`package vendor
func f() {
	t("Ignore me from vendor")
}`), 0644); err != nil {
		t.Fatal(err)
	}

	cfg, err := config.LoadFile(filepath.Join(tempDir, "verba.config.json"))
	if err != nil {
		t.Fatal(err)
	}

	engine := extractor.NewEngine(cfg)
	messages, err := engine.ExtractProject(tempDir)
	if err != nil {
		t.Fatalf("ExtractProject failed: %v", err)
	}

	if len(messages) != 1 {
		t.Fatalf("expected 1 message extracted from project, got %d", len(messages))
	}
	if messages[0].ID != "Hello from project" {
		t.Errorf("unexpected message: %+v", messages[0])
	}
}

func TestExtractGoAdvanced(t *testing.T) {
	source := `package main

func main() {
	// verba:vars user, role
	//. Welcome user
	msg1 := verba.T("Welcome, {user}!")

	/// Discard changes warning
	msg2 := translate("Are you sure?", "confirmation")
}
`
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("advanced.go", []byte(source))
	if err != nil {
		t.Fatalf("ExtractSource failed: %v", err)
	}

	if len(messages) != 2 {
		t.Fatalf("expected 2 extracted messages, got %d", len(messages))
	}

	if messages[0].ID != "Welcome, {user}!" || messages[0].Comment != "Welcome user" {
		t.Errorf("unexpected message 0: %+v", messages[0])
	}
	if len(messages[0].LatentVars) != 2 || messages[0].LatentVars[0] != "user" || messages[0].LatentVars[1] != "role" {
		t.Errorf("unexpected latent vars on message 0: %v", messages[0].LatentVars)
	}

	if messages[1].ID != "Are you sure?" || messages[1].Context != "confirmation" {
		t.Errorf("unexpected message 1: %+v", messages[1])
	}
	if messages[1].Comment != "Discard changes warning" {
		t.Errorf("unexpected comment on message 1: %q", messages[1].Comment)
	}
}

func TestExtractUnsupportedExtension(t *testing.T) {
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("data.json", []byte(`{"key": "value"}`))
	if err != nil {
		t.Fatalf("ExtractSource returned unexpected error: %v", err)
	}
	if len(messages) != 0 {
		t.Errorf("expected 0 messages for .json file, got %d", len(messages))
	}
}

func TestExtractJSTemplateLiteralAndQuotes(t *testing.T) {
	source := "const msg = t(`Template literal`);\nconst single = translate('Single quote', 'my_ctx');"
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("test.js", []byte(source))
	if err != nil {
		t.Fatalf("ExtractSource failed: %v", err)
	}

	if len(messages) != 2 {
		t.Fatalf("expected 2 extracted messages, got %d", len(messages))
	}
	if messages[0].ID != "Template literal" {
		t.Errorf("unexpected ID for template literal: %q", messages[0].ID)
	}
	if messages[1].ID != "Single quote" || messages[1].Context != "my_ctx" {
		t.Errorf("unexpected message 1: %+v", messages[1])
	}
}

func TestExtractPythonTripleQuotesAndPositional(t *testing.T) {
	source := `
# i18n: Positional context call
msg = t("Positional greeting", "context1")
# Triple quote message
triple = t("""Multi
line
message""")
`
	cfg := config.DefaultConfig()
	engine := extractor.NewEngine(cfg)

	messages, err := engine.ExtractSource("test.py", []byte(source))
	if err != nil {
		t.Fatalf("ExtractSource failed: %v", err)
	}

	if len(messages) != 2 {
		t.Fatalf("expected 2 extracted messages, got %d", len(messages))
	}
	if messages[0].ID != "Positional greeting" || messages[0].Context != "context1" {
		t.Errorf("unexpected message 0: %+v", messages[0])
	}
	if messages[0].Comment != "Positional context call" {
		t.Errorf("unexpected comment 0: %q", messages[0].Comment)
	}
	if messages[1].ID != "Multi\nline\nmessage" {
		t.Errorf("unexpected message 1 ID: %q", messages[1].ID)
	}
}

func TestSkipsNonLiteralMessageIDs(t *testing.T) {
	e := extractor.NewEngine(config.DefaultConfig())
	cases := map[string]string{
		"app.js": "t(\"a\" + name);\nt(`Hi ${name}`);\nt(\"ok\", \"ctx\");\nt(`plain`);\n",
		"app.py": "t(\"a\" + name)\nt('a' 'b')\nt(\"%s\" % name)\nt(\"ok\", \"ctx\")\n",
	}
	for file, src := range cases {
		msgs, err := e.ExtractSource(file, []byte(src))
		if err != nil {
			t.Fatalf("%s: %v", file, err)
		}
		var ids []string
		for _, m := range msgs {
			ids = append(ids, m.ID)
		}
		want := []string{"ok"}
		if file == "app.js" {
			want = []string{"ok", "plain"}
		}
		if strings.Join(ids, "|") != strings.Join(want, "|") {
			t.Errorf("%s: extracted %q, want %q", file, ids, want)
		}
	}
}
