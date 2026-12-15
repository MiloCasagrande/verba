// SPDX-FileCopyrightText: 2026 Milo Casagrande
// SPDX-License-Identifier: GPL-3.0-or-later

package cli

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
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
	Use:           "verba",
	Short:         "Verba: A language layer for your software. Words, everywhere.",
	Version:       version.Version,
	SilenceErrors: true,
	SilenceUsage:  true,
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const (
	flagConfig       = "config"
	flagLocalesDir   = "locales-dir"
	flagSourceLocale = "source-locale"
)

func init() {
	rootCmd.PersistentFlags().StringP(flagConfig, "c", "", "Path to verba.config.json; its directory becomes the project root")
	rootCmd.PersistentFlags().String(flagLocalesDir, "", "Override locales directory")
	rootCmd.PersistentFlags().String(flagSourceLocale, "", "Override source locale")

	rootCmd.AddCommand(extractCmd)
	rootCmd.AddCommand(initCmd)
	rootCmd.AddCommand(mergeCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(compileCmd)
}

var localeTagRegex = regexp.MustCompile(`^[a-zA-Z0-9]{2,8}([-_][a-zA-Z0-9]{1,8})*(@[a-zA-Z0-9]+)?$`)

func validateLocaleTag(locale string) error {
	if !localeTagRegex.MatchString(locale) {
		return fmt.Errorf("invalid locale identifier %q: must be a BCP 47 tag or gettext locale (optional @modifier) without path separators", locale)
	}
	return nil
}

func rejectSymlink(path string) error {
	info, err := os.Lstat(path)
	if err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("checking path %s: %w", path, err)
	}
	if info.Mode()&os.ModeSymlink != 0 {
		return fmt.Errorf("refusing to follow symlink at %s", path)
	}
	return nil
}

func evalPathWithExistingAncestor(target string) (string, error) {
	curr := filepath.Clean(target)
	var suffix []string
	for {
		_, err := os.Lstat(curr)
		if err == nil {
			break
		}
		if !errors.Is(err, fs.ErrNotExist) {
			return "", err
		}
		parent := filepath.Dir(curr)
		if parent == curr {
			return target, nil
		}
		suffix = append(suffix, filepath.Base(curr))
		curr = parent
	}
	resolved, err := filepath.EvalSymlinks(curr)
	if err != nil {
		return "", err
	}
	for i := len(suffix) - 1; i >= 0; i-- {
		resolved = filepath.Join(resolved, suffix[i])
	}
	return resolved, nil
}

func resolveLocalesDir(root, localesDir string) (string, error) {
	if strings.TrimSpace(localesDir) == "" {
		return "", fmt.Errorf("locales directory must not be empty")
	}
	if filepath.IsAbs(localesDir) || filepath.VolumeName(localesDir) != "" ||
		strings.HasPrefix(localesDir, "/") || strings.HasPrefix(localesDir, `\`) {
		return "", fmt.Errorf("locales directory %q must be relative to project root", localesDir)
	}

	absRoot, err := filepath.Abs(root)
	if err != nil {
		return "", fmt.Errorf("resolving project root %s: %w", root, err)
	}
	absLocales := filepath.Join(absRoot, localesDir)

	rel, err := filepath.Rel(absRoot, absLocales)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("locales directory %q escapes project root", localesDir)
	}

	realRoot, err := evalPathWithExistingAncestor(absRoot)
	if err != nil {
		return "", fmt.Errorf("resolving project root %s: %w", absRoot, err)
	}
	realLocales, err := evalPathWithExistingAncestor(absLocales)
	if err != nil {
		return "", fmt.Errorf("resolving locales directory %s: %w", absLocales, err)
	}
	realRel, err := filepath.Rel(realRoot, realLocales)
	if err != nil || realRel == ".." || strings.HasPrefix(realRel, ".."+string(filepath.Separator)) {
		return "", fmt.Errorf("locales directory %q resolves outside project root", localesDir)
	}

	return absLocales, nil
}

func loadProjectConfig(cmd *cobra.Command) (string, *config.Config, error) {
	cfgPath, err := cmd.Flags().GetString(flagConfig)
	if err != nil {
		return "", nil, fmt.Errorf("reading --config flag: %w", err)
	}

	var root string
	var cfg *config.Config
	if cmd.Flags().Changed(flagConfig) {
		if strings.TrimSpace(cfgPath) == "" {
			return "", nil, fmt.Errorf("--config path must not be empty")
		}
		absCfg, err := filepath.Abs(cfgPath)
		if err != nil {
			return "", nil, fmt.Errorf("resolving config path %s: %w", cfgPath, err)
		}
		cfg, err = config.LoadFile(absCfg)
		if err != nil {
			return "", nil, err
		}
		root = filepath.Dir(absCfg)
	} else {
		root, err = config.DiscoverRoot(".")
		if err != nil {
			return "", nil, fmt.Errorf("discovering project root: %w", err)
		}
		cfg, err = loadConfig(root)
		if err != nil {
			return "", nil, err
		}
	}

	cfg.ApplyEnvOverrides()

	if cmd.Flags().Changed(flagLocalesDir) {
		localesDir, err := cmd.Flags().GetString(flagLocalesDir)
		if err != nil {
			return "", nil, fmt.Errorf("reading --locales-dir flag: %w", err)
		}
		cfg.LocalesDir = localesDir
	}
	if cmd.Flags().Changed(flagSourceLocale) {
		sourceLocale, err := cmd.Flags().GetString(flagSourceLocale)
		if err != nil {
			return "", nil, fmt.Errorf("reading --source-locale flag: %w", err)
		}
		sourceLocale = strings.TrimSpace(sourceLocale)
		if err := validateLocaleTag(sourceLocale); err != nil {
			return "", nil, fmt.Errorf("invalid --source-locale: %w", err)
		}
		cfg.SourceLocale = sourceLocale
	}

	if err := validateLocaleTag(cfg.SourceLocale); err != nil {
		return "", nil, fmt.Errorf("invalid source locale: %w", err)
	}

	return root, cfg, nil
}

var extractCmd = &cobra.Command{
	Use:   "extract",
	Short: "Extract translatable strings from source code into a master POT template",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := loadProjectConfig(cmd)
		if err != nil {
			return err
		}

		localesDir, err := resolveLocalesDir(root, cfg.LocalesDir)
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

		if err := os.MkdirAll(localesDir, 0755); err != nil {
			return fmt.Errorf("creating locales directory %s: %w", localesDir, err)
		}

		potContent, err := po.GeneratePOT(messages, cfg.SourceLocale)
		if err != nil {
			return fmt.Errorf("generating POT: %w", err)
		}

		if err := writePOT(filepath.Join(localesDir, "messages.pot"), potContent); err != nil {
			return fmt.Errorf("writing master POT: %w", err)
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
		if err := validateLocaleTag(locale); err != nil {
			return err
		}

		root, cfg, err := loadProjectConfig(cmd)
		if err != nil {
			return err
		}

		localesDir, err := resolveLocalesDir(root, cfg.LocalesDir)
		if err != nil {
			return err
		}
		if err := os.MkdirAll(localesDir, 0755); err != nil {
			return fmt.Errorf("creating locales directory: %w", err)
		}

		potPath := filepath.Join(localesDir, "messages.pot")
		if err := rejectSymlink(potPath); err != nil {
			return err
		}
		var potContent string
		if data, err := os.ReadFile(potPath); err == nil {
			potContent = string(data)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("reading master POT %s: %w", potPath, err)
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
		if info, err := os.Lstat(poPath); err == nil {
			if info.Mode()&os.ModeSymlink != 0 {
				return fmt.Errorf("refusing to follow symlink at %s", poPath)
			}
			return fmt.Errorf("locale %s already initialized at %s", locale, poPath)
		} else if !errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("checking PO file %s: %w", poPath, err)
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
		if len(args) > 0 {
			if err := validateLocaleTag(args[0]); err != nil {
				return err
			}
		}

		root, cfg, err := loadProjectConfig(cmd)
		if err != nil {
			return err
		}

		localesDir, err := resolveLocalesDir(root, cfg.LocalesDir)
		if err != nil {
			return err
		}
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
			flatPO := filepath.Join(localesDir, target+".po")
			nestedDir := filepath.Join(localesDir, target)
			nestedLCMsg := filepath.Join(nestedDir, "LC_MESSAGES")
			nestedPO := filepath.Join(nestedLCMsg, "messages.po")
			for _, p := range []string{flatPO, nestedDir, nestedLCMsg, nestedPO} {
				if err := rejectSymlink(p); err != nil {
					return err
				}
			}

			found := false
			for _, c := range []string{flatPO, nestedPO} {
				if _, err := os.Lstat(c); err == nil {
					poFiles = append(poFiles, c)
					found = true
					break
				} else if !errors.Is(err, fs.ErrNotExist) {
					return fmt.Errorf("checking PO file %s: %w", c, err)
				}
			}
			if !found {
				poFiles = append(poFiles, flatPO)
			}
		} else {
			poFiles, err = discoverPOFiles(localesDir)
			if err != nil {
				return err
			}
		}

		mergedCount := 0
		for _, file := range poFiles {
			var existingContent string
			data, err := os.ReadFile(file)
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				return fmt.Errorf("reading PO file %s: %w", file, err)
			}
			if err == nil {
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
	if err := rejectSymlink(path); err != nil {
		return err
	}
	existing, err := os.ReadFile(path)
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return fmt.Errorf("reading master POT %s: %w", path, err)
	}
	if err == nil && stripPOTDates(string(existing)) == stripPOTDates(content) {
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
	if filepath.Base(path) == "messages.po" && filepath.Base(filepath.Dir(path)) == "LC_MESSAGES" {
		return filepath.Base(filepath.Dir(filepath.Dir(path)))
	}
	return strings.TrimSuffix(filepath.Base(path), ".po")
}

// discoverPOFiles returns all non-symlink .po catalog paths under localesDir
// supporting both flat (<locale>.po) and nested (<locale>/LC_MESSAGES/messages.po) layouts.
func discoverPOFiles(localesDir string) ([]string, error) {
	entries, err := os.ReadDir(localesDir)
	if err != nil {
		return nil, fmt.Errorf("reading locales directory %s: %w", localesDir, err)
	}

	poFiles := make([]string, 0, len(entries))
	for _, entry := range entries {
		entryPath := filepath.Join(localesDir, entry.Name())
		if entry.Type()&fs.ModeSymlink != 0 {
			// Symlinked catalogs and locale directories could point outside the project.
			if target, err := os.Stat(entryPath); strings.HasSuffix(entry.Name(), ".po") || (err == nil && target.IsDir()) {
				return nil, fmt.Errorf("refusing to follow symlink at %s", entryPath)
			}
			continue
		}
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".po") {
			poFiles = append(poFiles, entryPath)
			continue
		}
		if entry.IsDir() {
			lcMessagesDir := filepath.Join(entryPath, "LC_MESSAGES")
			if err := rejectSymlink(lcMessagesDir); err != nil {
				return nil, err
			}
			subPO := filepath.Join(lcMessagesDir, "messages.po")
			info, err := os.Lstat(subPO)
			if err == nil {
				if info.Mode()&os.ModeSymlink != 0 {
					return nil, fmt.Errorf("refusing to follow symlink at %s", subPO)
				}
				poFiles = append(poFiles, subPO)
			} else if !errors.Is(err, fs.ErrNotExist) {
				return nil, fmt.Errorf("checking PO file %s: %w", subPO, err)
			}
		}
	}
	return poFiles, nil
}

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Statically validate that all variables in PO files match source code call-sites",
	Args:  cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		root, cfg, err := loadProjectConfig(cmd)
		if err != nil {
			return err
		}

		localesDir, err := resolveLocalesDir(root, cfg.LocalesDir)
		if err != nil {
			return err
		}

		engine := extractor.NewEngine(cfg)
		messages, err := engine.ExtractProject(root)
		if err != nil {
			return fmt.Errorf("extracting messages: %w", err)
		}

		if _, err := os.Stat(localesDir); errors.Is(err, fs.ErrNotExist) {
			cmd.Printf("verba: no locales directory found at %s\n", localesDir)
			return nil
		} else if err != nil {
			return fmt.Errorf("checking locales directory %s: %w", localesDir, err)
		}

		poFiles, err := discoverPOFiles(localesDir)
		if err != nil {
			return err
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
		if len(args) > 0 {
			if err := validateLocaleTag(args[0]); err != nil {
				return err
			}
		}

		root, cfg, err := loadProjectConfig(cmd)
		if err != nil {
			return err
		}

		localesDir, err := resolveLocalesDir(root, cfg.LocalesDir)
		if err != nil {
			return err
		}
		if _, err := os.Stat(localesDir); errors.Is(err, fs.ErrNotExist) {
			return fmt.Errorf("locales directory not found at %s", localesDir)
		} else if err != nil {
			return fmt.Errorf("checking locales directory %s: %w", localesDir, err)
		}

		allPOs, err := discoverPOFiles(localesDir)
		if err != nil {
			return err
		}

		var targets []string
		if len(args) > 0 {
			filter := args[0]
			for _, p := range allPOs {
				if poFileLocale(p) == filter {
					targets = append(targets, p)
				}
			}
			if len(targets) == 0 {
				return fmt.Errorf("no .po files found matching locale %q in %s", filter, localesDir)
			}
		} else {
			targets = allPOs
		}

		if len(targets) == 0 {
			cmd.Println("verba: no .po files found to compile")
			return nil
		}

		var summaries []string
		for _, poPath := range targets {
			smoPath := strings.TrimSuffix(poPath, ".po") + ".smo"
			if err := rejectSymlink(smoPath); err != nil {
				return err
			}
			comp := compiler.NewCompiler(poFileLocale(poPath))
			if err := comp.CompileFile(poPath, smoPath); err != nil {
				return fmt.Errorf("compiling %s to %s: %w", poPath, smoPath, err)
			}
			info, err := os.Stat(smoPath)
			if err != nil {
				return fmt.Errorf("stat compiled binary %s: %w", smoPath, err)
			}
			summaries = append(summaries, fmt.Sprintf("%s (%dB)", filepath.Base(smoPath), info.Size()))
		}

		cmd.Printf("verba: compiled %d locale(s): %s\n", len(targets), strings.Join(summaries, ", "))
		return nil
	},
}
