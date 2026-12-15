// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/MiloCasagrande/verba/internal/config"
)

func TestDefaultConfig(t *testing.T) {
	cfg := config.DefaultConfig()

	if cfg.SourceLocale != "en" {
		t.Errorf("expected default SourceLocale 'en', got %q", cfg.SourceLocale)
	}
	if cfg.LocalesDir != "locales" {
		t.Errorf("expected default LocalesDir 'locales', got %q", cfg.LocalesDir)
	}
	if cfg.Mode != config.ModeDual {
		t.Errorf("expected default Mode 'dual', got %q", cfg.Mode)
	}
	if len(cfg.Markers) == 0 {
		t.Errorf("expected default markers to not be empty")
	}
}

func TestLoadConfigFile(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "verba.config.json")
	content := `{
    "sourceLocale": "de_DE",
    "targetLocales": ["en_US", "fr_FR"],
    "localesDir": "i18n",
    "markers": ["tr", "localize"],
    "ignore": ["vendor/**", "build/**"]
  }`

	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := config.LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}

	if cfg.SourceLocale != "de_DE" {
		t.Errorf("expected SourceLocale 'de_DE', got %q", cfg.SourceLocale)
	}
	if len(cfg.TargetLocales) != 2 || cfg.TargetLocales[0] != "en_US" {
		t.Errorf("unexpected TargetLocales: %v", cfg.TargetLocales)
	}
	if cfg.LocalesDir != "i18n" {
		t.Errorf("expected LocalesDir 'i18n', got %q", cfg.LocalesDir)
	}
}

func TestLoadConfigFile_Invalid(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "verba.config.json")
	if err := os.WriteFile(configPath, []byte("{invalid json"), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	if _, err := config.LoadFile(configPath); err == nil {
		t.Errorf("expected error loading invalid JSON, got nil")
	}

	if _, err := config.LoadFile(filepath.Join(tmpDir, "nonexistent.json")); err == nil {
		t.Errorf("expected error loading nonexistent file, got nil")
	}
}

func TestDiscoverRoot(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "nested", "subpkg")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("failed to create nested dirs: %v", err)
	}

	// Create verba.config.json at root
	configPath := filepath.Join(tmpDir, "verba.config.json")
	if err := os.WriteFile(configPath, []byte("{}"), 0644); err != nil {
		t.Fatalf("failed to write config: %v", err)
	}

	root, err := config.DiscoverRoot(subDir)
	if err != nil {
		t.Fatalf("DiscoverRoot failed: %v", err)
	}

	if root != tmpDir {
		t.Errorf("expected root %q, got %q", tmpDir, root)
	}
}

func TestDiscoverRoot_GitFallback(t *testing.T) {
	tmpDir := t.TempDir()
	subDir := filepath.Join(tmpDir, "a", "b", "c")
	if err := os.MkdirAll(subDir, 0755); err != nil {
		t.Fatalf("failed to create nested dirs: %v", err)
	}

	// Create .git directory at root
	gitDir := filepath.Join(tmpDir, ".git")
	if err := os.Mkdir(gitDir, 0755); err != nil {
		t.Fatalf("failed to create .git: %v", err)
	}

	root, err := config.DiscoverRoot(subDir)
	if err != nil {
		t.Fatalf("DiscoverRoot failed: %v", err)
	}

	if root != tmpDir {
		t.Errorf("expected root %q, got %q", tmpDir, root)
	}
}

func TestDiscoverRoot_NotFound(t *testing.T) {
	tmpDir := t.TempDir()
	// An isolated directory in temp dir should not have verba.config.json or .git unless an ancestor has one
	// Let's verify by checking if parent has .git
	hasGitOrConfig := false
	curr := tmpDir
	for {
		if _, err := os.Stat(filepath.Join(curr, config.ConfigFileName)); err == nil {
			hasGitOrConfig = true
			break
		}
		if _, err := os.Stat(filepath.Join(curr, ".git")); err == nil {
			hasGitOrConfig = true
			break
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			break
		}
		curr = parent
	}

	root, err := config.DiscoverRoot(tmpDir)
	if hasGitOrConfig {
		if err != nil {
			t.Fatalf("unexpected error when ancestor has marker: %v", err)
		}
	} else {
		if err == nil {
			t.Fatalf("expected error when no root exists, got root %q", root)
		}
	}
}

func TestLoadConfigFile_SnakeCaseAndMarkerObjects(t *testing.T) {
	tmpDir := t.TempDir()
	configPath := filepath.Join(tmpDir, "verba.config.json")
	content := `{
    "source_locale": "fr_FR",
    "target_locales": ["de_DE", "es_ES"],
    "locales_dir": "translations",
    "markers": ["t", {"name": "_"}, {"name": "_p"}],
    "include_patterns": ["src/**/*.go"],
    "exclude_patterns": ["tmp/**"]
  }`
	if err := os.WriteFile(configPath, []byte(content), 0644); err != nil {
		t.Fatalf("failed to write test config: %v", err)
	}

	cfg, err := config.LoadFile(configPath)
	if err != nil {
		t.Fatalf("LoadFile failed: %v", err)
	}

	if cfg.SourceLocale != "fr_FR" {
		t.Errorf("expected SourceLocale 'fr_FR', got %q", cfg.SourceLocale)
	}
	if len(cfg.TargetLocales) != 2 || cfg.TargetLocales[0] != "de_DE" || cfg.TargetLocales[1] != "es_ES" {
		t.Errorf("unexpected TargetLocales: %v", cfg.TargetLocales)
	}
	if cfg.LocalesDir != "translations" {
		t.Errorf("expected LocalesDir 'translations', got %q", cfg.LocalesDir)
	}
	if cfg.Mode != config.ModeDual {
		t.Errorf("expected default Mode 'dual' for omitted field, got %q", cfg.Mode)
	}
	if len(cfg.Markers) != 3 || cfg.Markers[0] != "t" || cfg.Markers[1] != "_" || cfg.Markers[2] != "_p" {
		t.Errorf("unexpected Markers: %v", cfg.Markers)
	}
	if len(cfg.Include) != 1 || cfg.Include[0] != "src/**/*.go" {
		t.Errorf("unexpected Include: %v", cfg.Include)
	}
	if len(cfg.Ignore) != 1 || cfg.Ignore[0] != "tmp/**" {
		t.Errorf("unexpected Ignore: %v", cfg.Ignore)
	}

	// Invalid configs (markers, top-level null, empty sourceLocale, invalid mode) should return a parse error.
	for _, bad := range []string{
		`null`,
		`{"sourceLocale": "   "}`,
		`{"mode": "invalid"}`,
		`{"markers": [{"name": ""}]}`,
		`{"markers": [123]}`,
		`{"markers": [""]}`,
	} {
		badPath := filepath.Join(tmpDir, "bad.json")
		if err := os.WriteFile(badPath, []byte(bad), 0644); err != nil {
			t.Fatalf("failed to write bad config: %v", err)
		}
		if _, err := config.LoadFile(badPath); err == nil {
			t.Errorf("expected error for invalid config %s, got nil", bad)
		}
	}
}

func TestConfigEnvOverrides(t *testing.T) {
	cfg := config.DefaultConfig()
	cfg.SourceLocale = "fr"
	cfg.LocalesDir = "i18n"

	// Empty or whitespace env vars must not overwrite existing values.
	t.Setenv("VERBA_SOURCE_LOCALE", "   ")
	t.Setenv("VERBA_LOCALES_DIR", "")
	cfg.ApplyEnvOverrides()
	if cfg.SourceLocale != "fr" || cfg.LocalesDir != "i18n" {
		t.Fatalf("empty env vars overwrote config: SourceLocale=%q LocalesDir=%q", cfg.SourceLocale, cfg.LocalesDir)
	}

	t.Setenv("VERBA_SOURCE_LOCALE", "it_IT")
	t.Setenv("VERBA_LOCALES_DIR", "custom_locales")
	cfg.ApplyEnvOverrides()
	if cfg.SourceLocale != "it_IT" {
		t.Errorf("expected SourceLocale 'it_IT', got %q", cfg.SourceLocale)
	}
	if cfg.LocalesDir != "custom_locales" {
		t.Errorf("expected LocalesDir 'custom_locales', got %q", cfg.LocalesDir)
	}
}

func TestDefaultMarkersExcludeSignatureAwareOnes(t *testing.T) {
	for _, m := range config.DefaultConfig().Markers {
		switch m {
		case "_", "_p", "_n", "_c":
			t.Errorf("default markers must not include %q until signature-aware extraction exists", m)
		}
	}
}

func TestLoadConfigFile_RejectsMarkerArgs(t *testing.T) {
	tmpDir := t.TempDir()
	for _, bad := range []string{
		`{"markers": [{"name": "p_", "args": ["context", "message"]}]}`,
		`{"markers": [{"name": "p_", "extra": true}]}`,
	} {
		path := filepath.Join(tmpDir, "bad.json")
		if err := os.WriteFile(path, []byte(bad), 0644); err != nil {
			t.Fatal(err)
		}
		if _, err := config.LoadFile(path); err == nil {
			t.Errorf("expected error for marker object %s, got nil", bad)
		}
	}
}
