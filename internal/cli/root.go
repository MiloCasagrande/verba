package cli

import (
	"fmt"
	"os"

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
		fmt.Println("verba: extract command placeholder")
		return nil
	},
}

var initCmd = &cobra.Command{
	Use:   "init <locale>",
	Short: "Initialize a new target locale PO file from the master POT template",
	Args:  cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Printf("verba: init locale %s\n", args[0])
		return nil
	},
}

var mergeCmd = &cobra.Command{
	Use:   "merge [locale]",
	Short: "Synchronize locale PO files with latest POT template",
	RunE: func(cmd *cobra.Command, args []string) error {
		fmt.Println("verba: merge command placeholder")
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
