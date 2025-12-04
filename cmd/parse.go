package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/presentation"
	"mver/internal/version"
)

var parseCmd = &cobra.Command{
	Use:   "parse [version-string]",
	Short: "Parse and display an Mver version string",
	Long: `Parse an Mver version string and display its component breakdown
and all presentation layer formats.

Examples:
  mver parse "2025.01-frostbite-1.0.0-stable-main+abc1234"
  mver parse "2024.12-winter_storm-0.1.0-beta-experimental+def5678"`,
	Args: cobra.ExactArgs(1),
	RunE: runParse,
}

var (
	parseShowTable bool
)

func init() {
	rootCmd.AddCommand(parseCmd)

	parseCmd.Flags().BoolVarP(&parseShowTable, "table", "t", false, "show table format")
}

func runParse(cmd *cobra.Command, args []string) error {
	versionStr := args[0]

	// Parse
	mver, err := version.Parse(versionStr)
	if err != nil {
		return fmt.Errorf("failed to parse version: %w", err)
	}

	// Show table or breakdown
	if parseShowTable {
		fmt.Printf("%s", presentation.FormatTable(mver))
	} else {
		fmt.Printf("%s", presentation.FormatBreakdown(mver))
	}

	return nil
}
