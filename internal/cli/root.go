package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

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

		cfgPath := filepath.Join(root, config.ConfigFileName)
		cfg, err := config.LoadFile(cfgPath)
		if err != nil {
			cfg = config.DefaultConfig()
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
				_ = os.WriteFile(filepath.Join(localesDir, "messages.pot"), []byte(potContent), 0644)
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

		cfgPath := filepath.Join(root, config.ConfigFileName)
		cfg, err := config.LoadFile(cfgPath)
		if err != nil {
			cfg = config.DefaultConfig()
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

		cfgPath := filepath.Join(root, config.ConfigFileName)
		cfg, err := config.LoadFile(cfgPath)
		if err != nil {
			cfg = config.DefaultConfig()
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
		if err := os.WriteFile(potPath, []byte(potContent), 0644); err != nil {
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
			merged, err := po.MergeCatalog(existingContent, messages)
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

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Statically validate that all variables in PO files match source code call-sites",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("verba: check command placeholder")
		return nil
	},
}

var compileCmd = &cobra.Command{
	Use:   "compile",
	Short: "Compile PO files into optimized sMO binary bundles",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("verba: compile command placeholder")
		return nil
	},
}
