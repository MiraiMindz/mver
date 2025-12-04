package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/git"
	"mver/internal/presentation"
	"mver/internal/storage"
	"mver/internal/version"
)

var incrementCmd = &cobra.Command{
	Use:   "increment [patch|minor|major]",
	Short: "Increment the current version",
	Long: `Increment the current version by bumping patch, minor, or major.

Increment rules:
  - patch: Increment patch, keep major and minor (bug fixes)
  - minor: Increment minor, reset patch to 0 (new features)
  - major: Increment major, reset minor and patch to 0 (breaking changes)

The calendar date will be updated to the current date.

Examples:
  mver increment patch
  mver increment minor
  mver increment major`,
	Args:      cobra.ExactArgs(1),
	ValidArgs: []string{"patch", "minor", "major"},
	RunE:      runIncrement,
}

var (
	incrementHash    string
	incrementNotes   string
	incrementDryRun  bool
)

func init() {
	rootCmd.AddCommand(incrementCmd)

	incrementCmd.Flags().StringVar(&incrementHash, "hash", "", "git commit hash (auto-detected if not provided)")
	incrementCmd.Flags().StringVarP(&incrementNotes, "notes", "n", "", "version notes")
	incrementCmd.Flags().BoolVar(&incrementDryRun, "dry-run", false, "show what would be created without saving")
}

func runIncrement(cmd *cobra.Command, args []string) error {
	incrementType := args[0]

	// Load config
	config, err := storage.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w\nHint: run 'mver init' first", err)
	}

	// Get current version
	current, err := storage.GetCurrentForHuman(config.Human)
	if err != nil {
		return fmt.Errorf("failed to get current version: %w\nHint: create a version first with 'mver create'", err)
	}

	// Get hash
	hash, err := git.GetHashWithFallback(incrementHash)
	if err != nil {
		return fmt.Errorf("failed to get hash: %w", err)
	}

	// Generate new version
	newVersion, err := version.GenerateFromPrevious(current, incrementType, hash)
	if err != nil {
		return fmt.Errorf("failed to generate new version: %w", err)
	}

	// Add notes
	newVersion.Notes = incrementNotes

	// Show the change
	fmt.Printf("\n")
	fmt.Printf("Current version:\n")
	fmt.Printf("  %s\n", presentation.FormatCompact(current))
	fmt.Printf("\n")
	fmt.Printf("New version:\n")
	fmt.Printf("  %s\n", presentation.FormatCompact(newVersion))
	fmt.Printf("\n")
	fmt.Printf("%s", presentation.FormatBreakdown(newVersion))

	// Dry run - don't save
	if incrementDryRun {
		fmt.Printf("\n")
		fmt.Printf("🔍 Dry run mode - version not saved\n")
		return nil
	}

	// Save to history
	if err := storage.AddVersion(newVersion); err != nil {
		return fmt.Errorf("failed to save version: %w", err)
	}

	fmt.Printf("\n")
	fmt.Printf("✅ Version saved to history\n")

	return nil
}
