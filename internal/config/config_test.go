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
