// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/MiloCasagrande/verba/internal/checker"
	"github.com/MiloCasagrande/verba/internal/compiler"
	"github.com/MiloCasagrande/verba/internal/config"
	"github.com/MiloCasagrande/verba/internal/extractor"
	"github.com/MiloCasagrande/verba/internal/po"
	"github.com/MiloCasagrande/verba/internal/version"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "verba",
	Short:   "Verba: A language layer for your software. Words, everywhere.",
	Version: version.Version,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(extractCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(mergeCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(compileCmd)
}

var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract translatable strings from source code into a master POT template",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := config.DiscoverRoot(".")
		if err != nil {
			return fmt.Errorf("discovering project root: %w", err)
		}

		cfg, err := loadConfig(root)
		if err != nil {
			return err
		}

		engine := extractor.NewEngine(cfg)
		messages, err := engine.ExtractProject(root)
		if err != nil {
			return fmt.Errorf("extracting messages: %w", err)
		}

		files := make(map[string]struct{})
		for _, msg := range messages {
			files[msg.SourceFile] = struct{}{}
		}

		localesDir := filepath.Join(root, cfg.LocalesDir)
		if err := os.MkdirAll(localesDir, 0755); err == nil {
			potContent, err := po.GeneratePOT(messages, cfg.SourceLocale)
			if err == nil {
				_ = writePOT(filepath.Join(localesDir, "messages.pot"), potContent)
			}
		}

		cmd.Printf("verba: extracted %d messages across %d files\n", len(messages), len(files))
		return nil
	},
}

var initCmd = &cobra.Command{
	Use:   "init <locale>",
	Short: "Initialize a new target locale PO file from the master POT template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		locale := args[0]
		root, err := config.DiscoverRoot(".")
		if err != nil {
			return fmt.Errorf("discovering project root: %w", err)
		}

		cfg, err := loadConfig(root)
		if err != nil {
			return err
		}

		localesDir := filepath.Join(root, cfg.LocalesDir)
		if err := os.MkdirAll(localesDir, 0755); err != nil {
			return fmt.Errorf("creating locales directory: %w", err)
		}

		potPath := filepath.Join(localesDir, "messages.pot")
		var potContent string
		if data, err := os.ReadFile(potPath); err == nil {
			potContent = string(data)
		} else {
			engine := extractor.NewEngine(cfg)
			messages, err := engine.ExtractProject(root)
			if err != nil {
				return fmt.Errorf("extracting messages: %w", err)
			}
			potContent, err = po.GeneratePOT(messages, cfg.SourceLocale)
			if err != nil {
				return fmt.Errorf("generating POT: %w", err)
			}
			if err := os.WriteFile(potPath, []byte(potContent), 0644); err != nil {
				return fmt.Errorf("writing master POT: %w", err)
			}
		}

		poPath := filepath.Join(localesDir, locale+".po")
		if _, err := os.Stat(poPath); err == nil {
			return fmt.Errorf("locale %s already initialized at %s", locale, poPath)
		}

		cat, err := po.Parse(potContent)
		if err != nil {
			return fmt.Errorf("parsing POT template: %w", err)
		}
		if cat.Header == nil {
			cat.Header = po.NewDefaultHeader(locale)
		} else {
			cat.Header.Set("Language", locale)
			cat.Header.Set("PO-Revision-Date", time.Now().UTC().Format("2006-01-02 15:04-0700"))
		}

		if err := os.WriteFile(poPath, []byte(cat.Serialize()), 0644); err != nil {
			return fmt.Errorf("writing PO file %s: %w", poPath, err)
		}

		cmd.Printf("verba: initialized locale %s at %s\n", locale, poPath)
		return nil
	},
}

var mergeCmd = &cobra.Command{
	Use:   "merge [locale]",
	Short: "Synchronize locale PO files with latest POT template",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := config.DiscoverRoot(".")
		if err != nil {
			return fmt.Errorf("discovering project root: %w", err)
		}

		cfg, err := loadConfig(root)
		if err != nil {
			return err
		}

		localesDir := filepath.Join(root, cfg.LocalesDir)
		if err := os.MkdirAll(localesDir, 0755); err != nil {
			return fmt.Errorf("creating locales directory: %w", err)
		}

		// Extract messages from source code
		engine := extractor.NewEngine(cfg)
		messages, err := engine.ExtractProject(root)
		if err != nil {
			return fmt.Errorf("extracting messages: %w", err)
		}

		// Update POT
		potContent, err := po.GeneratePOT(messages, cfg.SourceLocale)
		if err != nil {
			return fmt.Errorf("generating POT: %w", err)
		}
		potPath := filepath.Join(localesDir, "messages.pot")
		if err := writePOT(potPath, potContent); err != nil {
			return fmt.Errorf("updating master POT: %w", err)
		}

		// Find target PO files
		var poFiles []string
		if len(args) > 0 {
			target := args[0]
			candidates := []string{
				filepath.Join(localesDir, target+".po"),
				filepath.Join(localesDir, target, "LC_MESSAGES", "messages.po"),
			}
			found := false
			for _, c := range candidates {
				if _, err := os.Stat(c); err == nil {
					poFiles = append(poFiles, c)
					found = true
					break
				}
			}
			if !found {
				newPOPath := filepath.Join(localesDir, target+".po")
				poFiles = append(poFiles, newPOPath)
			}
		} else {
			entries, err := os.ReadDir(localesDir)
			if err == nil {
				for _, entry := range entries {
					if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".po") {
						poFiles = append(poFiles, filepath.Join(localesDir, entry.Name()))
					} else if entry.IsDir() {
						subPO := filepath.Join(localesDir, entry.Name(), "LC_MESSAGES", "messages.po")
						if _, err := os.Stat(subPO); err == nil {
							poFiles = append(poFiles, subPO)
						}
					}
				}
			}
		}

		mergedCount := 0
		for _, file := range poFiles {
			var existingContent string
			if data, err := os.ReadFile(file); err == nil {
				existingContent = string(data)
			}
			merged, err := po.MergeCatalog(existingContent, messages, poFileLocale(file))
			if err != nil {
				return fmt.Errorf("merging PO file %s: %w", file, err)
			}
			if err := os.WriteFile(file, []byte(merged), 0644); err != nil {
				return fmt.Errorf("writing merged PO file %s: %w", file, err)
			}
			mergedCount++
		}

		cmd.Printf("verba: synchronized POT and merged %d locale file(s)\n", mergedCount)
		return nil
	},
}

// potDateFields are the header fields regenerated on every extraction.
var potDateFields = []string{`"POT-Creation-Date:`, `"PO-Revision-Date:`}

// writePOT writes content to path unless the existing file differs from it
// only in its header dates, so re-extracting unchanged sources leaves the
// committed template untouched.
func writePOT(path, content string) error {
	if existing, err := os.ReadFile(path); err == nil && stripPOTDates(string(existing)) == stripPOTDates(content) {
		return nil
	}

	return os.WriteFile(path, []byte(content), 0644)
}

// stripPOTDates removes the regenerated date header lines from a POT.
func stripPOTDates(pot string) string {
	lines := strings.Split(pot, "\n")
	kept := lines[:0]
	for _, line := range lines {
		if isPOTDateLine(line) {
			continue
		}
		kept = append(kept, line)
	}

	return strings.Join(kept, "\n")
}

func isPOTDateLine(line string) bool {
	for _, field := range potDateFields {
		if strings.HasPrefix(line, field) {
			return true
		}
	}

	return false
}

// loadConfig reads the project config, using defaults only when the file
// does not exist; a config that exists but cannot be read or parsed is an error.
func loadConfig(root string) (*config.Config, error) {
	cfg, err := config.LoadFile(filepath.Join(root, config.ConfigFileName))
	if errors.Is(err, fs.ErrNotExist) {
		return config.DefaultConfig(), nil
	}
	return cfg, err
}

// poFileLocale returns the locale of a PO file laid out as <locale>.po or
// <locale>/LC_MESSAGES/messages.po.
func poFileLocale(path string) string {
	if filepath.Base(filepath.Dir(path)) == "LC_MESSAGES" {
		return filepath.Base(filepath.Dir(filepath.Dir(path)))
	}
	return strings.TrimSuffix(filepath.Base(path), ".po")
}

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Statically validate that all variables in PO files match source code call-sites",
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := config.DiscoverRoot(".")
		if err != nil {
			return fmt.Errorf("discovering project root: %w", err)
		}

		cfg, err := loadConfig(root)
		if err != nil {
			return err
		}

		engine := extractor.NewEngine(cfg)
		messages, err := engine.ExtractProject(root)
		if err != nil {
			return fmt.Errorf("extracting messages: %w", err)
		}

		localesDir := filepath.Join(root, cfg.LocalesDir)
		if _, err := os.Stat(localesDir); os.IsNotExist(err) {
			cmd.Printf("verba: no locales directory found at %s\n", localesDir)
			return nil
		}

		var poFiles []string
		entries, err := os.ReadDir(localesDir)
		if err != nil {
			return fmt.Errorf("reading locales directory %s: %w", localesDir, err)
		}

		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".po") {
				poFiles = append(poFiles, filepath.Join(localesDir, entry.Name()))
			} else if entry.IsDir() {
				subPO := filepath.Join(localesDir, entry.Name(), "LC_MESSAGES", "messages.po")
				if _, err := os.Stat(subPO); err == nil {
					poFiles = append(poFiles, subPO)
				}
			}
		}

		if len(poFiles) == 0 {
			cmd.Printf("verba: no PO catalogs found in %s\n", localesDir)
			return nil
		}

		var allIssues []checker.Issue
		for _, poPath := range poFiles {
			content, err := os.ReadFile(poPath)
			if err != nil {
				return fmt.Errorf("reading PO file %s: %w", poPath, err)
			}
			cat, err := po.Parse(string(content))
			if err != nil {
				return fmt.Errorf("parsing PO file %s: %w", poPath, err)
			}
			relPO, _ := filepath.Rel(root, poPath)
			if relPO == "" {
				relPO = poPath
			}
			issues := checker.ValidateCatalog(messages, cat, relPO)
			allIssues = append(allIssues, issues...)
		}

		errorCount := 0
		warningCount := 0
		for _, issue := range allIssues {
			location := issue.File
			if issue.Line > 0 {
				location = fmt.Sprintf("%s:%d", issue.File, issue.Line)
			} else if location == "" {
				location = "unknown"
			}

			if issue.Severity == checker.SeverityError {
				errorCount++
				cmd.Printf("ERROR: %s: [%s] %s\n", location, issue.MsgID, issue.Message)
			} else {
				warningCount++
				cmd.Printf("WARN:  %s: [%s] %s\n", location, issue.MsgID, issue.Message)
			}
		}

		if errorCount > 0 {
			return fmt.Errorf("contract validation failed with %d error(s)", errorCount)
		}

		if warningCount > 0 {
			cmd.Printf("verba: contract check passed with %d warning(s) across %d catalog(s)\n", warningCount, len(poFiles))
		} else {
			cmd.Printf("verba: contract check passed across %d catalog(s) (0 issues)\n", len(poFiles))
		}
		return nil
	},
}

var compileCmd = &cobra.Command{
	Use:   "compile [locale]",
	Short: "Compile PO files into optimized sMO binary bundles",
	Args:  cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		root, err := config.DiscoverRoot(".")
		if err != nil {
			return fmt.Errorf("discovering project root: %w", err)
		}

		cfg, err := loadConfig(root)
		if err != nil {
			return err
		}

		localesDir := filepath.Join(root, cfg.LocalesDir)
		if _, err := os.Stat(localesDir); os.IsNotExist(err) {
			return fmt.Errorf("locales directory not found at %s", localesDir)
		}

		type poTarget struct {
			poPath  string
			smoPath string
			locale  string
		}
		var allTargets []poTarget

		entries, err := os.ReadDir(localesDir)
		if err != nil {
			return fmt.Errorf("reading locales directory %s: %w", localesDir, err)
		}

		for _, entry := range entries {
			if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".po") {
				base := strings.TrimSuffix(entry.Name(), ".po")
				allTargets = append(allTargets, poTarget{
					poPath:  filepath.Join(localesDir, entry.Name()),
					smoPath: filepath.Join(localesDir, base+".smo"),
					locale:  base,
				})
			} else if entry.IsDir() {
				subPO := filepath.Join(localesDir, entry.Name(), "LC_MESSAGES", "messages.po")
				if _, err := os.Stat(subPO); err == nil {
					allTargets = append(allTargets, poTarget{
						poPath:  subPO,
						smoPath: filepath.Join(localesDir, entry.Name(), "LC_MESSAGES", "messages.smo"),
						locale:  entry.Name(),
					})
				}
			}
		}

		var targets []poTarget
		if len(args) > 0 {
			filter := args[0]
			for _, t := range allTargets {
				if t.locale == filter {
					targets = append(targets, t)
				}
			}
			if len(targets) == 0 {
				return fmt.Errorf("no .po files found matching locale %q in %s", filter, localesDir)
			}
		} else {
			targets = allTargets
		}

		if len(targets) == 0 {
			cmd.Println("verba: no .po files found to compile")
			return nil
		}

		var summaries []string
		for _, t := range targets {
			comp := compiler.NewCompiler(t.locale)
			if err := comp.CompileFile(t.poPath, t.smoPath); err != nil {
				return fmt.Errorf("compiling %s to %s: %w", t.poPath, t.smoPath, err)
			}
			info, err := os.Stat(t.smoPath)
			if err != nil {
				return fmt.Errorf("stat compiled binary %s: %w", t.smoPath, err)
			}
			summaries = append(summaries, fmt.Sprintf("%s (%dB)", filepath.Base(t.smoPath), info.Size()))
		}

		cmd.Printf("verba: compiled %d locale(s): %s\n", len(targets), strings.Join(summaries, ", "))
		return nil
	},
}
