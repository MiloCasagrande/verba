// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"encoding/json"
	"fmt"
	"os"
)

type Mode string

const (
	ModeDual Mode = "dual"
	ModeMF2  Mode = "mf2"
)

// Config defines the configuration schema for verba.config.json.
type Config struct {
	SourceLocale  string   `json:"sourceLocale"`
	TargetLocales []string `json:"targetLocales"`
	LocalesDir    string   `json:"localesDir"`
	Mode          Mode     `json:"mode"`
	Markers       []string `json:"markers"`
	Ignore        []string `json:"ignore"`
	Include       []string `json:"include"`
}

// DefaultConfig returns standard defaults as specified in discovery_and_boundaries.md.
func DefaultConfig() *Config {
	return &Config{
		SourceLocale:  "en",
		TargetLocales: []string{},
		LocalesDir:    "locales",
		Mode:          ModeDual,
		Markers:       []string{"t", "translate", "msg", "verba.T"},
		Ignore: []string{
			"node_modules/**",
			"vendor/**",
			"target/**",
			".git/**",
			"dist/**",
			"build/**",
			"**/*_test.go",
			"**/*.test.ts",
			"**/*.test.js",
			"**/test_*.py",
		},
		Include: []string{
			"**/*.go",
			"**/*.ts",
			"**/*.tsx",
			"**/*.js",
			"**/*.jsx",
			"**/*.py",
		},
	}
}

// LoadFile reads and unmarshals a verba.config.json file, applying defaults to unset fields.
func LoadFile(path string) (*Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading config file %s: %w", path, err)
	}

	cfg := DefaultConfig()
	if err := json.Unmarshal(data, cfg); err != nil {
		return nil, fmt.Errorf("parsing config file %s: %w", path, err)
	}

	return cfg, nil
}
