package cmd

import (
	"fmt"

	"github.com/spf13/cobra"

	"mver/internal/presentation"
	"mver/internal/storage"
)

var currentCmd = &cobra.Command{
	Use:   "current",
	Short: "Show the current version",
	Long: `Display the most recent version from the history.

You can specify different presentation formats using the --format flag.

Available formats:
  - full:       Complete Mver string (default)
  - storefront: Marketing view (HUMAN (Month 'YY))
  - launcher:   Update notification view (HUMAN MAJOR.MINOR)
  - library:    Dependency manager view (HUMAN:MAJOR.MINOR.PATCH)
  - about:      About screen view (same as full)

Examples:
  mver current
  mver current --format storefront
  mver current --format library`,
	RunE: runCurrent,
}

var (
	currentFormat string
)

func init() {
	rootCmd.AddCommand(currentCmd)

	currentCmd.Flags().StringVarP(&currentFormat, "format", "f", "full", "presentation format (full, storefront, launcher, library, about)")
}

func runCurrent(cmd *cobra.Command, args []string) error {
	// Get current version
	current, err := storage.GetCurrent()
	if err != nil {
		return fmt.Errorf("failed to get current version: %w\nHint: create a version first with 'mver create'", err)
	}

	// Parse format
	var format presentation.Format
	switch currentFormat {
	case "full":
		format = presentation.FormatFull
	case "storefront":
		format = presentation.FormatStorefront
	case "launcher":
		format = presentation.FormatLauncher
	case "library":
		format = presentation.FormatLibrary
	case "about":
		format = presentation.FormatAbout
	default:
		return fmt.Errorf("invalid format: %s (must be full, storefront, launcher, library, or about)", currentFormat)
	}

	// Display
	formatted := presentation.FormatVersion(current, format)
	fmt.Println(formatted)

	return nil
}
