package cmd

import (
	"fmt"
	"time"

	"github.com/spf13/cobra"

	"mver/internal/git"
	"mver/internal/presentation"
	"mver/internal/storage"
	"mver/internal/version"
)

var createCmd = &cobra.Command{
	Use:   "create",
	Short: "Create a new Mver version",
	Long: `Create a new Mver version with the specified parameters.

If no parameters are provided, interactive mode will prompt for values.
The tool will automatically detect git hash or generate one if not in a git repo.

Examples:
  mver create --major 1 --minor 0 --patch 0 --prerelease stable
  mver create --major 1 --minor 4 --patch 2
  mver create --hash abc1234`,
	RunE: runCreate,
}

var (
	createMajor      int
	createMinor      int
	createPatch      int
	createPrerelease string
	createTrack      string
	createHash       string
	createNotes      string
	createDryRun     bool
)

func init() {
	rootCmd.AddCommand(createCmd)

	createCmd.Flags().IntVar(&createMajor, "major", -1, "major version number")
	createCmd.Flags().IntVar(&createMinor, "minor", -1, "minor version number")
	createCmd.Flags().IntVar(&createPatch, "patch", -1, "patch version number")
	createCmd.Flags().StringVarP(&createPrerelease, "prerelease", "p", "", "prerelease type (alpha, beta, stable, rc1-rc127)")
	createCmd.Flags().StringVarP(&createTrack, "track", "t", "", "track name")
	createCmd.Flags().StringVar(&createHash, "hash", "", "git commit hash (7 hex chars)")
	createCmd.Flags().StringVarP(&createNotes, "notes", "n", "", "version notes")
	createCmd.Flags().BoolVar(&createDryRun, "dry-run", false, "show what would be created without saving")
}

func runCreate(cmd *cobra.Command, args []string) error {
	// Load config
	config, err := storage.LoadConfig()
	if err != nil {
		return fmt.Errorf("failed to load config: %w\nHint: run 'mver init' first", err)
	}

	// Use defaults from config if not specified
	if createTrack == "" {
		createTrack = config.DefaultTrack
	}
	if createPrerelease == "" {
		createPrerelease = config.DefaultPrerelease
	}

	// Get current date
	now := time.Now()
	year := now.Year()
	month := int(now.Month())

	// Get hash (auto-detect git, generate, or use manual)
	hash, err := git.GetHashWithFallback(createHash)
	if err != nil {
		return fmt.Errorf("failed to get hash: %w", err)
	}

	// Determine version numbers
	major, minor, patch := createMajor, createMinor, createPatch

	// If version numbers not specified, check history
	if major == -1 || minor == -1 || patch == -1 {
		current, err := storage.GetCurrentForHuman(config.Human)
		if err != nil {
			// No existing version, start with 0.0.1
			major, minor, patch = 0, 0, 1
			fmt.Printf("No existing versions found. Creating initial version 0.0.1\n")
		} else {
			// Use existing version as base
			if major == -1 {
				major = current.Major
			}
			if minor == -1 {
				minor = current.Minor
			}
			if patch == -1 {
				patch = current.Patch
			}
		}
	}

	// Generate version
	mver, err := version.Generate(version.GeneratorOptions{
		Human:      config.Human,
		Major:      major,
		Minor:      minor,
		Patch:      patch,
		Prerelease: createPrerelease,
		Track:      createTrack,
		Hash:       hash,
		Year:       year,
		Month:      month,
	})
	if err != nil {
		return fmt.Errorf("failed to generate version: %w", err)
	}

	// Add notes if provided
	mver.Notes = createNotes

	// Validate against history
	if err := storage.ValidateNewVersion(mver); err != nil {
		fmt.Printf("⚠️  Warning: %v\n", err)
	}

	// Display the version
	fmt.Printf("\n")
	fmt.Printf("Created version:\n")
	fmt.Printf("  %s\n", presentation.FormatCompact(mver))
	fmt.Printf("\n")
	fmt.Printf("%s", presentation.FormatBreakdown(mver))

	// Dry run - don't save
	if createDryRun {
		fmt.Printf("\n")
		fmt.Printf("🔍 Dry run mode - version not saved\n")
		return nil
	}

	// Save to history
	if err := storage.AddVersion(mver); err != nil {
		return fmt.Errorf("failed to save version: %w", err)
	}

	fmt.Printf("\n")
	fmt.Printf("✅ Version saved to history\n")

	return nil
}
