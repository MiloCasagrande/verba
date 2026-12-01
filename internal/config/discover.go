// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package config

import (
	"errors"
	"os"
	"path/filepath"
)

const ConfigFileName = "verba.config.json"

// DiscoverRoot walks up from startDir until it finds verba.config.json or .git.
func DiscoverRoot(startDir string) (string, error) {
	current, err := filepath.Abs(startDir)
	if err != nil {
		return "", err
	}

	for {
		configFile := filepath.Join(current, ConfigFileName)
		if _, err := os.Stat(configFile); err == nil {
			return current, nil
		}

		gitDir := filepath.Join(current, ".git")
		if _, err := os.Stat(gitDir); err == nil {
			return current, nil
		}

		parent := filepath.Dir(current)
		if parent == current {
			break
		}
		current = parent
	}

	return "", errors.New("verba project root not found (no verba.config.json or .git directory found)")
}
