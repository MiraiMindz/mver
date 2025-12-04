package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	// Version of mver tool itself
	toolVersion = "1.0.0"
)

// rootCmd represents the base command
var rootCmd = &cobra.Command{
	Use:   "mver",
	Short: "Mver - A comprehensive versioning system tool",
	Long: `Mver (Mirai/Multi Ver) is a comprehensive versioning system that captures
complete release metadata while providing contextual presentation for
different stakeholders.

Format: YYYY.MM-HUMAN-MAJOR.MINOR.PATCH-PRERELEASE-TRACK+HASH

Features:
  - Create and validate Mver version strings
  - Increment versions (patch, minor, major)
  - Parse and display version components
  - Track version history
  - Multiple presentation layers (storefront, launcher, library, about)
  - Interactive TUI mode

Get started:
  mver init          # Initialize .mver directory
  mver create        # Create a new version
  mver current       # Show current version
  mver tui           # Launch interactive TUI`,
	Version: toolVersion,
}

// Execute adds all child commands to the root command and sets flags appropriately.
func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

func init() {
	// Global flags
	rootCmd.PersistentFlags().BoolP("verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().BoolP("quiet", "q", false, "quiet output (errors only)")
}
