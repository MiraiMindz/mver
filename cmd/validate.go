package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/version"
)

var validateCmd = &cobra.Command{
	Use:   "validate [version-string]",
	Short: "Validate an Mver version string",
	Long: `Validate that a version string conforms to the Mver format.

Format: YYYY.MM-HUMAN-MAJOR.MINOR.PATCH-PRERELEASE-TRACK+HASH

Examples:
  mver validate "2025.01-frostbite-1.0.0-stable-main+abc1234"
  mver validate "2024.12-winter_storm-0.1.0-beta-main+def5678"`,
	Args: cobra.ExactArgs(1),
	RunE: runValidate,
}

func init() {
	rootCmd.AddCommand(validateCmd)
}

func runValidate(cmd *cobra.Command, args []string) error {
	versionStr := args[0]

	fmt.Printf("Validating: %s\n\n", versionStr)

	// Validate
	result, err := version.Validate(versionStr)
	if err != nil {
		return fmt.Errorf("validation error: %w", err)
	}

	if result.Valid {
		fmt.Printf("✅ Valid Mver version string\n\n")

		// Parse and show breakdown
		mver, err := version.Parse(versionStr)
		if err != nil {
			return fmt.Errorf("parse error: %w", err)
		}

		fmt.Printf("Components:\n")
		fmt.Printf("  Calendar:    %04d.%02d\n", mver.Year, mver.Month)
		fmt.Printf("  Human:       %s\n", mver.Human)
		fmt.Printf("  Semantic:    %d.%d.%d\n", mver.Major, mver.Minor, mver.Patch)
		fmt.Printf("  Prerelease:  %s\n", mver.Prerelease.String())
		fmt.Printf("  Track:       %s\n", mver.Track)
		fmt.Printf("  Hash:        %s\n", mver.Hash)

		return nil
	}

	// Invalid - show errors
	fmt.Printf("❌ Invalid Mver version string\n\n")
	fmt.Printf("Errors:\n")
	for _, err := range result.Errors {
		if err.Field != "" {
			fmt.Printf("  - %s: %s\n", err.Field, err.Message)
		} else {
			fmt.Printf("  - %s\n", err.Message)
		}
	}

	return fmt.Errorf("validation failed")
}
