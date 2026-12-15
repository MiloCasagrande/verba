// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"strings"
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

// UnmarshalJSON decodes both camelCase and snake_case config schemas while
// preserving pre-populated defaults for omitted fields.
func (c *Config) UnmarshalJSON(data []byte) error {
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || trimmed[0] != '{' {
		return fmt.Errorf("config must be a JSON object")
	}

	type rawConfig struct {
		SourceLocale    *string            `json:"sourceLocale"`
		SourceLocaleSnk *string            `json:"source_locale"`
		TargetLocales   *[]string          `json:"targetLocales"`
		TargetLocaleSnk *[]string          `json:"target_locales"`
		LocalesDir      *string            `json:"localesDir"`
		LocalesDirSnk   *string            `json:"locales_dir"`
		Mode            *Mode              `json:"mode"`
		Markers         *[]json.RawMessage `json:"markers"`
		Ignore          *[]string          `json:"ignore"`
		ExcludePatterns *[]string          `json:"exclude_patterns"`
		Include         *[]string          `json:"include"`
		IncludePatterns *[]string          `json:"include_patterns"`
	}

	var raw rawConfig
	if err := json.Unmarshal(trimmed, &raw); err != nil {
		return err
	}

	// Apply snake_case first so camelCase takes precedence when both are present.
	if raw.SourceLocaleSnk != nil {
		v := strings.TrimSpace(*raw.SourceLocaleSnk)
		if v == "" {
			return fmt.Errorf("source_locale must not be empty")
		}
		c.SourceLocale = v
	}
	if raw.SourceLocale != nil {
		v := strings.TrimSpace(*raw.SourceLocale)
		if v == "" {
			return fmt.Errorf("sourceLocale must not be empty")
		}
		c.SourceLocale = v
	}

	if raw.TargetLocaleSnk != nil {
		c.TargetLocales = *raw.TargetLocaleSnk
	}
	if raw.TargetLocales != nil {
		c.TargetLocales = *raw.TargetLocales
	}

	if raw.LocalesDirSnk != nil {
		c.LocalesDir = *raw.LocalesDirSnk
	}
	if raw.LocalesDir != nil {
		c.LocalesDir = *raw.LocalesDir
	}

	if raw.Mode != nil {
		switch *raw.Mode {
		case ModeDual, ModeMF2:
			c.Mode = *raw.Mode
		default:
			return fmt.Errorf("invalid mode %q: expected %q or %q", *raw.Mode, ModeDual, ModeMF2)
		}
	}

	if raw.ExcludePatterns != nil {
		c.Ignore = *raw.ExcludePatterns
	}
	if raw.Ignore != nil {
		c.Ignore = *raw.Ignore
	}

	if raw.IncludePatterns != nil {
		c.Include = *raw.IncludePatterns
	}
	if raw.Include != nil {
		c.Include = *raw.Include
	}

	if raw.Markers != nil {
		markers := make([]string, 0, len(*raw.Markers))
		for i, elem := range *raw.Markers {
			name, err := decodeMarkerEntry(elem)
			if err != nil {
				return fmt.Errorf("markers[%d]: %w", i, err)
			}
			markers = append(markers, name)
		}
		c.Markers = markers
	}

	return nil
}

func decodeMarkerEntry(raw json.RawMessage) (string, error) {
	var str string
	if err := json.Unmarshal(raw, &str); err == nil {
		trimmed := strings.TrimSpace(str)
		if trimmed == "" {
			return "", fmt.Errorf("marker name must not be empty")
		}
		return trimmed, nil
	}

	var obj struct {
		Name string `json:"name"`
	}
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.DisallowUnknownFields()
	if err := dec.Decode(&obj); err != nil {
		if bytes.HasPrefix(bytes.TrimSpace(raw), []byte("{")) {
			return "", fmt.Errorf("marker object supports only \"name\" (argument signatures are not implemented): %w", err)
		}
	} else {
		trimmed := strings.TrimSpace(obj.Name)
		if trimmed == "" {
			return "", fmt.Errorf("marker object must have a non-empty \"name\"")
		}
		return trimmed, nil
	}

	return "", fmt.Errorf("marker entry must be a string or an object with a \"name\" field")
}

// ApplyEnvOverrides applies VERBA_SOURCE_LOCALE and VERBA_LOCALES_DIR
// environment variable overrides when non-empty.
func (c *Config) ApplyEnvOverrides() {
	if v := strings.TrimSpace(os.Getenv("VERBA_SOURCE_LOCALE")); v != "" {
		c.SourceLocale = v
	}
	if v := strings.TrimSpace(os.Getenv("VERBA_LOCALES_DIR")); v != "" {
		c.LocalesDir = v
	}
}
