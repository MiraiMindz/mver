package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/git"
	"mver/internal/presentation"
	"mver/internal/storage"
	"mver/internal/version"
)

var epochCmd = &cobra.Command{
	Use:   "epoch",
	Short: "Manage version epochs (HUMAN names)",
	Long: `Manage version epochs for your project.

The HUMAN epoch is like macOS codenames (Catalina, Big Sur, Monterey) - different
named eras/versions of the SAME project. Each epoch represents a compatibility boundary.

When you start a new epoch:
  - Version numbers reset to 0.0.1
  - New epoch name marks incompatibility with previous epoch
  - All epochs belong to the same project

Examples:
  MyOS:
    - catalina (10.15.x)
    - big_sur (11.x)
    - monterey (12.x)

  GameEngine:
    - frostbite (1.x)
    - winter_storm (2.x)
    - spring_awakening (3.x)`,
}

var epochNewCmd = &cobra.Command{
	Use:   "new [epoch-name]",
	Short: "Start a new version epoch",
	Long: `Start a new version epoch for your project.

This creates a new HUMAN epoch (like going from macOS Catalina to Big Sur).
The version numbers will reset to 0.0.1 for the new epoch.

Use this when:
  - Major architectural rewrite
  - Significant product direction shift
  - Complete feature set overhaul
  - API redesign breaking all previous contracts

Example:
  mver epoch new big_sur
  mver epoch new winter_storm`,
	Args: cobra.ExactArgs(1),
	RunE: runEpochNew,
}

var epochListCmd = &cobra.Command{
	Use:   "list",
	Short: "List all version epochs",
	Long: `List all version epochs (HUMAN names) that have been used in this project.

This shows the historical record of all named eras/versions of your project.`,
	RunE: runEpochList,
}

var epochCurrentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show current version epoch",
	Long:  `Display the current version epoch (HUMAN name) for the project.`,
	RunE:  runEpochCurrent,
}

var (
	epochNewNotes string
)

func init() {
	rootCmd.AddCommand(epochCmd)

	epochCmd.AddCommand(epochNewCmd)
	epochCmd.AddCommand(epochListCmd)
	epochCmd.AddCommand(epochCurrentCmd)

	epochNewCmd.Flags().StringVarP(&epochNewNotes, "notes", "n", "", "notes for the new epoch")
}

func runEpochNew(cmd *cobra.Command, args []string) error {
	newEpoch := args[0]

	// Load config
	config, err := storage.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w\nHint: run 'mver init' first", err)
	}

	// Validate new epoch name
	if err := version.ValidateHuman(newEpoch); err != nil {
		return fmt.Errorf("invalid epoch name: %w", err)
	}

	// Check if epoch already exists
	for _, h := range config.AllHumans {
		if h == newEpoch {
			return fmt.Errorf("epoch '%s' already exists in this project", newEpoch)
		}
	}

	// Get hash
	hash, err := git.GetHashWithFallback("")
	if err != nil {
		return fmt.Errorf("failed to get hash: %w", err)
	}

	// Create initial version for new epoch (0.0.1-alpha)
	newVersion, err := version.GenerateInitial(newEpoch, config.DefaultTrack, hash)
	if err != nil {
		return fmt.Errorf("failed to generate initial version: %w", err)
	}

	// Add notes
	newVersion.Notes = epochNewNotes

	// Update config
	oldEpoch := config.Human
	config.AddHuman(newEpoch)
	if err := storage.SaveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Save to history
	if err := storage.AddVersion(newVersion); err != nil {
		return fmt.Errorf("failed to save version: %w", err)
	}

	fmt.Printf("\n")
	fmt.Printf("✅ Created new epoch for %s\n", config.ProjectName)
	fmt.Printf("   Previous Epoch: %s\n", oldEpoch)
	fmt.Printf("   New Epoch:      %s\n", newEpoch)
	fmt.Printf("\n")
	fmt.Printf("Initial version:\n")
	fmt.Printf("  %s\n", presentation.FormatCompact(newVersion))
	fmt.Printf("\n")
	fmt.Printf("💡 Version numbers reset to 0.0.1 for the new epoch.\n")
	fmt.Printf("   This marks a compatibility boundary with %s.\n", oldEpoch)

	return nil
}

func runEpochList(cmd *cobra.Command, args []string) error {
	// Load config
	config, err := storage.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w\nHint: run 'mver init' first", err)
	}

	fmt.Printf("Project: %s\n", config.ProjectName)
	fmt.Printf("Current Epoch: %s\n\n", config.Human)

	if len(config.AllHumans) == 0 {
		fmt.Printf("No epochs found.\n")
		return nil
	}

	fmt.Printf("All Epochs (%d):\n", len(config.AllHumans))
	for i, h := range config.AllHumans {
		marker := " "
		if h == config.Human {
			marker = "→" // Current epoch
		}
		fmt.Printf("  %s %d. %s", marker, i+1, h)
		if h == config.Human {
			fmt.Printf(" (current)")
		}
		fmt.Printf("\n")
	}

	return nil
}

func runEpochCurrent(cmd *cobra.Command, args []string) error {
	// Load config
	config, err := storage.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w\nHint: run 'mver init' first", err)
	}

	// Get versions for current epoch
	versions, err := storage.GetAll()
	if err != nil {
		return fmt.Errorf("failed to load versions: %w", err)
	}

	filtered := version.FilterByHuman(versions, config.Human)

	fmt.Printf("Project: %s\n", config.ProjectName)
	fmt.Printf("Current Epoch: %s\n", config.Human)
	fmt.Printf("Versions in this epoch: %d\n", len(filtered))

	if len(filtered) > 0 {
		latest := version.Latest(filtered)
		fmt.Printf("\n")
		fmt.Printf("Latest version:\n")
		fmt.Printf("  %s\n", presentation.FormatCompact(latest))
	}

	// Show all epochs
	if len(config.AllHumans) > 1 {
		fmt.Printf("\n")
		fmt.Printf("Other epochs in %s:\n", config.ProjectName)
		for _, h := range config.AllHumans {
			if h != config.Human {
				fmt.Printf("  - %s\n", h)
			}
		}
	}

	return nil
}
