package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/storage"
	"mver/internal/version"
)

var initCmd = &cobra.Command{
	Use:   "init [project-name] [human-epoch]",
	Short: "Initialize .mver directory for the project",
	Long: `Initialize a new .mver directory with configuration and history files.

Parameters:
  project-name  - The name of your project (e.g., "MyOS", "MyApp")
  human-epoch   - The initial version epoch codename (e.g., "catalina", "frostbite")

The HUMAN epoch is like macOS codenames (Catalina, Big Sur, Monterey) - different
named eras of the SAME project. Each HUMAN represents a compatibility boundary.

Examples:
  mver init MyOS catalina
  mver init GameEngine frostbite
  mver init MyApp spring_awakening`,
	Args: cobra.ExactArgs(2),
	RunE: runInit,
}

var (
	initTrack      string
	initPrerelease string
)

func init() {
	rootCmd.AddCommand(initCmd)

	initCmd.Flags().StringVarP(&initTrack, "track", "t", "main", "default track name")
	initCmd.Flags().StringVarP(&initPrerelease, "prerelease", "p", "alpha", "default prerelease type")
}

func runInit(cmd *cobra.Command, args []string) error {
	projectName := args[0]
	human := args[1]

	// Validate HUMAN
	if err := version.ValidateHuman(human); err != nil {
		return fmt.Errorf("invalid HUMAN epoch: %w", err)
	}

	// Validate track
	if err := version.ValidateTrack(initTrack); err != nil {
		return fmt.Errorf("invalid track value: %w", err)
	}

	// Validate prerelease
	if err := version.ValidatePrerelease(initPrerelease); err != nil {
		return fmt.Errorf("invalid prerelease value: %w", err)
	}

	// Check if .mver already exists
	exists, err := storage.MverDirExists()
	if err != nil {
		return fmt.Errorf("failed to check .mver directory: %w", err)
	}

	if exists {
		return fmt.Errorf(".mver directory already exists (remove it first if you want to reinitialize)")
	}

	// Create .mver directory
	if err := storage.CreateMverDir(); err != nil {
		return fmt.Errorf("failed to create .mver directory: %w", err)
	}

	// Create config
	config := storage.NewConfig(projectName, human)
	config.DefaultTrack = initTrack
	config.DefaultPrerelease = initPrerelease

	if err := storage.SaveConfig(config); err != nil {
		return fmt.Errorf("failed to save config: %w", err)
	}

	// Create empty history
	history := storage.NewHistory()
	if err := storage.SaveHistory(history); err != nil {
		return fmt.Errorf("failed to save history: %w", err)
	}

	fmt.Printf("✅ Initialized .mver directory for project: %s\n", projectName)
	fmt.Printf("   Current Epoch: %s\n", human)
	fmt.Printf("   Default Track: %s\n", initTrack)
	fmt.Printf("   Default Prerelease: %s\n", initPrerelease)
	fmt.Printf("\n")
	fmt.Printf("💡 The HUMAN epoch (like macOS codenames) represents a compatibility boundary.\n")
	fmt.Printf("   Different epochs can exist for the same project (e.g., Catalina → Big Sur).\n")
	fmt.Printf("\n")
	fmt.Printf("Next steps:\n")
	fmt.Printf("  mver create        # Create your first version\n")
	fmt.Printf("  mver epoch new     # Start a new epoch later\n")
	fmt.Printf("  mver tui           # Use interactive mode\n")

	return nil
}
